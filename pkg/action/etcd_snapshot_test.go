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

package action

import (
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

func TestNewEtcdSnapshot(t *testing.T) {
	tests := []struct {
		name     string
		distroID string
		opts     EtcdSnapshotOptions
		wantName string
		wantErr  error
	}{
		{
			name:     "k3s save with no name takes the default",
			distroID: "k3s",
			wantName: DefaultSnapshotName,
		},
		{
			name:     "rke2 save keeps its name",
			distroID: "rke2",
			opts: EtcdSnapshotOptions{
				Name: "pre-upgrade",
			},
			wantName: "pre-upgrade",
		},
		{
			name:     "upstream list",
			distroID: "upstream",
			opts: EtcdSnapshotOptions{
				List: true,
			},
			wantName: DefaultSnapshotName,
		},
		{
			name:     "a name that would reach a shell",
			distroID: "k3s",
			opts: EtcdSnapshotOptions{
				Name: "a;reboot",
			},
			wantErr: distrocfg.ErrInvalidSnapshotName,
		},
		{
			name:     "k0s save is not supported yet",
			distroID: "k0s",
			wantErr:  phase.ErrSnapshotsUnsupported,
		},
		{
			name:     "k0s list is not supported yet",
			distroID: "k0s",
			opts: EtcdSnapshotOptions{
				List: true,
			},
			wantErr: phase.ErrSnapshotsUnsupported,
		},
		{
			name:     "no distro at all",
			distroID: "",
			wantErr:  ErrNoDistroSelected,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Manager = &phase.Manager{
				DistroID: tt.distroID,
				Config:   &cluster.Cluster{},
			}
			a, err := NewEtcdSnapshot(tt.opts)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, a)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantName, a.Name)
			require.Empty(t, a.Results())
			for _, p := range a.Phases {
				switch p.(type) {
				case *phase.Lock, *phase.Unlock:
					t.Errorf("%s takes the cluster lock during etcd-snapshot", p.Title())
				}
			}
		})
	}
}

func TestNewEtcdRestore(t *testing.T) {
	snapshot := "/var/lib/etcd-snapshots/pre-upgrade-kc0-1.db"
	tests := []struct {
		name     string
		distroID string
		opts     EtcdRestoreOptions
		wantErr  error
	}{
		{
			name:     "k3s",
			distroID: "k3s",
			opts: EtcdRestoreOptions{
				Host:     "kc0",
				Snapshot: snapshot,
			},
		},
		{
			name:     "rke2",
			distroID: "rke2",
			opts: EtcdRestoreOptions{
				Host:     "kc0",
				Snapshot: snapshot,
			},
		},
		{
			name:     "upstream",
			distroID: "upstream",
			opts: EtcdRestoreOptions{
				Host:     "kc0",
				Snapshot: snapshot,
			},
		},
		{
			name:     "a path that would reach a shell",
			distroID: "k3s",
			opts: EtcdRestoreOptions{
				Host:     "kc0",
				Snapshot: snapshot + ";reboot",
			},
			wantErr: distrocfg.ErrInvalidSnapshotPath,
		},
		{
			name:     "no host named",
			distroID: "k3s",
			opts: EtcdRestoreOptions{
				Snapshot: snapshot,
			},
			wantErr: phase.ErrRestoreHost,
		},
		{
			name:     "k0s is not supported",
			distroID: "k0s",
			opts: EtcdRestoreOptions{
				Host:     "kc0",
				Snapshot: snapshot,
			},
			wantErr: phase.ErrRestoreUnsupported,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Manager = &phase.Manager{
				DistroID: tt.distroID,
				Config:   &cluster.Cluster{},
			}
			a, err := NewEtcdRestore(tt.opts)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, a)
				return
			}
			require.NoError(t, err)
			require.Empty(t, a.Results())
			// A restore takes the cluster lock, and gives it back after the restore phase.
			var order []string
			for _, p := range a.Phases {
				switch p.(type) {
				case *phase.Lock:
					order = append(order, "lock")
				case *phase.EtcdRestore:
					order = append(order, "restore")
				case *phase.Unlock:
					order = append(order, "unlock")
				}
			}
			require.Equal(t, []string{"lock", "restore", "unlock"}, order)
		})
	}
}
