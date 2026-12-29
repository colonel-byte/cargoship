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
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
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

	owing := &cluster.Host{Hostname: "owing"}
	owing.SetFS(&fileFS{files: map[string]string{
		"/etc/modules-load.d/br_netfilter.conf": "br_netfilter",
		rebootPending:                           "",
	}})
	config.Spec.Hosts = cluster.Hosts{loaded, owing}
	require.NoError(t, p.Prepare(t.Context(), config, dis))
	require.Equal(t, cluster.Hosts{owing}, p.hosts, "a host that never rebooted was taken for done")

	config.Spec.Hosts = cluster.Hosts{loaded}
	require.NoError(t, p.Prepare(t.Context(), config, dis))
	require.False(t, p.ShouldRun())
}

// fakeKernelConn is a host that answers kubectl, reboots, and records what it was asked, in order.
type fakeKernelConn struct {
	mu        sync.Mutex
	fsys      *fileFS
	failOn    string
	slowAPI   bool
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
	if c.slowAPI && strings.Contains(cmd, "get nodes") {
		c.slowAPI = false
		return nil, errors.New("connection refused")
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
			name = "reboot unmarked"
			if c.fsys.FileExist(rebootPending) {
				name = fmt.Sprintf("reboot with %d module file", len(c.fsys.files)-1)
			}
			if !c.staysUp {
				c.rebooted = true
				delete(c.fsys.files, rebootPending)
			}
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
		slowAPI       bool
		enabled       bool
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
			wantErr: "operation refused",
			// The module file, and the marker that makes the next run reboot the host.
			wantFileCount: 2,
		},
		"a node that will not drain is left alone": {
			failOn:  " drain ",
			want:    []string{"get nodes"},
			wantErr: "failed to drain node kc0",
		},
		"an API that is still starting is waited for": {
			slowAPI: true,
			want: []string{
				"get nodes",
				"drain",
				"reboot with 1 module file",
				"get node",
				"uncordon",
			},
			wantFileCount: 1,
		},
		"a host picked by a failed file check is left alone": {
			enabled:       true,
			want:          []string{"get nodes"},
			wantFileCount: 1,
		},
		"nothing is rebooted when the nodes cannot be listed": {
			failOn:  "get nodes",
			wantErr: "could not be listed",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fsys := &fileFS{files: map[string]string{}}
				if tc.enabled {
					fsys.files[moduleFile("br_netfilter")] = "br_netfilter"
				}
				conn := &fakeKernelConn{fsys: fsys, failOn: tc.failOn, slowAPI: tc.slowAPI, rebootErr: tc.rebootErr, staysUp: tc.staysUp}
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
					Timeout:   time.Minute,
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
		})
	}
}

// TestKernelModulesKeepTheOtherControllersUp gives a module to some of three controllers, one of them down.
func TestKernelModulesKeepTheOtherControllersUp(t *testing.T) {
	previous := config.CommonOptions.CachePath
	config.CommonOptions.CachePath = t.TempDir()
	t.Cleanup(func() { config.CommonOptions.CachePath = previous })

	tests := []struct {
		name string
		// stopped and stuck name a controller whose engine is down, the second for good.
		stopped  string
		stuck    string
		notReady string
		missing  []string
		// first is the node drained first, or "" when the run has to refuse.
		first string
	}{
		{
			name:    "every controller is up",
			missing: []string{"c1", "c2", "c3"},
			first:   "c1",
		},
		{
			name:    "a stopped one is started",
			stopped: "c2",
			missing: []string{"c1", "c3"},
			first:   "c1",
		},
		{
			name:    "one that will not start needs no reboot",
			stuck:   "c2",
			missing: []string{"c1", "c3"},
		},
		{
			name:     "one that is not ready needs no reboot",
			notReady: "c2",
			missing:  []string{"c1", "c3"},
		},
		{
			name:    "one that will not start is rebooted first",
			stuck:   "c3",
			missing: []string{"c1", "c2", "c3"},
			first:   "c3",
		},
		{
			name:     "a worker alone puts no controller at risk",
			notReady: "c2",
			missing:  []string{"w1"},
			first:    "w1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kubectl := &fakeKubectl{
				nodes:    "c1\nc2\nc3\nw1\n",
				notReady: tt.notReady,
				// Ends a run that got past the check at its first drain.
				fail: "drain ",
			}
			var hosts cluster.Hosts
			for _, name := range []string{"c1", "c2", "c3", "w1"} {
				h := kubectl.connect(t, newServiceHost(name, name != "w1", true))
				h.Metadata.DistroVersion = "v1.37.0"
				service := &startableService{
					broken:  name == tt.stuck,
					started: make(chan string, 2),
				}
				if name != tt.stopped {
					service.started <- "control-service"
				}
				h.SetServices(service)
				fsys := &fileFS{files: map[string]string{}}
				if !slices.Contains(tt.missing, name) {
					fsys.files[moduleFile("br_netfilter")] = "br_netfilter"
				}
				h.SetFS(fsys)
				hosts = append(hosts, h)
			}
			dis := &distro.Distro{}
			dis.Spec.Config.OS.Kernel = []string{"br_netfilter"}
			manager := resumeManager(hosts...)
			manager.Distro = dis
			p := &PrepareKernelModules{
				Enabled: true,
				Distro:  kubectlDistro{},
			}
			p.SetManager(manager)
			require.NoError(t, p.Prepare(t.Context(), manager.Config, dis))

			err := p.Run(t.Context())
			if tt.first == "" {
				require.ErrorContains(t, err, "not taking another controller down")
				require.Empty(t, kubectl.changes(), "a controller was taken down beside one that already was")
				return
			}
			require.ErrorContains(t, err, "failed to drain node "+tt.first)
			require.NotEmpty(t, kubectl.changes())
			require.Contains(t, kubectl.changes()[0], "annotate --overwrite node "+tt.first+" ")
		})
	}
}

// TestKernelModulesDryRunNamesTheReboots has a new host, a node of the cluster, and one that needs nothing.
func TestKernelModulesDryRunNamesTheReboots(t *testing.T) {
	host := func(name, version string, files map[string]string) *cluster.Host {
		h := &cluster.Host{Hostname: name}
		h.Metadata.DistroVersion = version
		h.SetFS(&fileFS{files: files})
		return h
	}
	dis := &distro.Distro{}
	dis.Spec.Config.OS.Kernel = []string{"br_netfilter"}
	config := &cluster.Cluster{}
	config.Spec.Hosts = cluster.Hosts{
		host("fresh", UnknownVersion, map[string]string{}),
		host("node", "v1.37.0", map[string]string{}),
		host("done", "v1.37.0", map[string]string{moduleFile("br_netfilter"): ""}),
	}

	var buf bytes.Buffer
	p := &PrepareKernelModules{
		Enabled: true,
		Distro:  &distrocfg.RKE2{},
	}
	p.SetManager(&Manager{
		Config: config,
		Distro: dis,
		DryRun: true,
	})
	require.NoError(t, p.Prepare(capturingLogger(t, &buf), config, dis))
	require.Equal(t, 2, strings.Count(buf.String(), "would reboot to load kernel modules"))
	require.Equal(t, 1, strings.Count(buf.String(), `"missing":["br_netfilter"],"drained":false`))
	require.Equal(t, 1, strings.Count(buf.String(), `"missing":["br_netfilter"],"drained":true`))
}
