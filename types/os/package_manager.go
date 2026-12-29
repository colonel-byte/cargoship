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

package os

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/k0sproject/rig/v2/cmd"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// PackageManagerPoll is how often a host is asked whether its package manager is done.
	PackageManagerPoll = 2 * time.Second
	// PackageManagerNotice is how often a wait that has not ended says so.
	PackageManagerNotice = 30 * time.Second
)

// PackageManagerWaiter is implemented by an OS that can tell when a package manager runs on a host.
type PackageManagerWaiter interface {
	// WaitForPackageManager blocks until no package manager is running on the host.
	WaitForPackageManager(context.Context, Host) error
}

// SudoExecer is a host that runs a command with sudo, such as cluster.Host.
type SudoExecer interface {
	SudoExecContext(ctx context.Context, command string, opts ...cmd.ExecOption) error
}

// ExecOnceDpkgIsFree runs command on h with sudo, trying again while another process has dpkg's lock.
//
// apt-mark needs this: it fails at once on a taken lock, whatever DPkg::Lock::Timeout says.
func ExecOnceDpkgIsFree(ctx context.Context, h SudoExecer, command string) error {
	var noticed time.Time
	for {
		// The message is translated on a host with another locale.
		err := h.SudoExecContext(ctx, "LC_ALL=C "+command)
		if err == nil || !strings.Contains(cmd.StderrOf(err), "locked by another process") {
			return err
		}
		if time.Since(noticed) >= PackageManagerNotice {
			logger.From(ctx).Warn("another process has the dpkg lock on the host, waiting for it", "host", h, "command", command, "error", err)
			noticed = time.Now()
		}
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(PackageManagerPoll):
		}
	}
}
