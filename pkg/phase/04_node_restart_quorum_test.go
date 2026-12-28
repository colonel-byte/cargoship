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
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/stretchr/testify/require"
)

// TestControllerWalksKeepTheOthersUp runs both walks that stop controllers, on three of them.
func TestControllerWalksKeepTheOthersUp(t *testing.T) {
	const oldVersion, newVersion = "v1.36.0", "v1.37.0"

	tests := []struct {
		name string
		// stopped and notReady name a controller that is down, and walked the ones to restart.
		stopped  string
		notReady string
		walked   []string
		// first is the controller the walk drains first, or "" when it has to refuse.
		first   string
		wantErr string
	}{
		{
			name:   "every controller is up",
			walked: []string{"c1", "c2", "c3"},
			first:  "c1",
		},
		{
			name:    "one the walk leaves alone is stopped",
			stopped: "c2",
			walked:  []string{"c1", "c3"},
			wantErr: ErrEngineStopped.Error(),
		},
		{
			name:     "one the walk leaves alone is not ready",
			notReady: "c2",
			walked:   []string{"c1", "c3"},
			wantErr:  "not taking another controller down",
		},
		{
			name:    "one the walk repairs is stopped",
			stopped: "c3",
			walked:  []string{"c1", "c2", "c3"},
			first:   "c3",
		},
		{
			name:     "one the walk repairs is not ready",
			notReady: "c3",
			walked:   []string{"c1", "c2", "c3"},
			first:    "c3",
		},
	}

	for _, tt := range tests {
		for _, walk := range []string{"upgrade", "config sync"} {
			t.Run(tt.name+"/"+walk, func(t *testing.T) {
				kubectl := &fakeKubectl{
					nodes:    "c1\nc2\nc3\n",
					notReady: tt.notReady,
					// Ends a walk that got past the check at its first drain.
					fail: "drain ",
				}
				var hosts, walked cluster.Hosts
				for _, name := range []string{"c1", "c2", "c3"} {
					h := kubectl.connect(t, newServiceHost(name, true, name != tt.stopped))
					h.Metadata.DistroVersion = newVersion
					hosts = append(hosts, h)
				}
				for _, name := range tt.walked {
					h := hosts.Find(func(h *cluster.Host) bool { return h.Hostname == name })
					h.Metadata.DistroVersion = oldVersion
					walked = append(walked, h)
				}
				manager := resumeManager(hosts...)

				var err error
				if walk == "upgrade" {
					p := &UpgradeController{}
					p.Distro = kubectlDistro{}
					p.SetManager(manager)
					require.NoError(t, p.Prepare(t.Context(), nil, &distro.Distro{Spec: distro.Spec{Version: newVersion}}))
					err = p.Run(t.Context())
				} else {
					p := &EngineConfigSyncController{}
					p.Distro = kubectlDistro{}
					p.SetManager(manager)
					p.leader, p.hosts = hosts[0], walked
					err = p.Run(t.Context())
				}

				require.Error(t, err)
				if tt.first == "" {
					require.ErrorContains(t, err, tt.wantErr)
					require.Empty(t, kubectl.changes(), "a controller was taken down beside one that already was")
					return
				}
				require.NotEmpty(t, kubectl.changes())
				require.Contains(t, kubectl.changes()[0], "annotate --overwrite node "+tt.first+" ")
			})
		}
	}
}

// kubeadmLikeDistro is a kubectlDistro whose leader has to be upgraded first.
type kubeadmLikeDistro struct {
	kubectlDistro
}

func (kubeadmLikeDistro) PreStartUpgrade(context.Context, *cluster.Host, distro.Distro) error {
	return nil
}

// TestKubeadmUpgradeKeepsTheLeaderFirst has a controller down that the walk would otherwise repair first.
func TestKubeadmUpgradeKeepsTheLeaderFirst(t *testing.T) {
	const oldVersion, newVersion = "v1.36.0", "v1.37.0"

	tests := []struct {
		name          string
		stopped       string
		notReady      string
		leaderVersion string
		// first is the controller the walk drains first, or "" when it has to refuse.
		first string
	}{
		{
			name:          "every controller is up",
			leaderVersion: oldVersion,
			first:         "c1",
		},
		{
			name:          "one is stopped before the leader is upgraded",
			stopped:       "c3",
			leaderVersion: oldVersion,
		},
		{
			name:          "one is not ready before the leader is upgraded",
			notReady:      "c3",
			leaderVersion: oldVersion,
		},
		{
			name:          "one is stopped once the leader is upgraded",
			stopped:       "c3",
			leaderVersion: newVersion,
			first:         "c3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kubectl := &fakeKubectl{
				nodes:    "c1\nc2\nc3\n",
				notReady: tt.notReady,
				fail:     "drain ",
			}
			var hosts cluster.Hosts
			for _, name := range []string{"c1", "c2", "c3"} {
				h := kubectl.connect(t, newServiceHost(name, true, name != tt.stopped))
				h.Metadata.DistroVersion = oldVersion
				hosts = append(hosts, h)
			}
			hosts[0].Metadata.DistroVersion = tt.leaderVersion

			p := &UpgradeController{}
			p.Distro = kubeadmLikeDistro{}
			p.SetManager(resumeManager(hosts...))
			require.NoError(t, p.Prepare(t.Context(), nil, &distro.Distro{Spec: distro.Spec{Version: newVersion}}))
			err := p.Run(t.Context())

			require.Error(t, err)
			if tt.first == "" {
				require.ErrorContains(t, err, "has to be upgraded before it")
				require.Empty(t, kubectl.changes(), "a controller was taken down ahead of the leader")
				return
			}
			require.NotEmpty(t, kubectl.changes())
			require.Contains(t, kubectl.changes()[0], "annotate --overwrite node "+tt.first+" ")
		})
	}
}

// TestALoneControllerIsNotWaitedFor covers the cluster that has no quorum to lose.
func TestALoneControllerIsNotWaitedFor(t *testing.T) {
	kubectl := &fakeKubectl{}
	lone := kubectl.connect(t, newServiceHost("c1", true, true))
	p := &GenericPhase{}
	p.SetManager(resumeManager(lone, newServiceHost("w1", false, true)))

	require.NoError(t, p.checkOtherControllers(context.Background(), lone, kubectlDistro{}, cluster.Hosts{lone}))
	require.Empty(t, kubectl.ran)
}
