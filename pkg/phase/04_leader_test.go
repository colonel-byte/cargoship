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
	"io/fs"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

// leaderBootstrapper is a Bootstrapper that also names its services, as upstream and k0s do.
type leaderBootstrapper struct {
	fakeBootstrapperDistro
}

func (*leaderBootstrapper) GetControllerService() string { return "control-service" }

func TestElectLeader(t *testing.T) {
	tests := []struct {
		name  string
		hosts cluster.Hosts
		// installed are the hosts with an engine on them, joined where the distro bootstraps.
		installed []string
		want      string
	}{
		{
			name: "the first one listed leads a new cluster",
			hosts: cluster.Hosts{
				newServiceHost("worker", false, true),
				newServiceHost("first", true, false),
				newServiceHost("second", true, false),
			},
			want: "first",
		},
		{
			name: "a fresh host listed first does not lead a running cluster",
			hosts: cluster.Hosts{
				newServiceHost("fresh", true, false),
				newServiceHost("second", true, true),
				newServiceHost("third", true, true),
			},
			installed: []string{"second", "third"},
			want:      "second",
		},
		{
			name: "a running controller comes before a stopped one",
			hosts: cluster.Hosts{
				newServiceHost("stopped", true, false),
				newServiceHost("running", true, true),
			},
			installed: []string{"stopped", "running"},
			want:      "running",
		},
		{
			name: "a stopped controller comes before a fresh one",
			hosts: cluster.Hosts{
				newServiceHost("fresh", true, false),
				newServiceHost("stopped", true, false),
			},
			installed: []string{"stopped"},
			want:      "stopped",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bootstrapper := &leaderBootstrapper{}
			bootstrapper.bootstrapped = map[string]bool{}
			for _, name := range tt.installed {
				bootstrapper.bootstrapped[name] = true
				tt.hosts.Find(func(h *cluster.Host) bool { return h.Hostname == name }).Metadata.DistroVersion = "v1.36.0"
			}

			for _, d := range []distrocfg.Distro{fakeServiceDistro{}, bootstrapper} {
				// A mark left on another controller has to go, or two hosts would lead.
				tt.hosts.Controllers().Last().Metadata.IsLeader = true

				require.Equal(t, tt.want, electLeader(context.Background(), tt.hosts, d).Hostname)
				marked := tt.hosts.Filter(isLeader)
				require.Len(t, marked, 1)
				require.Equal(t, tt.want, marked[0].Hostname)
			}
		})
	}
}

// TestElectLeaderWithoutABootstrapper covers k3s and RKE2, where an installed engine does not prove
// that the host ever joined.
func TestElectLeaderWithoutABootstrapper(t *testing.T) {
	member := func(name, data string) *cluster.Host {
		h := newServiceHost(name, true, false)
		h.Metadata.DistroVersion = "v1.36.0"
		h.SetFS(&fileFS{modes: map[string]fs.FileMode{data: 0o700}})
		return h
	}
	halfAdded := newServiceHost("half-added", true, false)
	halfAdded.Metadata.DistroVersion = "v1.36.0"

	tests := []struct {
		name  string
		hosts cluster.Hosts
		want  string
	}{
		{
			name: "a stopped etcd member comes before a host that never joined",
			hosts: cluster.Hosts{
				halfAdded,
				member("member", "/data/server/db/etcd/member/wal"),
			},
			want: "member",
		},
		{
			name: "so does a stopped controller on sqlite",
			hosts: cluster.Hosts{
				halfAdded,
				member("member", "/data/server/db/state.db"),
			},
			want: "member",
		},
		{
			name: "a name without a write-ahead log is not a member",
			hosts: cluster.Hosts{
				member("named", "/data/server/db/etcd/name"),
				member("member", "/data/server/db/etcd/member/wal"),
			},
			want: "member",
		},
		{
			name: "a running controller leads though its version was not read",
			hosts: cluster.Hosts{
				newServiceHost("fresh", true, false),
				member("stopped", "/data/server/db/etcd/member/wal"),
				newServiceHost("running", true, true),
			},
			want: "running",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, electLeader(context.Background(), tt.hosts, fakeServiceDistro{}).Hostname)
		})
	}
}

// TestLeaderIsKeptThroughTheRun adds a fresh controller in first place and lets it come up, which is
// when electing again would pick it.
func TestLeaderIsKeptThroughTheRun(t *testing.T) {
	d := fakeServiceDistro{}
	fresh := newServiceHost("fresh", true, false)
	member := newServiceHost("member", true, true)
	third := newServiceHost("third", true, true)
	member.Metadata.DistroVersion = "v1.34.0"
	third.Metadata.DistroVersion = "v1.34.0"
	hosts := cluster.Hosts{fresh, third, member}
	manager := &Manager{Config: &cluster.Cluster{Spec: cluster.Spec{Hosts: hosts}}}

	markLeader(hosts, member)
	fresh.SetServices(&fakeServiceState{running: true})

	workers := &InitializeWorkers{Distro: d}
	workers.SetManager(manager)
	require.NoError(t, workers.Prepare(context.Background(), manager.Config, nil))
	require.Same(t, member, workers.run.Leader)

	upgrade := &UpgradeController{}
	upgrade.Distro = d
	upgrade.SetManager(manager)
	require.NoError(t, upgrade.Prepare(context.Background(), nil, &distro.Distro{Spec: distro.Spec{Version: "v1.35.0"}}))
	require.Same(t, member, upgrade.leader)
	require.Equal(t, cluster.Hosts{member, third}, upgrade.hosts)
	require.Len(t, hosts.Filter(isLeader), 1)
}
