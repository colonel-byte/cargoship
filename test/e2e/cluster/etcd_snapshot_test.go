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

package cluster

import (
	"strings"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

const (
	etcdSnapshotTimer   = "cargoship-etcd-snapshot.timer"
	etcdSnapshotService = "cargoship-etcd-snapshot.service"
	// etcdSnapshotDir is the package's default, which the suite leaves alone.
	etcdSnapshotDir = "/var/lib/etcd-snapshots"
)

// enableEtcdSnapshot turns on the upstream package's scheduled etcd snapshots, which are off
// by default. Only that package declares the value, and its schema refuses a key it does not.
func enableEtcdSnapshot(inv *apicluster.Cluster) {
	if distroID() != distrocfg.DistroUpstream {
		return
	}
	if inv.Spec.Config.Values == nil {
		inv.Spec.Config.Values = map[string]any{}
	}
	inv.Spec.Config.Values["cargoship"] = map[string]any{
		"etcd": map[string]any{
			"snapshot": map[string]any{"enabled": true},
		},
	}
}

// Test_ZZ1b_EtcdSnapshot asserts every controller has the snapshot timer waiting, that running
// the service by hand leaves a snapshot etcdutl can read, and that no worker was given either.
// It starts the service rather than waiting for the timer, whose schedule is twice a day.
func (s *ApplyPhaseSuite) Test_ZZ1b_EtcdSnapshot() {
	if distroID() != distrocfg.DistroUpstream {
		s.T().Skipf("only the upstream package ships scheduled etcd snapshots, and this run installs %s", distroID())
	}
	s.requireEngine()

	// Test_99_Disconnect has already closed the walk's connections.
	for _, host := range s.harness.engineHosts() {
		s.Require().NoErrorf(host.Connect(s.ctx), "%s is not reachable", host)
		defer host.Disconnect()

		if !host.IsController() {
			s.Require().Errorf(host.SudoExec("test -e /etc/systemd/system/"+etcdSnapshotTimer),
				"%s: a worker was given the snapshot timer", host)
			continue
		}

		s.Require().NoErrorf(host.SudoExec("systemctl is-enabled "+etcdSnapshotTimer), "%s: the timer is not enabled", host)
		s.Require().NoErrorf(host.SudoExec("systemctl is-active "+etcdSnapshotTimer), "%s: the timer is not waiting", host)

		s.Require().NoErrorf(host.SudoExec("systemctl start "+etcdSnapshotService),
			"%s: the snapshot service failed; see journalctl -u %s", host, etcdSnapshotService)
		snapshot, err := host.SudoExecOutput("ls -1t " + etcdSnapshotDir + "/etcd-snapshot-*.db | head -n 1")
		s.Require().NoErrorf(err, "%s: no snapshot in %s", host, etcdSnapshotDir)
		snapshot = strings.TrimSpace(snapshot)
		s.Require().NotEmptyf(snapshot, "%s: no snapshot in %s", host, etcdSnapshotDir)

		status, err := host.SudoExecOutput("/usr/local/bin/etcdutl snapshot status " + snapshot)
		s.Require().NoErrorf(err, "%s: etcdutl cannot read %s", host, snapshot)
		s.T().Logf("%s: %s: %s", host, snapshot, strings.TrimSpace(status))

		mode, err := host.SudoExecOutput("stat -c %a " + etcdSnapshotDir)
		s.Require().NoError(err)
		s.Require().Equalf("700", strings.TrimSpace(mode), "%s: %s is readable by others", host, etcdSnapshotDir)
	}
}
