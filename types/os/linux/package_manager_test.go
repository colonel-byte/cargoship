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
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// scriptedConn is a host that answers each command with the first reply whose key it contains.
type scriptedConn struct {
	hungConn
	mu      sync.Mutex
	replies []reply
	ran     []string
}

type reply struct {
	contains string
	// outputs are given one per call, the last one from then on.
	outputs []string
	// hangs makes the command end only with its context.
	hangs bool
}

func (c *scriptedConn) StartProcess(ctx context.Context, command string, _ io.Reader, stdout, _ io.Writer) (protocol.Waiter, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ran = append(c.ran, command)
	for i := range c.replies {
		r := &c.replies[i]
		if !strings.Contains(command, r.contains) {
			continue
		}
		if r.hangs {
			return hungProcess{ctx: ctx}, nil
		}
		_, err := io.WriteString(stdout, r.outputs[0])
		if len(r.outputs) > 1 {
			r.outputs = r.outputs[1:]
		}
		return doneProcess{}, err
	}
	return doneProcess{}, nil
}

// count is how many of the commands run contain s.
func (c *scriptedConn) count(s string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Count(strings.Join(c.ran, "\n"), s)
}

type doneProcess struct{}

func (doneProcess) Wait() error { return nil }

func (c *scriptedConn) client(t *testing.T) *rig.Client {
	t.Helper()
	client, err := rig.NewClient(
		rig.WithConnection(c),
		rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
	)
	require.NoError(t, err)
	return client
}

// logged is a context whose logger writes to the buffer.
func logged(t *testing.T) (context.Context, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	return logger.WithContext(t.Context(), slog.New(slog.NewTextHandler(&buf, nil))), &buf
}

func TestInstallWaitsForAnotherPackageManager(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := &scriptedConn{replies: []reply{{
			contains: "/proc/",
			outputs:  []string{"1358 dnf\n", "1358 dnf\n", ""},
		}}}
		ctx, logs := logged(t)
		start := time.Now()

		require.NoError(t, (&EnterpriseLinux{}).InstallPackage(ctx, conn.client(t), "a.rpm"))
		require.Equal(t, 2*packageManagerPoll, time.Since(start))
		require.Equal(t, 1, conn.count("dnf install"))
		require.Equal(t, 1, strings.Count(logs.String(), "waiting for it before installing"), "one notice per packageManagerNotice")
		require.Contains(t, logs.String(), "1358 dnf")
		require.Contains(t, logs.String(), "the other package manager is done")
	})
}

func TestInstallGivesUpOnAPackageManagerThatNeverEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := &scriptedConn{replies: []reply{{
			contains: "/proc/",
			outputs:  []string{"77 apt-get\n"},
		}}}
		ctx, _ := logged(t)
		ctx, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()

		err := Debian{}.InstallPackage(ctx, conn.client(t), "a.deb")
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.ErrorContains(t, err, "77 apt-get")
		require.Zero(t, conn.count("apt-get install"))
	})
}

func TestInterruptedInstallSaysItIsStillRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := &scriptedConn{replies: []reply{
			{
				contains: "/proc/",
				outputs:  []string{"", "1358 dnf\n1360 rpm\n"},
			},
			{
				contains: "dnf install",
				hangs:    true,
			},
		}}
		ctx, logs := logged(t)
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()

		require.ErrorIs(t, (&EnterpriseLinux{}).InstallPackage(ctx, conn.client(t), "a.rpm"), context.DeadlineExceeded)
		require.Contains(t, logs.String(), "still running on the host")
		require.Contains(t, logs.String(), "1358 dnf, 1360 rpm")
	})
}

func TestDebianFinishesAnInterruptedInstallFirst(t *testing.T) {
	for name, tc := range map[string]struct {
		audit string
		want  int
	}{
		"nothing left behind": {
			audit: "",
			want:  0,
		},
		"unconfigured packages": {
			audit: "The following packages have been unpacked but not yet configured.\n",
			want:  1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			conn := &scriptedConn{replies: []reply{{
				contains: "dpkg --audit",
				outputs:  []string{tc.audit},
			}}}
			ctx, logs := logged(t)

			require.NoError(t, Debian{}.InstallPackage(ctx, conn.client(t), "a.deb"))
			require.Equal(t, tc.want, conn.count("--configure -a"))
			require.Equal(t, tc.want, strings.Count(logs.String(), "finishing it with dpkg --configure -a"))
			require.Equal(t, 1, conn.count("DPkg::Lock::Timeout=-1"))
		})
	}
}
