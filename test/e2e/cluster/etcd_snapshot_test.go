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
	"os"
	"strconv"
	"strings"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

const (
	etcdSnapshotTimer   = "cargoship-etcd-snapshot.timer"
	etcdSnapshotService = "cargoship-etcd-snapshot.service"
	// etcdSnapshotDir is the package's default, which the suite leaves alone.
	etcdSnapshotDir = "/var/lib/etcd-snapshots"
	// onDemandSnapshotName is what Test_ZZ1c_EtcdSnapshotCommand saves and then looks for.
	onDemandSnapshotName = "e2e-on-demand"
	// etcdRestoreEnvVar opts a run into Test_ZZ9_EtcdRestore, which is experimental and takes the cluster down.
	etcdRestoreEnvVar = "CARGOSHIP_E2E_ETCD_RESTORE"
	// restoreMarker is a ConfigMap made after the snapshot, which a restore has to make disappear.
	restoreMarker = "cargoship-restore-marker"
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

// Test_ZZ1c_EtcdSnapshotCommand runs what `cargoship etcd-snapshot save` and `ls` run: it saves
// a named snapshot through the engine, then asserts a controller's listing names it.
func (s *ApplyPhaseSuite) Test_ZZ1c_EtcdSnapshotCommand() {
	if distroID() == distrocfg.DistroK0s {
		s.T().Skip("cargoship has no etcd snapshot support for k0s yet")
	}
	// A save leaves a snapshot behind, and this backend's hosts are somebody's own.
	name, err := backend()
	s.Require().NoError(err)
	if name == backendInventory {
		s.T().Skipf("the %s backend runs against hosts that already exist, and a save would leave a snapshot on them", backendInventory)
	}
	s.requireEngine()

	run := func(list bool) ([]phase.SnapshotResult, error) {
		manager, cleanup := s.newManager(e2e.ClusterConfigPath)
		defer cleanup()
		snapshot, err := action.NewEtcdSnapshot(action.EtcdSnapshotOptions{
			Manager: manager,
			List:    list,
			Name:    onDemandSnapshotName,
		})
		s.Require().NoError(err)
		err = snapshot.Run(s.ctx)
		return snapshot.Results(), err
	}

	saved, err := run(false)
	// The k3s example runs on sqlite unless the fleet is all controllers, see definitionFor.
	if distroID() == distrocfg.DistroK3S && !controllersOnly() {
		s.Require().ErrorIs(err, distrocfg.ErrNoEmbeddedEtcd, "a k3s server on sqlite was not refused")
		s.T().Skip("this k3s fleet runs on sqlite, so only the refusal was checked; set " + controllersOnlyEnvVar + "=1 for a save")
	}
	s.Require().NoError(err)
	s.Require().Len(saved, 1, "a save runs on exactly one controller")
	s.T().Logf("%s: %s", saved[0].Host, strings.TrimSpace(saved[0].Output))

	listed, err := run(true)
	s.Require().NoError(err)
	s.Require().NotEmpty(listed, "no controller answered the listing")

	// The snapshot is local to the controller that took it, so only one listing has to name it.
	var listings []string
	for _, result := range listed {
		listings = append(listings, result.Output)
	}
	s.Require().Containsf(strings.Join(listings, "\n"), onDemandSnapshotName, "no controller lists the %s snapshot", onDemandSnapshotName)
}

// Test_ZZ9_EtcdRestore runs what `cargoship etcd-snapshot restore` runs, then what it tells the
// operator to run next. It restores the snapshot Test_ZZ1c_EtcdSnapshotCommand saved, asserts an
// object made after that snapshot is gone, and on a fleet with more controllers resets the ones
// the restore left stopped and applies again to join them.
//
// It is last in the suite and opt-in, because it takes the cluster down and a failure leaves it so.
func (s *ApplyPhaseSuite) Test_ZZ9_EtcdRestore() {
	if on, err := strconv.ParseBool(os.Getenv(etcdRestoreEnvVar)); err != nil || !on {
		s.T().Skipf("the restore is experimental and takes the cluster down; set %s=1 to run it", etcdRestoreEnvVar)
	}
	if distroID() == distrocfg.DistroK0s {
		s.T().Skip("cargoship has no etcd snapshot support for k0s yet")
	}
	name, err := backend()
	s.Require().NoError(err)
	if name == backendInventory {
		s.T().Skipf("the %s backend runs against hosts that already exist, and a restore would replace their cluster's state", backendInventory)
	}
	if distroID() == distrocfg.DistroK3S && !controllersOnly() {
		s.T().Skip("this k3s fleet runs on sqlite, which has no etcd to restore; set " + controllersOnlyEnvVar + "=1")
	}
	s.requireEngine()

	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	snapshotDir := etcdSnapshotDir
	if distroID() != distrocfg.DistroUpstream {
		snapshotDir = dis.DataDirPath() + "/server/db/snapshots"
	}

	// The snapshot is on whichever controller Test_ZZ1c_EtcdSnapshotCommand's save ran on.
	var holder *apicluster.Host
	var snapshot string
	for _, host := range s.harness.engineHosts().Controllers() {
		s.Require().NoErrorf(host.Connect(s.ctx), "%s is not reachable", host)
		defer host.Disconnect()
		out, err := host.SudoExecOutput("ls -1t " + snapshotDir + "/" + onDemandSnapshotName + "-* | head -n 1")
		if found := strings.TrimSpace(out); err == nil && found != "" && holder == nil {
			holder, snapshot = host, found
		}
	}
	s.Require().NotNilf(holder, "no controller holds a %s snapshot; Test_ZZ1c_EtcdSnapshotCommand saves it", onDemandSnapshotName)
	holderName := holder.Hostname
	if holderName == "" {
		holderName = holder.Metadata.Hostname
	}
	s.Require().NotEmpty(holderName, "the controller holding the snapshot has no hostname to name it by")

	kubectl := func(command string, args ...any) (string, error) {
		return holder.SudoExecOutput(dis.KubectlCmdf(holder, dis.DataDirPath(), command, args...))
	}
	_, err = kubectl("create configmap %s -n default", restoreMarker)
	s.Require().NoError(err, "creating the marker the restore has to remove")

	manager, cleanup := s.newManager(e2e.ClusterConfigPath)
	defer cleanup()
	restore, err := action.NewEtcdRestore(action.EtcdRestoreOptions{
		Manager:  manager,
		Host:     holderName,
		Snapshot: snapshot,
	})
	s.Require().NoError(err)
	err = restore.Run(s.ctx)
	for _, result := range restore.Results() {
		s.T().Logf("%s: %s", result.Host, strings.TrimSpace(result.Output))
	}
	s.Require().NoError(err)

	out, err := kubectl("get configmap %s -n default", restoreMarker)
	s.Require().Errorf(err, "the marker made after the snapshot survived the restore: %s", out)
	s.Require().Contains(out+err.Error(), "NotFound", "the marker lookup failed for another reason than the marker being gone")
	out, err = kubectl("get nodes -o wide")
	s.Require().NoError(err)
	s.T().Logf("nodes after the restore:\n%s", out)

	stopped := restore.Stopped()
	s.T().Logf("controllers the restore left stopped: %v", stopped)
	if len(stopped) == 0 {
		return
	}

	// What the command prints as the next steps: reset the stopped controllers, one run each,
	// because a reset refuses to remove more than one controller in a run. Built as `cargoship
	// reset` builds it: no package, and no drain.
	for _, name := range stopped {
		resetManager, err := newBareManager(s.ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
		s.Require().NoError(err)
		reset, err := action.NewReset(action.ResetOptions{
			Manager:          resetManager,
			WorkerConcurrent: applyWorkerConcurrent,
			NoDrain:          true,
			TargetHosts:      []string{name},
		})
		s.Require().NoError(err)
		s.Require().NoErrorf(reset.Run(s.ctx), "resetting %s, which the restore left stopped", name)
	}

	applyManager, applyCleanup := s.newManager(e2e.ClusterConfigPath)
	defer applyCleanup()
	apply, err := action.NewApply(action.ApplyOptions{
		Manager:          applyManager,
		ModifyHosts:      true,
		ModifyFirewall:   true,
		WorkerConcurrent: applyWorkerConcurrent,
		UpdateKubeConfig: true,
		LabelNodes:       true,
	})
	s.Require().NoError(err)
	s.Require().NoError(apply.Run(s.ctx), "applying again to join the reset controllers")

	_, err = kubectl("wait --for=condition=Ready nodes --all --timeout=300s")
	s.Require().NoError(err, "a node was not Ready after the controllers joined again")
	out, err = kubectl("get nodes --no-headers")
	s.Require().NoError(err)
	s.Require().Lenf(strings.Split(strings.TrimSpace(out), "\n"), clusterNodeCount, "the cluster does not have every node back:\n%s", out)
}
