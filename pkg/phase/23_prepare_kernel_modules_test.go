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

package phase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"
)

func TestEnableModules(t *testing.T) {
	const path = "/etc/modules-load.d/br_netfilter.conf"

	cases := map[string]struct {
		fsys       *fileFS
		wantAdded  bool
		wantFailed bool
	}{
		"added": {
			fsys:      &fileFS{},
			wantAdded: true,
		},
		"already there": {
			fsys: &fileFS{files: map[string]string{path: "br_netfilter"}},
		},
		"a write that fails stops the run rather than rebooting for nothing": {
			fsys:       &fileFS{writeErr: errors.New("read-only file system")},
			wantFailed: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := &cluster.Host{}
			h.SetFS(tc.fsys)
			p := &PrepareKernelModules{modules: []string{"br_netfilter"}}

			err := p.enableModules(context.Background(), h)
			require.Equal(t, tc.wantFailed, err != nil, "%v", err)
			require.Equal(t, tc.wantAdded, h.Metadata.ModulesAdded)
		})
	}
}

func TestKernelModulesRunsOnlyWhereOneIsMissing(t *testing.T) {
	loaded := &cluster.Host{Hostname: "loaded"}
	loaded.SetFS(&fileFS{files: map[string]string{"/etc/modules-load.d/br_netfilter.conf": "br_netfilter"}})
	missing := &cluster.Host{Hostname: "missing"}
	missing.SetFS(&fileFS{})

	dis := &distro.Distro{}
	dis.Spec.Config.OS.Kernel = []string{"br_netfilter"}
	config := &cluster.Cluster{}
	config.Spec.Hosts = cluster.Hosts{loaded, missing}

	p := &PrepareKernelModules{Enabled: true}
	p.SetManager(&Manager{Config: config, Distro: dis})
	require.NoError(t, p.Prepare(t.Context(), config, dis))
	require.Equal(t, cluster.Hosts{missing}, p.hosts)
	require.True(t, p.ShouldRun())

	config.Spec.Hosts = cluster.Hosts{loaded}
	require.NoError(t, p.Prepare(t.Context(), config, dis))
	require.False(t, p.ShouldRun())
}

// fakeKernelConn is a host that answers kubectl, reboots, and records what it was asked, in order.
type fakeKernelConn struct {
	mu        sync.Mutex
	fsys      *fileFS
	failOn    string
	rebootErr error
	staysUp   bool
	rebooted  bool
	performed []string
}

func (c *fakeKernelConn) String() string                { return "kc0" }
func (c *fakeKernelConn) Protocol() string              { return "fake" }
func (c *fakeKernelConn) ProtocolName() string          { return "fake" }
func (c *fakeKernelConn) IPAddress() string             { return "10.0.0.1" }
func (c *fakeKernelConn) IsConnected() bool             { return true }
func (c *fakeKernelConn) IsWindows() bool               { return false }
func (c *fakeKernelConn) Connect(context.Context) error { return nil }
func (c *fakeKernelConn) Disconnect()                   {}
func (c *fakeKernelConn) Wait() error                   { return nil }

func (c *fakeKernelConn) StartProcess(_ context.Context, cmd string, _ io.Reader, stdout, _ io.Writer) (protocol.Waiter, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failOn != "" && strings.Contains(cmd, c.failOn) {
		return nil, errors.New("exit status 1")
	}
	for _, step := range []struct {
		match, output string
	}{
		{
			match:  "get nodes",
			output: "kc0 10.0.0.1\n",
		},
		{
			match: " drain ",
		},
		{
			match:  "boot_id",
			output: fmt.Sprintf("boot-%t\n", c.rebooted),
		},
		{
			match: "reboot",
		},
		{
			match: "shutdown",
		},
		{
			match:  "get node ",
			output: "True",
		},
		{
			match: " uncordon ",
		},
	} {
		if !strings.Contains(cmd, step.match) {
			continue
		}
		name := strings.TrimSpace(step.match)
		if name == "reboot" {
			c.rebooted = !c.staysUp
			name = fmt.Sprintf("reboot with %d module file", len(c.fsys.files))
		}
		if name != "boot_id" {
			c.performed = append(c.performed, name)
		}
		if c.rebootErr != nil && (step.match == "reboot" || step.match == "shutdown") {
			return nil, c.rebootErr
		}
		_, err := io.WriteString(stdout, step.output)
		return c, err
	}
	return c, nil
}

func TestKernelModulesOnANodeInACluster(t *testing.T) {
	cases := map[string]struct {
		failOn        string
		rebootErr     error
		staysUp       bool
		want          []string
		wantErr       string
		wantFileCount int
	}{
		"drained before the reboot and uncordoned once it is Ready": {
			want: []string{
				"get nodes",
				"drain",
				"reboot with 1 module file",
				"get node",
				"uncordon",
			},
			wantFileCount: 1,
		},
		"a reboot whose answer is lost is told by the boot id": {
			rebootErr: errors.New("remote command exited without exit status or exit signal"),
			want: []string{
				"get nodes",
				"drain",
				"reboot with 1 module file",
				"shutdown",
				"get node",
				"uncordon",
			},
			wantFileCount: 1,
		},
		"a host that refuses to reboot is left cordoned": {
			rebootErr: errors.New("operation refused"),
			staysUp:   true,
			want: []string{
				"get nodes",
				"drain",
				"reboot with 1 module file",
				"shutdown",
			},
			wantErr:       "operation refused",
			wantFileCount: 1,
		},
		// The module file is what a later run takes for done, so it must not be left behind.
		"a node that will not drain is left alone": {
			failOn:  " drain ",
			want:    []string{"get nodes"},
			wantErr: "failed to drain node kc0",
		},
		"nothing is rebooted when the nodes cannot be listed": {
			failOn:  "get nodes",
			wantErr: "could not be listed",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			fsys := &fileFS{files: map[string]string{}}
			conn := &fakeKernelConn{fsys: fsys, failOn: tc.failOn, rebootErr: tc.rebootErr, staysUp: tc.staysUp}
			client, err := rig.NewClient(
				rig.WithConnection(conn),
				rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
			)
			require.NoError(t, err)
			h := &cluster.Host{Hostname: "kc0", Role: cluster.RoleController}
			h.Client = client
			h.SetFS(fsys)
			h.SetServices(fakeRunningServices{})

			config := &cluster.Cluster{}
			config.Spec.Hosts = cluster.Hosts{h}
			p := &PrepareKernelModules{
				Distro:  &distrocfg.RKE2{},
				modules: []string{"br_netfilter"},
				hosts:   config.Spec.Hosts,
			}
			p.SetManager(&Manager{
				Config:    config,
				Timeout:   200 * time.Millisecond,
				NodeReady: NodeReady{Interval: time.Millisecond, Passes: 1},
			})

			err = p.Run(t.Context())
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
			require.Equal(t, tc.want, conn.performed)
			require.Len(t, fsys.files, tc.wantFileCount)
		})
	}
}
