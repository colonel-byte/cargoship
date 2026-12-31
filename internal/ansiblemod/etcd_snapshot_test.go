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

package ansiblemod

import (
	"context"
	"errors"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

// listingDistro answers a listing without a host to ask.
type listingDistro struct {
	distrocfg.Distro
}

func (listingDistro) SaveSnapshot(context.Context, *cluster.Host, string) (string, error) {
	return "", errors.New("not asked to save")
}

func (listingDistro) ListSnapshots(context.Context, *cluster.Host) (string, error) {
	return "pre-upgrade-kc0-1.db", nil
}

// TestRunEtcdSnapshotReportsWhatTheEngineSaid runs the real phase where the command would, since
// the listing is the whole point of the task and the module has taken over standard output.
func TestRunEtcdSnapshotReportsWhatTheEngineSaid(t *testing.T) {
	argv := []string{"cargoship_etcd_snapshot", writeArgs(t, `{"command": "ls", "inventory": `+minimalInventory+`}`)}

	code, out := runModule(t, "etcd_snapshot", argv, func(ctx context.Context, _ []string) error {
		fleet := &cluster.Cluster{}
		fleet.Spec.Hosts = cluster.Hosts{
			{
				Role: cluster.RoleController,
			},
		}
		p := &phase.EtcdSnapshot{
			Distro: listingDistro{},
			List:   true,
		}
		if err := p.Prepare(ctx, fleet, nil); err != nil {
			return err
		}
		return p.Run(ctx)
	})
	require.Equal(t, 0, code)

	resp := decodeOne(t, out)
	require.False(t, resp.Failed, resp.Msg)
	require.Len(t, resp.Cargoship.Snapshots, 1)
	require.Equal(t, "pre-upgrade-kc0-1.db", resp.Cargoship.Snapshots[0].Output)
}
