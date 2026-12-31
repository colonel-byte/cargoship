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
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/distro"
	"github.com/colonel-byte/cargoship/pkg/firewall"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/suite"
)

// RemovalSuite takes a host back out of the cluster: the worker the join walk added or, on a fleet
// of controllers, the first controller, which is the one the others joined through. It follows
// docs/guides/removing-hosts.md: an apply that no longer names the host refuses, a reset
// targeted at it removes it, and the apply after that goes through.
//
// It runs whole actions rather than single phases, because what is under test is how the phases
// treat a host the run names against the ones it keeps.
type RemovalSuite struct {
	suite.Suite
	ctx     context.Context
	pkgDir  string
	pkgPath string
	// removed holds the host the walk took out, for the step that adds it back.
	removed *apicluster.Host
	// stepFailed short-circuits the remaining steps, each of which needs the one before it.
	stepFailed bool
}

func (s *RemovalSuite) SetupSuite() {
	if testing.Short() {
		s.T().Skip("the removal needs a cluster the join walk added a machine to")
	}

	ctx, err := phaseCtx(context.Background())
	s.Require().NoError(err)
	s.ctx = ctx
	s.pkgDir = s.T().TempDir()

	config.CLIArch = e2e.Arch
	config.CommonOptions.TempDirectory = os.TempDir()
}

func (s *RemovalSuite) SetupTest() {
	if s.stepFailed {
		s.T().Skip("skipping: an earlier removal step failed")
	}
	s.T().Setenv("CARGOSHIP_CONFIG", "test/e2e/cargoship-config.yaml")
}

func (s *RemovalSuite) TearDownTest() {
	if s.T().Failed() {
		s.stepFailed = true
	}
}

// Test_0_Package builds the package the cluster already runs, so the applies below have no
// upgrade to do.
func (s *RemovalSuite) Test_0_Package() {
	cache, err := cachePath()
	s.Require().NoError(err)

	source := examplePackage()
	if upgradeEnabled() {
		source = exampleUpgradePackage()
	}
	definition, err := definitionFor(source, s.pkgDir)
	s.Require().NoError(err)

	s.pkgPath, err = distro.Create(s.ctx, definition, s.pkgDir, distro.CreateOptions{
		Architecture: config.CLIArch,
		CachePath:    cache,
	})
	s.Require().NoError(err)
}

// Test_1_ApplyRefusesTheMissingHost drops the host from the inventory while it is still joined.
func (s *RemovalSuite) Test_1_ApplyRefusesTheMissingHost() {
	err := s.applyWithoutRemovedHost()
	s.Require().ErrorIs(err, phase.ErrUnmanagedNodes)
	s.Require().ErrorContains(err, removedHostname())
	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	s.Require().Contains(nodes, removedHostname(), "a refused apply removed the node")
}

// Test_1a_ApplyWarnsWhenNoControllerRuns takes the same config to a cluster whose controllers are
// stopped. There is nobody to ask for the node list, so the run has to say the check did not
// happen. It is a dry run, since a real one fails later for want of a running controller.
func (s *RemovalSuite) Test_1a_ApplyWarnsWhenNoControllerRuns() {
	manager := s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	service := dis.GetControllerService()

	controllers := manager.Config.Spec.Hosts.Controllers()
	for _, host := range controllers {
		s.Require().NoError(host.StopService(s.ctx, service))
	}

	ctx, sink := phase.WithResultSink(s.ctx)
	applyErr := s.runWithoutRemovedHost(ctx, true)

	// Together, because a controller waits for its etcd peers. Before any assertion, so that a
	// failure leaves the cluster running.
	s.Require().NoError(controllers.ParallelEach(s.ctx, func(ctx context.Context, h *apicluster.Host) error {
		return h.StartService(ctx, service)
	}))
	s.requireNodesSettle()

	s.Require().NoError(applyErr)
	var warned []string
	for _, w := range sink.Result().Warnings {
		if w.Phase == (&phase.DetectRemovedHosts{}).Title() {
			warned = append(warned, w.Host)
		}
	}
	var want []string
	for _, host := range controllers.Filter(isKept) {
		want = append(want, host.ConfiguredAddress())
	}
	s.Require().ElementsMatch(want, warned)
}

// Test_2_TargetedReset removes the one host, and drains it first, which the whole-cluster reset
// walk does not.
func (s *RemovalSuite) Test_2_TargetedReset() {
	manager := s.bareManager()
	reset, err := action.NewReset(action.ResetOptions{
		Manager:          manager,
		WorkerConcurrent: applyWorkerConcurrent,
		TargetHosts:      []string{removedHostname()},
	})
	s.Require().NoError(err)
	s.Require().NoError(reset.Run(s.ctx))
}

// Test_3_OnlyTheTargetIsGone asserts both halves of a targeted reset: the host is clean and out
// of the cluster, and every other host still runs the engine.
func (s *RemovalSuite) Test_3_OnlyTheTargetIsGone() {
	manager := s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))

	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)

	for _, host := range manager.Config.Spec.Hosts {
		service := dis.GetWorkerService()
		if host.IsController() {
			service = dis.GetControllerService()
		}
		if !isRemoved(host) {
			s.Require().Truef(host.ServiceIsRunning(s.ctx, service), "%s: the reset stopped a host it was not given", host)
			continue
		}
		s.Require().Falsef(host.ServiceIsRunning(s.ctx, service), "%s: %s is still running", host, service)
		for _, leftover := range append(dis.CleanupPaths(), distrocfg.StateDir) {
			_, err := host.Stat(leftover)
			s.Require().Errorf(err, "%s: %s survived the reset", host, leftover)
		}
	}

	s.requireRemainingNodes()
}

// Test_3a_KeptControllersRestart restarts each controller that stayed. One still naming the removed
// controller as the server it joins through runs until then, and does not come back after it.
func (s *RemovalSuite) Test_3a_KeptControllersRestart() {
	if !removesController() {
		s.T().Skip("no controller was removed")
	}

	manager := s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)

	for _, host := range manager.Config.Spec.Hosts.Filter(isKept) {
		config, err := host.ReadFile(dis.ConfigPath())
		s.Require().NoError(err)
		s.Require().NotContainsf(config, "https://"+removedHostname(), "%s joins through the removed controller", host)

		members, err := host.SudoExecOutput(etcdMembers(dis, host))
		s.Require().NoError(err)
		s.Require().Lenf(strings.Split(strings.TrimSpace(members), "\n"), clusterNodeCount-1, "etcd members:\n%s", members)

		s.Require().NoErrorf(host.RestartService(s.ctx, dis.GetControllerService()), "%s did not come back", host)
	}
	s.requireNodesSettle()
	s.requireRemainingNodes()
}

// Test_4_ApplyWithoutTheHost is the apply Test_1 saw refused.
func (s *RemovalSuite) Test_4_ApplyWithoutTheHost() {
	s.Require().NoError(s.applyWithoutRemovedHost())
	s.requireRemainingNodes()
}

// Test_5_PeersForgetTheHost asserts the hosts that stayed no longer trust or resolve the one that
// left. Its address can be handed to another machine, which would inherit both.
//
// The checks do not stop at the first failure, so one run reports every host and both files.
func (s *RemovalSuite) Test_5_PeersForgetTheHost() {
	manager := s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))

	// The inventory pins no address on the container backend, so it has to be discovered first.
	manager.SetPhases(phase.Phases{&phase.GatherFacts{}})
	s.Require().NoError(manager.Run(s.ctx))

	removed := manager.Config.Spec.Hosts.Find(isRemoved)
	s.Require().NotNil(removed)
	address, err := wholeAddress(removed.PrivateAddress)
	s.Require().NoErrorf(err, "%s has no address to look for", removed)

	for _, host := range manager.Config.Spec.Hosts.Filter(isKept) {
		content, err := host.ReadFile(hostsFilePath)
		s.Require().NoError(err)
		s.Falsef(address.MatchString(content), "%s: %s still names %s:\n%s", host, hostsFilePath, removed, content)
		s.NotContainsf(strings.Fields(content), removed.Hostname, "%s: %s still names %s:\n%s", host, hostsFilePath, removed, content)

		backend := firewall.Select(s.ctx, host).Backend
		if backend == nil {
			continue
		}
		cmd, ok := firewallDump[backend.Name()]
		s.Require().Truef(ok, "no dump command known for firewall backend %q", backend.Name())
		rules, err := host.ExecOutput(cmd)
		s.Require().NoError(err)
		s.Falsef(address.MatchString(rules), "%s: %s still trusts %s:\n%s", host, backend.Name(), removed, rules)
	}

	// The steps after this read the inventory, which has to name the cluster as it now is. It is
	// written from a fresh load, so it carries nothing the gather above discovered.
	inventory := s.bareManager().Config
	s.removed = inventory.Spec.Hosts.Find(isRemoved)
	s.Require().NotNil(s.removed)
	withoutRemovedHost(&inventory.Spec)
	s.Require().NoError(writeInventories(*inventory))
}

// Test_6_RejoinListedFirst adds the controller back as the first host in the inventory. It is a
// fresh host by now, so the apply has to join it to the cluster the others form.
func (s *RemovalSuite) Test_6_RejoinListedFirst() {
	if !removesController() {
		s.T().Skip("no controller was removed")
	}

	manager := s.bareManager()
	manager.Config.Spec.Hosts = append(apicluster.Hosts{s.removed}, manager.Config.Spec.Hosts...)
	s.Require().NoError(writeInventories(*manager.Config))
	if distroID() == distrocfg.DistroK3S || distroID() == distrocfg.DistroRKE2 {
		s.interruptTheJoin()
	}
	s.Require().NoError(s.apply(s.ctx, false, applyTimeout, func(*apicluster.Spec) {}))

	manager = s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	// Asked of every controller, since each half of a split cluster looks whole from the inside.
	for _, host := range manager.Config.Spec.Hosts {
		out, err := host.SudoExecOutput(dis.KubectlCmdf(host, dis.DataDirPath(), "get nodes --no-headers"))
		s.Require().NoError(err)
		s.Require().Lenf(strings.Split(strings.TrimSpace(out), "\n"), clusterNodeCount, "%s is in a cluster of its own:\n%s", host, out)
	}
	s.requireNodesSettle()
}

// interruptTheJoin leaves the controller listed first with an engine that never joined, and every other
// controller stopped. The next apply starts them all, and the first one must not lead: k3s and RKE2
// would have it form a cluster of its own. The other distros record on the host whether it joined.
func (s *RemovalSuite) interruptTheJoin() {
	s.T().Helper()

	manager := s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	service := dis.GetControllerService()

	controllers := manager.Config.Spec.Hosts.Controllers()
	joining, members := controllers[0], controllers[1:]
	for _, member := range members {
		s.Require().NoErrorf(validAddress(member.PrivateAddress), "%s cannot be cut off from %s", joining, member)
	}
	route := func(verb string) error {
		var failed error
		for _, member := range members {
			failed = errors.Join(failed, joining.SudoExec(fmt.Sprintf("ip route %s blackhole %s/32", verb, member.PrivateAddress)))
		}
		return failed
	}
	s.Require().NoError(route("add"))
	applyErr := s.apply(s.ctx, false, interruptedApplyTimeout, func(*apicluster.Spec) {})
	stopErr := joining.StopService(s.ctx, service)
	s.Require().NoError(route("del"))
	s.Require().Error(applyErr, "the apply went through without the new controller reaching the others")
	s.Require().NoError(stopErr)

	version, err := dis.RunningVersion(joining)
	s.Require().NoErrorf(err, "%s: the interrupted apply did not install the engine", joining)
	s.T().Logf("%s has %s installed and never joined", joining, version)
	for _, data := range []string{"etcd/member/wal", "state.db"} {
		_, err := joining.Stat(path.Join(dis.DataDirPath(), "server/db", data))
		s.Require().Errorf(err, "%s holds %s without having joined", joining, data)
	}
	for _, member := range members {
		s.Require().NoError(member.StopService(s.ctx, service))
	}
}

// Test_7_ApplyResumesAnInterruptedRun stops a controller, and a worker where there is one, the way a run
// that broke off after draining it does. A plain apply has to bring both back.
func (s *RemovalSuite) Test_7_ApplyResumesAnInterruptedRun() {
	manager := s.bareManager()
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)

	hosts := manager.Config.Spec.Hosts
	leader := hosts.Controllers().First()
	victims := map[*apicluster.Host]string{hosts.Controllers().Last(): dis.GetControllerService()}
	if worker := hosts.Workers().First(); worker != nil {
		victims[worker] = dis.GetWorkerService()
	}
	for host := range victims {
		for _, command := range []string{"cordon %s", "annotate node %s cargoship.colonel-byte.dev/drained=true"} {
			s.Require().NoError(leader.SudoExec(dis.KubectlCmdf(leader, dis.DataDirPath(), command, host.Hostname)))
		}
	}
	for host, service := range victims {
		s.Require().NoError(host.StopService(s.ctx, service))
	}

	s.Require().NoError(s.apply(s.ctx, false, applyTimeout, func(*apicluster.Spec) {}))
	for host, service := range victims {
		s.Require().Truef(host.ServiceIsRunning(s.ctx, service), "%s: the apply left %s stopped", host, service)
	}
	// Exactly Ready, so a node left cordoned fails this too.
	s.requireNodesSettle()
}

// applyWithoutRemovedHost runs the apply an operator runs once the host is out of the config.
func (s *RemovalSuite) applyWithoutRemovedHost() error {
	s.T().Helper()
	return s.runWithoutRemovedHost(s.ctx, false)
}

func (s *RemovalSuite) runWithoutRemovedHost(ctx context.Context, dryRun bool) error {
	s.T().Helper()
	return s.apply(ctx, dryRun, applyTimeout, withoutRemovedHost)
}

// interruptedApplyTimeout is how long each step of an apply that is meant to fail gets.
const interruptedApplyTimeout = 4 * time.Minute

// apply runs a whole apply over the inventory as edit leaves it, giving each step up to timeout.
func (s *RemovalSuite) apply(ctx context.Context, dryRun bool, timeout time.Duration, edit func(*apicluster.Spec)) error {
	s.T().Helper()

	manager, _, err := newManager(ctx, s.pkgPath, e2e.ClusterConfigPath, applyConcurrency, timeout)
	s.Require().NoError(err)
	defer func() { s.NoError(os.RemoveAll(manager.TempDirectory)) }()

	manager.DryRun = dryRun
	edit(&manager.Config.Spec)
	defer disconnectAll(manager.Config.Spec.Hosts)

	apply, err := action.NewApply(action.ApplyOptions{
		Manager:          manager,
		ModifyHosts:      true,
		ModifyFirewall:   true,
		WorkerConcurrent: applyWorkerConcurrent,
		UpdateKubeConfig: true,
		LabelNodes:       true,
	})
	s.Require().NoError(err)
	return apply.Run(ctx)
}

// requireNodesSettle waits for every node to read Ready on several checks in a row. The first answer
// after a restart can be from before it: a stopped node reads Ready until its lease runs out.
func (s *RemovalSuite) requireNodesSettle() {
	s.T().Helper()

	passed := 0
	s.Require().Eventually(func() bool {
		nodes, err := nodeStatuses(s.ctx)
		ready := err == nil && len(nodes) > 0
		for _, status := range nodes {
			ready = ready && status == "Ready"
		}
		if !ready {
			passed = 0
			return false
		}
		passed++
		return passed >= cmp.Or(nodeReadyPasses(), phase.DefaultNodeReadyPasses)
	}, applyTimeout, phase.DefaultNodeReadyInterval, "the cluster did not come back")
}

// requireRemainingNodes asserts the cluster holds one node per kept host, each Ready.
func (s *RemovalSuite) requireRemainingNodes() {
	s.T().Helper()

	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	want := clusterNodeCount
	if removesController() {
		want--
	}
	s.Require().Len(nodes, want)
	s.Require().NotContains(nodes, removedHostname())
	for name, status := range nodes {
		// Exactly Ready: a cordoned node reads Ready,SchedulingDisabled.
		s.Require().Equalf("Ready", status, "%s is not a healthy, schedulable node", name)
	}
}

// bareManager builds a manager over the whole inventory, the host being removed included.
func (s *RemovalSuite) bareManager() *phase.Manager {
	s.T().Helper()

	manager, err := newBareManager(s.ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
	s.Require().NoError(err)
	return manager
}

// etcdMembers is the command that lists the etcd membership one member per line, from the member on
// host. kubeadm runs etcd as a static pod, whose image carries etcdctl. k0s lists them itself, as JSON.
// k3s has no etcdctl, so etcd is asked over HTTP, on the port k3s serves that on. The rke2 package puts
// etcdctl on every host instead; see enableEtcdctl.
func etcdMembers(dis distrocfg.Distro, host *apicluster.Host) string {
	switch distroID() {
	case distrocfg.DistroUpstream:
		return dis.KubectlCmdf(host, dis.DataDirPath(), kubeadmEtcdMembers, host.Hostname)
	case distrocfg.DistroK0s:
		return dis.DistroCmdf("etcd member-list") + ` | grep -o 'https://[^"]*'`
	case distrocfg.DistroK3S:
		return k3sEtcdMembers
	}
	return rke2EtcdMembers
}

const kubeadmEtcdMembers = "-n kube-system exec etcd-%s -- etcdctl --endpoints https://127.0.0.1:2379" +
	" --cacert /etc/kubernetes/pki/etcd/ca.crt --cert /etc/kubernetes/pki/etcd/server.crt" +
	" --key /etc/kubernetes/pki/etcd/server.key member list"

const k3sEtcdMembers = "curl -sSf --cacert /var/lib/rancher/k3s/server/tls/etcd/server-ca.crt" +
	" --cert /var/lib/rancher/k3s/server/tls/etcd/client.crt --key /var/lib/rancher/k3s/server/tls/etcd/client.key" +
	` -d '{}' https://127.0.0.1:2382/v3/cluster/member/list | grep -o '"peerURLs"'`

const rke2EtcdMembers = "/usr/local/bin/etcdctl --endpoints https://127.0.0.1:2379" +
	" --cacert /var/lib/rancher/rke2/server/tls/etcd/server-ca.crt" +
	" --cert /var/lib/rancher/rke2/server/tls/etcd/server-client.crt" +
	" --key /var/lib/rancher/rke2/server/tls/etcd/server-client.key member list"

// removesController reports whether the host the walk takes out is a controller. That needs a fleet
// that keeps a quorum without it, and one this suite made.
func removesController() bool {
	return provisions() && clusterWorkers == 0 && clusterControllers > 2
}

// removedHostname names that host. kubeadm and k0s bake the cluster's address into every node, and in
// this fleet it is the first controller's own where a real one has a VIP, so those lose the last.
func removedHostname() string {
	if removesController() {
		names := clusterConfig().hostnames()
		if distroID() == distrocfg.DistroUpstream || distroID() == distrocfg.DistroK0s {
			return names[len(names)-1]
		}
		return names[0]
	}
	return clusterConfig().joinHostname()
}

// withoutRemovedHost edits an inventory the way an operator does. The cluster's address goes with
// the controller that held it, so it moves to one that stays.
func withoutRemovedHost(spec *apicluster.Spec) {
	spec.Hosts = spec.Hosts.Filter(isKept)
	if removesController() {
		spec.Config.LoadBalancer = spec.Hosts.Controllers().First().PrivateAddress
	}
}

// validAddress refuses an address that is not an IP. The inventory pins none on the container
// backend, and an empty one makes a pattern that matches everything and a route to nowhere.
func validAddress(address string) error {
	if net.ParseIP(address) == nil {
		return fmt.Errorf("%q is not an IP address, which a host has only once its facts are gathered", address)
	}
	return nil
}

// wholeAddress matches address where it is not part of a longer one, so 10.0.0.7 does not match 10.0.0.79.
func wholeAddress(address string) (*regexp.Regexp, error) {
	if err := validAddress(address); err != nil {
		return nil, err
	}
	return regexp.Compile(`(^|[^0-9.])` + regexp.QuoteMeta(address) + `($|[^0-9.])`)
}

func isRemoved(host *apicluster.Host) bool {
	return host.Hostname == removedHostname()
}

func isKept(host *apicluster.Host) bool {
	return !isRemoved(host)
}

// nodeStatuses maps each node in the cluster to its status. It asks kubectl on a controller, so it
// works on a backend whose API this machine cannot reach.
func nodeStatuses(ctx context.Context) (map[string]string, error) {
	manager, err := newBareManager(ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
	if err != nil {
		return nil, err
	}
	defer disconnectAll(manager.Config.Spec.Hosts)
	if err := reconnectHosts(ctx, manager); err != nil {
		return nil, err
	}

	dis, err := action.DistroModule(distroID())
	if err != nil {
		return nil, err
	}
	leader := manager.Config.Spec.Hosts.Controllers().Find(func(h *apicluster.Host) bool {
		return h.ServiceIsRunning(ctx, dis.GetControllerService())
	})
	if leader == nil {
		return nil, fmt.Errorf("no controller is running %s", dis.GetControllerService())
	}
	out, err := leader.SudoExecOutput(dis.KubectlCmdf(leader, dis.DataDirPath(), "get nodes --no-headers"))
	if err != nil {
		return nil, err
	}

	nodes := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil, fmt.Errorf("unexpected node line %q", line)
		}
		nodes[fields[0]] = fields[1]
	}
	return nodes, nil
}
