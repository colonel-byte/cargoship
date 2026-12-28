// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package linux

import (
	"context"
	"fmt"
	"strings"
	"time"

	configurer "github.com/colonel-byte/cargoship/types/os"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// packageManagerPoll is how often a host is asked whether its package manager is done.
	packageManagerPoll = 2 * time.Second
	// packageManagerNotice is how often a wait that has not ended says so.
	packageManagerNotice = 30 * time.Second
	// interruptedCheck bounds the look at a host whose install was cut off.
	interruptedCheck = 10 * time.Second
)

// findProcesses is the shell script that prints "pid name" for each process with one of the names that
// replace %s, such as dnf|rpm. It only reads, and prints nothing when there is none.
//
//  1. /proc/<pid>/comm holds the name of a process, so grep lists the ones whose whole name matches.
//     A minimal host has no pgrep to ask instead.
//  2. A process in another PID namespace is in a container, such as a pod. It holds none of the host's
//     package locks, so it is skipped. -ef is true when both paths are the same namespace.
//  3. The last line is there because finding nothing is not a failure.
const findProcesses = `
for name_file in $(grep -lxE '%s' /proc/[0-9]*/comm 2>/dev/null); do
  process_dir=$(dirname "$name_file")
  if [ "$process_dir/ns/pid" -ef /proc/self/ns/pid ]; then
    echo "$(basename "$process_dir") $(cat "$name_file")"
  fi
done
true`

// runningPackageManagers lists the processes on h named in names, as "pid name" joined by commas.
func runningPackageManagers(ctx context.Context, h configurer.Host, names []string) (string, error) {
	out, err := h.Sudo().ExecOutputContext(ctx, fmt.Sprintf(findProcesses, strings.Join(names, "|")))
	if err != nil {
		return "", err
	}
	return strings.Join(strings.FieldsFunc(out, func(r rune) bool { return r == '\n' || r == '\r' }), ", "), nil
}

// waitForPackageManager blocks while one of names runs on h.
//
// dnf waits on its own lock, but works out what to install first, and fails when the install it
// waited for has changed that. So nothing is started until the host is quiet.
func waitForPackageManager(ctx context.Context, h configurer.Host, names []string) error {
	started := time.Now()
	var noticed time.Time
	last := ""
	for {
		running, err := runningPackageManagers(ctx, h, names)
		if err != nil {
			if last != "" && ctx.Err() != nil {
				return stillRunningError(last, ctx.Err())
			}
			return fmt.Errorf("failed to check for a running package manager: %w", err)
		}
		if running == "" {
			if !noticed.IsZero() {
				logger.From(ctx).Info("the other package manager is done, installing", "host", h, "waited", time.Since(started).Round(time.Second))
			}
			return nil
		}
		last = running
		if time.Since(noticed) >= packageManagerNotice {
			logger.From(ctx).Warn("another package manager is running on the host, waiting for it before installing", "host", h, "process", running)
			noticed = time.Now()
		}
		select {
		case <-ctx.Done():
			return stillRunningError(running, ctx.Err())
		case <-time.After(packageManagerPoll):
		}
	}
}

func stillRunningError(running string, err error) error {
	return fmt.Errorf("another package manager is still running on the host (%s): %w", running, err)
}

// warnStillInstalling says so when an install that was cut off is carrying on by itself.
//
// rpm ignores an interrupt once its transaction has begun, and killing one can corrupt its database.
func warnStillInstalling(ctx context.Context, h configurer.Host, names []string) {
	running, err := runningPackageManagers(ctx, h, names)
	switch {
	case err != nil:
		logger.From(ctx).Warn("the install was interrupted, and whether it is still running on the host is not known", "host", h, "error", err)
	case running != "":
		logger.From(ctx).Warn("the install was interrupted but is still running on the host, leave it to finish; the next run waits for it", "host", h, "process", running)
	}
}

// afterInterrupt is a context for looking at a host once ctx, the install's own, is done.
func afterInterrupt(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), interruptedCheck)
}
