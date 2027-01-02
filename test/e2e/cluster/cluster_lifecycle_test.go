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
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/distro"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/test"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/suite"
)

// This file holds the steps of ApplyPhaseSuite that are not apply phases: building the
// package the phases install, the prepare that runs ahead of apply, and the checks that close
// the run out once every phase has been asserted. The phases themselves live in the numbered
// files mirroring pkg/phase, and take their method number from that file. These steps have
// no phase number to take, so they use the two ends of the ordering: Test_00 and Test_01 sort
// before every phase, and Test_ZZ1 onwards sort after every phase, because a letter sorts
// after a digit.
//
// It also holds ResetSuite, the teardown walk, which runs after the upgrade walk rather than
// at the end of the apply one.
//
// Every step here calls the same package the matching CLI command calls -- distro.Create for
// create, action.NewPrepare for prepare, and so on -- rather than shelling out to a built
// binary, so the suite runs from a bare checkout with nothing under build/. Each one builds
// its own manager and removes its own temp directory, the way a separate CLI process would.

// exampleDefinitions maps distroID to the definition the suite packages and installs, and the
// engine version it ships. The version is spelled out rather than read back from the package,
// so that the manager step compares the loaded package against something that did not come
// from the same file it is testing. Keyed by distroID so distroEnvVar picks both at once.
var exampleDefinitions = map[string]struct { //nolint:gochecknoglobals
	path    string
	version string
}{
	"rke2": {path: "example/rke2-multi-cni-cilium/v1_36/v1.36.4-rke2r1", version: "1.36.4-rke2r1"},
	"k3s":  {path: "example/k3s-flannel/v1_36/v1.36.4-k3s1", version: "1.36.4-k3s1"},
	// Upstream kubeadm. Cilium to match the rke2 entry, and the same minor as the other
	// two so a walk against one distro is comparable to a walk against another.
	"upstream": {path: "example/upstream-cilium/v1_36/v1.36.5", version: "1.36.5"},
	"k0s":      {path: "example/k0s-kuberouter/v1_36/v1.36.8-k0s.0", version: "1.36.8-k0s.0"},
	// rke2 for a fleet of containers; see containersEnvVar. It is a package and not a distro ID.
	lxcDefinition: {path: "example/rke2-lxc/v1_37/v1.37.4-rke2r1", version: "1.37.4-rke2r1"},
}

const lxcDefinition = "rke2-lxc"

// definitionKey is the exampleDefinitions entry this run installs.
func definitionKey() string {
	if containers() {
		return lxcDefinition
	}
	return distroID()
}

// examplePackage is the distro definition the suite packages and installs.
func examplePackage() string {
	return exampleDefinitions[definitionKey()].path
}

// installedVersion is the engine version examplePackage ships.
func installedVersion() string {
	return exampleDefinitions[definitionKey()].version
}

// zarfPackageEnvVar makes the apply walk build its package as a Zarf package, as `create --zarf`
// does, so every step of the walk installs from one.
const zarfPackageEnvVar = "CARGOSHIP_E2E_ZARF_PACKAGE"

// zarfPackage reports whether the run was asked for that.
func zarfPackage() bool {
	on, err := strconv.ParseBool(os.Getenv(zarfPackageEnvVar))
	return err == nil && on
}

// Test_00_CreatePackage builds the distro package every later step installs. It builds it
// from a copy of the example definition with the sysctls a container cannot apply removed:
// see test.ContainerSafeDefinition.
func (s *ApplyPhaseSuite) Test_00_CreatePackage() {
	cache, err := cachePath()
	s.Require().NoError(err)

	definition, err := definitionFor(examplePackage(), s.pkgDir)
	s.Require().NoError(err)

	pkgPath, err := distro.Create(s.ctx, definition, s.pkgDir, distro.CreateOptions{
		Architecture: config.CLIArch,
		CachePath:    cache,
		Zarf:         zarfPackage(),
	})
	s.Require().NoError(err)
	s.Require().FileExists(pkgPath)
	// Asserted, so a run that asked for a Zarf package cannot pass having installed an ordinary one.
	s.Require().Equal(zarfPackage(), strings.HasPrefix(filepath.Base(pkgPath), "zarf-package-"), pkgPath)
	s.pkgPath = pkgPath
}

// Test_01_Prepare runs the prepare action, the separate phase list that readies the hosts
// before apply. It runs whole rather than phase by phase because it is its own action, not
// part of the apply order this suite walks.
func (s *ApplyPhaseSuite) Test_01_Prepare() {
	manager, cleanup := s.newManager(e2e.ClusterConfigPath)
	defer cleanup()

	err := action.NewPrepare(action.PrepareOptions{
		Manager:       manager,
		ModifyModules: true,
	}).Run(s.ctx)
	s.Require().NoError(err)
}

// e2eKernelModule is one the engine needs and a fresh image has not loaded.
const e2eKernelModule = "br_netfilter"

// Test_02_PrepareLoadsKernelModules runs prepare with a module to add, which reboots every host.
// The hosts have to be back, with the module loaded, by the time prepare returns, and a second
// prepare has to leave them alone. The rest of the walk then installs on hosts that rebooted.
func (s *ApplyPhaseSuite) Test_02_PrepareLoadsKernelModules() {
	s.requireRebootableHosts()
	prepare := func() {
		manager, cleanup := s.newManager(e2e.ClusterConfigPath)
		defer cleanup()
		manager.Distro.Spec.Config.OS.Kernel = []string{e2eKernelModule}
		s.Require().NoError(action.NewPrepare(action.PrepareOptions{
			Manager:       manager,
			ModifyModules: true,
		}).Run(s.ctx))
	}

	before := s.bootIDs("")
	prepare()
	rebooted := s.bootIDs(e2eKernelModule)
	for name, id := range before {
		s.Require().NotEqualf(id, rebooted[name], "%s did not reboot", name)
	}

	prepare()
	s.Require().Equal(rebooted, s.bootIDs(e2eKernelModule), "a prepare with nothing to add rebooted a host")
}

func (s *ApplyPhaseSuite) requireRebootableHosts() {
	if name, err := backend(); err != nil || containers() || (name != backendMicroVM && name != backendIncus) {
		s.T().Skip("rebooting a host needs a virtual machine this suite created")
	}
}

// bootIDs returns the boot every host is on, having checked that module is loaded there when one is
// named. One attempt per host with no retry, so a host still on its way down or up is a failure.
func (s *ApplyPhaseSuite) bootIDs(module string) map[string]string {
	s.T().Helper()
	manager, err := newBareManager(s.ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
	s.Require().NoError(err)
	ids := map[string]string{}
	for _, host := range manager.Config.Spec.Hosts {
		s.Require().NoErrorf(host.Connect(s.ctx), "%s is not reachable", host)
		ids[host.Hostname], err = host.ReadFile("/proc/sys/kernel/random/boot_id")
		s.Require().NoError(err)
		if module != "" {
			_, err = host.Stat("/sys/module/" + module)
			s.Require().NoErrorf(err, "%s: %s is not loaded", host, module)
		}
		host.Disconnect()
	}
	return ids
}

// Test_ZZ1_ClusterHealthy waits for every node the inventory named to report Ready, proving
// the phases the suite just walked produced a working cluster and not only the right files.
func (s *ApplyPhaseSuite) Test_ZZ1_ClusterHealthy() {
	s.requireEngine()
	s.requireClusterAPI()
	t := s.T()
	cs, err := e2e.KubeClient(t)
	s.Require().NoError(err)
	s.Require().NoError(test.WaitForNodesReady(context.Background(), cs, clusterNodeCount, 5*time.Minute))
}

// Test_ZZ2_ApplyIsIdempotent re-runs the whole apply against the already-bootstrapped
// cluster, proving the manager routes through the upgrade phases instead of re-initializing.
// It is also the only step that exercises action.NewApply's own wiring, since the phase
// tests build each phase themselves.
func (s *ApplyPhaseSuite) Test_ZZ2_ApplyIsIdempotent() {
	s.requireEngine()
	manager, cleanup := s.newManager(e2e.ClusterConfigPath)
	defer cleanup()

	apply, err := action.NewApply(action.ApplyOptions{
		Manager:          manager,
		ModifyHosts:      true,
		ModifyFirewall:   true,
		WorkerConcurrent: applyWorkerConcurrent,
		UpdateKubeConfig: true,
		LabelNodes:       true,
	})
	s.Require().NoError(err)

	err = apply.Run(s.ctx)
	s.Require().NoError(err)
}

// Test_ZZ3_ApplyDryRunConverges re-runs the apply as a dry run, now that the cluster is up, and
// asserts it reports fewer phases than the same dry run reported over nodes with nothing on them.
//
// That is the claim logDryRunSummary makes: the report comes from ShouldRun filtering against
// live state, not from the phase list. An installed cluster has no install phases left to do, so
// a report that did not shrink would be a static roster -- which is the failure a dry run over a
// running cluster would be read as truth.
//
// It needs the count the dry-run walk recorded, so it skips when that walk did not run.
func (s *ApplyPhaseSuite) Test_ZZ3_ApplyDryRunConverges() {
	s.requireEngine()
	if dryRunPlannedFresh == 0 {
		s.T().Skip("the dry-run walk did not run, so there is nothing to compare against")
	}

	manager, cleanup := s.newManager(e2e.ClusterConfigPath)
	defer cleanup()
	manager.DryRun = true

	ctx, sink := phase.WithResultSink(s.ctx)
	apply, err := action.NewApply(action.ApplyOptions{
		Manager:          manager,
		ModifyHosts:      true,
		ModifyFirewall:   true,
		WorkerConcurrent: applyWorkerConcurrent,
		UpdateKubeConfig: true,
		LabelNodes:       true,
	})
	s.Require().NoError(err)

	err = apply.Run(ctx)
	s.Require().NoError(err)

	planned := len(sink.Result().Planned)
	s.Require().Lessf(planned, dryRunPlannedFresh,
		"a dry run over an installed cluster reported %d phases, the same run over fresh nodes reported %d: the report is not derived from host state",
		planned, dryRunPlannedFresh)
}

// e2eApplyKernelModule is a second module, so that the running cluster has one to gain.
const e2eApplyKernelModule = "ip_vs"

// Test_ZZ4_ApplyLoadsKernelModules gives a running cluster's package a module to add. Every node is
// drained, rebooted and put back, one at a time, and a second apply leaves them alone.
func (s *ApplyPhaseSuite) Test_ZZ4_ApplyLoadsKernelModules() {
	s.requireEngine()
	s.requireRebootableHosts()

	before := s.bootIDs("")
	s.Require().NoError(s.applyKernelModules(applyTimeout))
	rebooted := s.bootIDs(e2eApplyKernelModule)
	for name, id := range before {
		s.Require().NotEqualf(id, rebooted[name], "%s did not reboot", name)
	}
	s.requireNodesReady(len(before))

	s.Require().NoError(s.applyKernelModules(applyTimeout))
	s.Require().Equal(rebooted, s.bootIDs(e2eApplyKernelModule), "an apply with nothing to add rebooted a host")
}

// refusedApplyTimeout is what each step gets of an apply that waits for an engine that cannot start.
const refusedApplyTimeout = 2 * time.Minute

// Test_ZZ5_ApplyRetriesAKernelModuleReboot marks one host the way a reboot that failed leaves it, and
// the next apply has to reboot that one alone. With an etcd quorum to lose, another controller is
// down meanwhile: the apply refuses while its engine cannot start, and starts it once it can.
func (s *ApplyPhaseSuite) Test_ZZ5_ApplyRetriesAKernelModuleReboot() {
	s.requireEngine()
	s.requireRebootableHosts()
	manager, err := newBareManager(s.ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
	s.Require().NoError(err)
	hosts := manager.Config.Spec.Hosts
	defer disconnectAll(hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	service := dis.GetControllerService()

	before := s.bootIDs(e2eApplyKernelModule)
	controllers := hosts.Controllers()
	marked := controllers.Last()
	s.Require().NoError(marked.WriteFile("/run/cargoship-reboot-pending", "", "0600"))

	if len(controllers) >= 3 {
		down := controllers[1]
		override := "/run/systemd/system/" + service + ".service.d"
		s.Require().NoError(down.SudoExec("mkdir -p " + override))
		s.Require().NoError(down.WriteFile(override+"/e2e.conf", "[Service]\nExecStartPre=/bin/false\n", "0644"))
		s.Require().NoError(down.SudoExec("systemctl daemon-reload"))
		s.Require().NoError(down.StopService(s.ctx, service))

		s.Require().ErrorContains(s.applyKernelModules(refusedApplyTimeout), "not taking another controller down")
		s.Require().Equal(before, s.bootIDs(e2eApplyKernelModule), "a host was rebooted beside a controller that is down")

		s.Require().NoError(down.SudoExec("rm -r " + override))
		s.Require().NoError(down.SudoExec("systemctl daemon-reload"))
		s.Require().NoError(down.StopService(s.ctx, service))
	}

	s.Require().NoError(s.applyKernelModules(applyTimeout))
	after := s.bootIDs(e2eApplyKernelModule)
	s.Require().NotEqualf(before[marked.Hostname], after[marked.Hostname], "%s still owed a reboot", marked)
	delete(before, marked.Hostname)
	delete(after, marked.Hostname)
	s.Require().Equal(before, after, "a host that owed no reboot was rebooted")
	s.requireNodesReady(len(hosts))
}

// applyKernelModules runs an apply of the package with both modules listed.
func (s *ApplyPhaseSuite) applyKernelModules(timeout time.Duration) error {
	s.T().Helper()
	manager, _, err := newManager(s.ctx, s.pkgPath, e2e.ClusterConfigPath, applyConcurrency, timeout)
	s.Require().NoError(err)
	defer func() { s.NoError(os.RemoveAll(manager.TempDirectory)) }()
	defer disconnectAll(manager.Config.Spec.Hosts)

	manager.Distro.Spec.Config.OS.Kernel = []string{e2eKernelModule, e2eApplyKernelModule}
	apply, err := action.NewApply(action.ApplyOptions{
		Manager:          manager,
		ModifyHosts:      true,
		ModifyFirewall:   true,
		WorkerConcurrent: applyWorkerConcurrent,
	})
	s.Require().NoError(err)
	return apply.Run(s.ctx)
}

// requireNodesReady fails unless the cluster has want nodes, every one Ready and schedulable.
func (s *ApplyPhaseSuite) requireNodesReady(want int) {
	s.T().Helper()
	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	s.Require().Len(nodes, want)
	for name, status := range nodes {
		s.Require().Equalf("Ready", status, "%s was left unready or cordoned", name)
	}
}

// newManager builds a package-loading manager for one of the actions above, along with the
// cleanup that removes the package it extracted. Each action gets its own, because each CLI
// command gets its own.
func (s *ApplyPhaseSuite) newManager(configPath string) (*phase.Manager, func()) {
	s.T().Helper()

	manager, _, err := newManager(s.ctx, s.pkgPath, configPath, applyConcurrency, applyTimeout)
	s.Require().NoError(err)

	return manager, func() { s.NoError(os.RemoveAll(manager.TempDirectory)) }
}

// ResetSuite tears the distro back off the nodes and confirms what that leaves behind. It is
// the last of the four walks TestClusterPhases runs, and the only place reset runs, because
// every other cluster test depends on the install still being there.
//
// It is its own suite rather than two more Test_ZZ methods on ApplyPhaseSuite so that the join
// and upgrade walks can run in between. Neither step loads a package -- reset and kube-config both
// build a bare manager -- so it needs no harness and no package path, only the distro ID.
type ResetSuite struct {
	suite.Suite
	ctx context.Context
	// stepFailed short-circuits the post-reset check when the reset itself failed, which
	// would otherwise report a second failure about a cluster that was never torn down.
	stepFailed bool
}

func (s *ResetSuite) SetupSuite() {
	if testing.Short() {
		s.T().Skip("reset needs a bootloose cluster with the distro installed")
	}

	ctx, err := phaseCtx(context.Background())
	s.Require().NoError(err)
	s.ctx = ctx
}

func (s *ResetSuite) SetupTest() {
	if s.stepFailed {
		s.T().Skip("skipping: an earlier reset step failed")
	}
	s.T().Setenv("CARGOSHIP_CONFIG", "test/e2e/cargoship-config.yaml")
}

func (s *ResetSuite) TearDownTest() {
	if s.T().Failed() {
		s.stepFailed = true
	}
}

// Test_0_ResetDryRunLeavesTheClusterUp runs the reset the next step runs for real, with the
// dry-run flag set, against the cluster the three walks before it built. Reset is the most
// destructive thing cargoship does, so "a dry run changes nothing" has to be asserted where the
// change would be visible: the nodes are still Ready afterwards, the engine is still running on
// every controller, and the delete phases were reported rather than run.
//
// It runs before Test_1_Reset because this is the only point in the suite where a live cluster
// still exists. The complementary case -- a reset dry run with no running controller, which is
// what found the nil-leader crash in PR #312 -- is in DryRunSuite, against nodes nothing was ever
// installed on.
func (s *ResetSuite) Test_0_ResetDryRunLeavesTheClusterUp() {
	manager := s.newBareManager(e2e.ClusterConfigPath)
	manager.DryRun = true

	ctx, sink := phase.WithResultSink(s.ctx)
	reset, err := action.NewReset(action.ResetOptions{
		Manager:          manager,
		WorkerConcurrent: applyWorkerConcurrent,
		NoDrain:          true,
	})
	s.Require().NoError(err)
	s.Require().NoError(reset.Run(ctx))

	// The delete and uninstall phases declare no dry-run path, so a dry run has to have reported
	// them. Finding none reported on a cluster that is up would mean the run decided there was
	// nothing to tear down.
	s.Require().NotEmpty(sink.Result().Planned, "a reset dry run over a live cluster reported no phases")

	// The node check needs the API server reachable from here, which it is not on the
	// microvm backend: the fleet's nodes sit on a private segment and only the leader's
	// forwarded ports reach the host. Test_ZZ1_ClusterHealthy guards the same call and
	// this one did not, so a VM run failed here on reachability rather than on anything
	// the reset did. The phase assertions above still run either way.
	if reachesClusterAPI(manager.Config.Spec.Config.LoadBalancer) {
		cs, err := e2e.KubeClient(s.T())
		s.Require().NoError(err)
		s.Require().NoError(test.WaitForNodesReady(context.Background(), cs, len(manager.Config.Spec.Hosts), time.Minute),
			"a reset dry run took nodes out of the cluster")
	}

	s.Require().NoError(reconnectHosts(s.ctx, manager))
	defer disconnectAll(manager.Config.Spec.Hosts)

	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	service := dis.GetControllerService()
	for _, host := range manager.Config.Spec.Hosts.Controllers() {
		s.Require().Truef(host.ServiceIsRunning(s.ctx, service),
			"%s: a reset dry run stopped %s", host, service)
	}
}

// Test_1_Reset removes the distro from every node in the inventory.
func (s *ResetSuite) Test_1_Reset() {
	manager := s.newBareManager(e2e.ClusterConfigPath)

	reset, err := action.NewReset(action.ResetOptions{
		Manager:          manager,
		WorkerConcurrent: applyWorkerConcurrent,
		NoDrain:          true,
	})
	s.Require().NoError(err)
	s.Require().NoError(reset.Run(s.ctx))
}

// Test_2_ResetRemovesWhatItManages asserts the hosts carry none of the engine's paths once the
// reset has run.
//
// `cargoship reset --help` promises "the engine and the data it wrote", and until this existed
// nothing checked the second half. The uninstall guarded every removal on Host.FileExist,
// which is `test -f` and therefore false for a directory -- so the data directory, the config
// directory and /etc/cargoship were all skipped, silently, because nothing was attempted and
// nothing failed. A reset reported success having left 2.3G in /var/lib/rancher/rke2 and a
// config.yaml naming the cluster that had just been torn down.
//
// The paths come from the distro rather than being written out here, so a distro that starts
// managing another one is covered without this test being touched.
func (s *ResetSuite) Test_2_ResetRemovesWhatItManages() {
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)

	manager := s.newBareManager(e2e.ClusterConfigPath)
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager), "could not reach the hosts to assert on them")

	paths := append(dis.CleanupPaths(), distrocfg.StateDir) //nolint:gocritic // a fresh slice is wanted here
	s.Require().NotEmpty(paths, "the distro named no paths, so this would assert nothing")

	for _, host := range manager.Config.Spec.Hosts {
		for _, path := range paths {
			_, err := host.Stat(path)
			s.Require().Errorf(err, "%s: %s survived the reset", host, path)
		}
		// A package that refuses to go only warns, so a reset passes with the engine still installed.
		s.requireNoLeftovers(host)
		// The one thing a reset keeps on purpose: deleting backups with the cluster is the unsafe direction.
		if distroID() == distrocfg.DistroUpstream && host.IsController() {
			s.NoErrorf(host.SudoExec("ls "+etcdSnapshotDir+"/*.db"), "%s: the reset deleted the etcd snapshots", host)
		}
	}
}

// resetLeftovers maps distroID to checks for what the engine's own reset leaves to its caller. Each has
// to fail on a host that was reset.
var resetLeftovers = map[string]map[string]string{ //nolint:gochecknoglobals
	distrocfg.DistroUpstream: {
		"command -v kubeadm":                               "kubeadm installed",
		"command -v containerd":                            "containerd installed",
		"test -e /etc/containerd":                          "containerd's config",
		"test -e /var/lib/containerd":                      "containerd's image store",
		"ip -o link | grep -E 'cilium_|flannel'":           "a CNI interface",
		"iptables-save | grep -E 'KUBE-|CILIUM_'":          "iptables rules",
		"ip6tables-save | grep -E 'KUBE-|CILIUM_'":         "ip6tables rules",
		"dnf versionlock list | grep -E 'kube|containerd'": "a dnf version lock",
		"systemctl is-enabled " + etcdSnapshotTimer:        "the etcd snapshot timer enabled",
		"test -e /etc/systemd/system/" + etcdSnapshotTimer: "the etcd snapshot timer's unit",
	},
	distrocfg.DistroK0s: {
		"test -e /usr/local/bin/k0s":            "k0s installed",
		"pgrep -f '/var/lib/k0s/[b]in'":         "a k0s process",
		"ip -o link | grep kube-bridge":         "a CNI interface",
		"iptables-save | grep -E 'KUBE-|CNI-'":  "iptables rules",
		"ip6tables-save | grep -E 'KUBE-|CNI-'": "ip6tables rules",
	},
}

// requireNoLeftovers asserts the host kept nothing resetLeftovers names.
func (s *ResetSuite) requireNoLeftovers(host *apicluster.Host) {
	s.T().Helper()

	// Each check below has to fail, which every command does on a host that does not answer.
	s.Require().NoErrorf(host.SudoExec("true"), "%s: does not answer after the reset", host)
	for check, what := range resetLeftovers[distroID()] {
		s.Errorf(host.SudoExec(check), "%s: the reset left %s", host, what)
	}
}

// Test_3_PostReset confirms kube-config can no longer find a running controller once the
// distro has been torn down, and that it leaves the kubeconfig it cannot refresh in place.
func (s *ResetSuite) Test_3_PostReset() {
	manager := s.newBareManager(e2e.ClusterConfigPath)
	manager.Config.Spec.Hosts = apicluster.Hosts{manager.Config.Spec.Hosts.Controllers().First()}

	// The action fails partway through its phase list, so its own Disconnect phase never
	// runs and the SSH connection it opened has to be closed here.
	defer func() {
		for _, host := range manager.Config.Spec.Hosts {
			host.Disconnect()
		}
	}()

	kubeConfig, err := action.NewKubeConfig(action.KubeConfigOptions{Manager: manager})
	s.Require().NoError(err)

	err = kubeConfig.Run(s.ctx)
	s.Require().Error(err)

	_, err = os.Stat(kubeconfigPath)
	s.Require().NoError(err)
}

// newBareManager builds a manager for the actions that load no package. The distro ID is
// spelled out rather than read from a package, which is also where the CLI's --distro flag
// default comes from.
func (s *ResetSuite) newBareManager(configPath string) *phase.Manager {
	s.T().Helper()

	manager, err := newBareManager(s.ctx, configPath, distroID(), applyConcurrency)
	s.Require().NoError(err)

	return manager
}
