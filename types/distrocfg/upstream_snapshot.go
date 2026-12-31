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

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

const (
	// snapshotTimer is the systemd timer a package ships to snapshot etcd on a schedule.
	snapshotTimer = "cargoship-etcd-snapshot.timer"
	// snapshotTimerUnit is where a package puts that timer on a controller.
	snapshotTimerUnit = "/etc/systemd/system/" + snapshotTimer
)

// syncSnapshotTimer is the shell script that makes systemd agree with the timer unit at the path
// that replaces the first %s, whose name replaces the second. It changes the host: it reloads
// systemd, and either starts that one timer or stops it and deletes its unit.
//
//  1. A package always uploads the unit, and renders it without a [Timer] section for a cluster
//     that has snapshots turned off, because a file a package stops uploading is never removed
//     from a host. So that section is what says the timer is wanted.
//  2. A wanted timer is restarted rather than only started, so a changed schedule takes effect.
//  3. An unwanted one is stopped, which fails harmlessly when it was never running, and its unit
//     goes with the link "systemctl enable" made, so the host is left as if it had never had one.
const syncSnapshotTimer = `
timer_unit='%s'
timer_name='%s'
enable_link="$(dirname "$timer_unit")/timers.target.wants/$timer_name"
if grep -q '^\[Timer\]' "$timer_unit"; then
  systemctl daemon-reload
  systemctl enable "$timer_name"
  systemctl restart "$timer_name"
else
  systemctl stop "$timer_name" || true
  rm -f "$timer_unit" "$enable_link"
  systemctl daemon-reload
fi`

// syncSnapshotTimer starts the etcd snapshot timer a package shipped to a controller, or removes
// it once the cluster has turned snapshots off. A host the package put no timer on is left alone.
func (d *Upstream) syncSnapshotTimer(host *cluster.Host) error {
	if !host.IsController() || !host.FileExist(snapshotTimerUnit) {
		return nil
	}
	if err := host.SudoExec(fmt.Sprintf(syncSnapshotTimer, snapshotTimerUnit, snapshotTimer)); err != nil {
		return fmt.Errorf("syncing %s: %w", snapshotTimer, err)
	}
	return nil
}
