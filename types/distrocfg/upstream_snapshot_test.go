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

package distrocfg

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// TestSyncSnapshotTimerLeavesOtherHostsAlone covers the hosts that must see no systemd call at
// all, and confirms a controller holding the unit is the one that reaches the script.
func TestSyncSnapshotTimerLeavesOtherHostsAlone(t *testing.T) {
	d := newTestUpstream()

	tests := []struct {
		name    string
		role    string
		hasUnit bool
		wantErr error
	}{
		{
			name:    "worker with the unit",
			role:    cluster.RoleWorker,
			hasUnit: true,
		},
		{
			name: "controller the package put no timer on",
			role: cluster.RoleController,
		},
		{
			name:    "controller with the unit",
			role:    cluster.RoleController,
			hasUnit: true,
			// An unconnected test host cannot run a command, so this is the script being reached.
			wantErr: cluster.ErrNotConnected,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeHost{fileExist: map[string]bool{snapshotTimerUnit: tt.hasUnit}}
			err := d.syncSnapshotTimer(fake.attach(&cluster.Host{Role: tt.role}))
			if tt.wantErr == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

// TestSyncSnapshotTimerScript runs the script itself against a systemctl that records its
// arguments, since a reversed condition would start a timer the cluster turned off.
func TestSyncSnapshotTimerScript(t *testing.T) {
	tests := []struct {
		name     string
		unit     string
		want     string
		wantUnit bool
	}{
		{
			name:     "a unit with a timer section is enabled and restarted",
			unit:     "# header\n[Unit]\nDescription=x\n[Timer]\nOnCalendar=daily\n",
			want:     "daemon-reload\nenable cargoship-etcd-snapshot.timer\nrestart cargoship-etcd-snapshot.timer\n",
			wantUnit: true,
		},
		{
			name: "a unit with no timer section is stopped and removed",
			unit: "# header\n",
			want: "stop cargoship-etcd-snapshot.timer\ndaemon-reload\n",
		},
		{
			name: "an empty unit is stopped and removed",
			unit: "",
			want: "stop cargoship-etcd-snapshot.timer\ndaemon-reload\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			unit := filepath.Join(dir, snapshotTimer)
			calls := filepath.Join(dir, "calls")
			require.NoError(t, os.WriteFile(unit, []byte(tt.unit), 0o600))
			// The stop fails, as it does on a host where no timer was ever running.
			systemctl := "#!/bin/sh\necho \"$@\" >> " + calls + "\n[ \"$1\" != stop ]\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "systemctl"), []byte(systemctl), 0o700)) //nolint:gosec // a test stub that has to be executable

			cmd := exec.Command("sh", "-c", fmt.Sprintf(syncSnapshotTimer, unit, snapshotTimer)) //nolint:gosec // the script under test
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			require.NoError(t, err, string(out))

			got, err := os.ReadFile(calls)
			require.NoError(t, err)
			require.Equal(t, tt.want, string(got))
			_, err = os.Stat(unit)
			require.Equal(t, tt.wantUnit, err == nil, "unit file present")
		})
	}
}
