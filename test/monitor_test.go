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

package test

import (
	"fmt"
	"os/exec"
	"regexp"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestMonitorGrep scans the fixture capture in testdata, whose lines sit around a window of
// [10:00:00, 10:01:15] UTC on 2026-03-14 - some inside it, some reachable only through the
// skew, some outside it entirely.
func TestMonitorGrep(t *testing.T) {
	m := &Monitor{Dir: "testdata"}
	since := time.Date(2026, 3, 14, 10, 0, 0, 0, time.UTC)
	until := time.Date(2026, 3, 14, 10, 1, 15, 0, time.UTC)

	tests := []struct {
		name    string
		pattern string
		want    []string
	}{
		{
			name:    "match inside the window",
			pattern: `(?i)cni`,
			want:    []string{`host0.journal.log: 2026-03-14T10:00:10+0000 host0 k3s[811]: msg="applying CNI configuration"`},
		},
		{
			name:    "skew admits a line just before the window",
			pattern: `flannel backend`,
			want:    []string{"host0.journal.log: 2026-03-14T09:59:45+0000 host0 k3s[811]: flannel backend starting"},
		},
		{
			name:    "continuation line inherits the previous timestamp",
			pattern: `vxlan`,
			want:    []string{"host0.journal.log:     continuation: vxlan interface flannel.1 created"},
		},
		{
			name:    "skew admits a line just after the window",
			pattern: `conntrack`,
			want:    []string{"host0.journal.log: 2026-03-14T10:01:30+0000 host0 kernel: conntrack table full, packet dropped"},
		},
		{
			name:    "a matching line outside the window is excluded",
			pattern: `settled after window`,
			want:    nil,
		},
		{
			name:    "lines before any timestamp never match",
			pattern: `before any stamp`,
			want:    nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := m.Grep("host0", since, until, regexp.MustCompile(tc.pattern))
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

// TestMonitorGrepBothSidesOfWindow is the one multi-match case: the window plus skew spans
// several events, and Grep returns them all in file order.
func TestMonitorGrepBothSidesOfWindow(t *testing.T) {
	m := &Monitor{Dir: "testdata"}
	since := time.Date(2026, 3, 14, 10, 0, 0, 0, time.UTC)
	until := time.Date(2026, 3, 14, 10, 3, 0, 0, time.UTC)

	got, err := m.Grep("host0", since, until, regexp.MustCompile(`flannel`))
	require.NoError(t, err)
	require.Equal(t, []string{
		"host0.journal.log: 2026-03-14T09:59:45+0000 host0 k3s[811]: flannel backend starting",
		"host0.journal.log:     continuation: vxlan interface flannel.1 created",
		"host0.journal.log: 2026-03-14T10:03:00+0000 host0 k3s[811]: flannel settled after window",
	}, got)
}

// TestMonitorWatchCmd runs a short command through WatchCmd and checks its output, and the
// stream-ended marker, land in the capture file and are reachable through Grep.
func TestMonitorWatchCmd(t *testing.T) {
	m, err := StartMonitor(t.TempDir())
	require.NoError(t, err)

	// Long enough that the command is not started a second time before Stop.
	m.followAgain = time.Hour

	require.NoError(t, m.WatchCmd("vm0", "oob-journal", func() *exec.Cmd {
		return exec.Command("sh", "-c", `printf '2026-03-14T10:00:00+0000 vm0 kernel: eth0 link is up\n'`)
	}))

	// The stream writes from a goroutine, so poll for the line before stopping - Stop would
	// kill a command that had not run yet.
	since := time.Date(2026, 3, 14, 10, 0, 0, 0, time.UTC)
	require.Eventually(t, func() bool {
		got, err := m.Grep("vm0", since, since, regexp.MustCompile(`link is up`))
		return err == nil && len(got) == 1
	}, 5*time.Second, 10*time.Millisecond)
	m.Stop()

	got, err := m.Grep("vm0", since, since, regexp.MustCompile(`link is up`))
	require.NoError(t, err)
	require.Equal(t, []string{"vm0.oob-journal.log: 2026-03-14T10:00:00+0000 vm0 kernel: eth0 link is up"}, got)

	ended, err := m.Grep("vm0", since, since, regexp.MustCompile(`stream ended`))
	require.NoError(t, err)
	require.Len(t, ended, 1)
}

// TestMonitorWatchCmdFollowsAgain checks that a stream whose command exits, as one does when
// the node it follows reboots, is started again and keeps writing to the same file.
func TestMonitorWatchCmdFollowsAgain(t *testing.T) {
	m, err := StartMonitor(t.TempDir())
	require.NoError(t, err)
	m.followAgain = 10 * time.Millisecond

	var runs atomic.Int32
	require.NoError(t, m.WatchCmd("vm0", "oob-journal", func() *exec.Cmd {
		line := fmt.Sprintf("2026-03-14T10:00:0%d+0000 vm0 kernel: boot %d", runs.Load(), runs.Add(1))
		return exec.Command("printf", `%s\n`, line)
	}))

	since := time.Date(2026, 3, 14, 10, 0, 0, 0, time.UTC)
	require.Eventually(t, func() bool {
		got, err := m.Grep("vm0", since, since, regexp.MustCompile(`kernel: boot 2$`))
		return err == nil && len(got) == 1
	}, 5*time.Second, 10*time.Millisecond)
	m.Stop()

	first, err := m.Grep("vm0", since, since, regexp.MustCompile(`kernel: boot 1$`))
	require.NoError(t, err)
	require.Len(t, first, 1)

	resumed, err := m.Grep("vm0", since, since, regexp.MustCompile(`stream resumed`))
	require.NoError(t, err)
	require.NotEmpty(t, resumed)
}
