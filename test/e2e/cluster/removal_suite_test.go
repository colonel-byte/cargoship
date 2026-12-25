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
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/distro"
	"github.com/colonel-byte/cargoship/pkg/firewall"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/test"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/suite"
)

// RemovalSuite takes the worker the join walk added back out of the cluster, following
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
	definition, err := test.ContainerSafeDefinition(source, s.pkgDir)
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
	s.Require().ErrorContains(err, clusterConfig().joinHostname())
	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	s.Require().Contains(nodes, clusterConfig().joinHostname(), "a refused apply removed the node")
}

// Test_2_TargetedReset removes the one host, and drains it first, which the whole-cluster reset
// walk does not.
func (s *RemovalSuite) Test_2_TargetedReset() {
	manager := s.bareManager()
	reset, err := action.NewReset(action.ResetOptions{
		Manager:          manager,
		WorkerConcurrent: applyWorkerConcurrent,
		TargetHosts:      []string{clusterConfig().joinHostname()},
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
		for _, path := range append(dis.CleanupPaths(), distrocfg.StateDir) {
			_, err := host.Stat(path)
			s.Require().Errorf(err, "%s: %s survived the reset", host, path)
		}
	}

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

	removed := manager.Config.Spec.Hosts.Find(isRemoved)
	s.Require().NotNil(removed)
	// Whole address only, so 10.0.0.7 does not match 10.0.0.79.
	address := regexp.MustCompile(`(^|[^0-9.])` + regexp.QuoteMeta(removed.PrivateAddress) + `($|[^0-9.])`)

	for _, host := range manager.Config.Spec.Hosts.Filter(isKept) {
		content, err := host.ReadFile(hostsFilePath)
		s.Require().NoError(err)
		s.Falsef(address.MatchString(content), "%s: %s still names %s:\n%s", host, hostsFilePath, removed, content)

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
}

// applyWithoutRemovedHost runs the apply an operator runs once the host is out of the config.
func (s *RemovalSuite) applyWithoutRemovedHost() error {
	s.T().Helper()

	manager, _, err := newManager(s.ctx, s.pkgPath, e2e.ClusterConfigPath, applyConcurrency, applyTimeout)
	s.Require().NoError(err)
	defer func() { s.NoError(os.RemoveAll(manager.TempDirectory)) }()

	all := len(manager.Config.Spec.Hosts)
	manager.Config.Spec.Hosts = manager.Config.Spec.Hosts.Filter(isKept)
	s.Require().Len(manager.Config.Spec.Hosts, all-1)
	defer disconnectAll(manager.Config.Spec.Hosts)

	apply, err := action.NewApply(action.ApplyOptions{
		Manager:          manager,
		ModifyHosts:      true,
		ModifyFirewall:   true,
		WorkerConcurrent: applyWorkerConcurrent,
		UpdateKubeConfig: true,
		LabelNodes:       reachesClusterAPI(manager.Config.Spec.Config.LoadBalancer),
	})
	s.Require().NoError(err)
	return apply.Run(s.ctx)
}

// requireRemainingNodes asserts the cluster holds one node per kept host, each Ready.
func (s *RemovalSuite) requireRemainingNodes() {
	s.T().Helper()

	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	s.Require().Len(nodes, clusterNodeCount)
	s.Require().NotContains(nodes, clusterConfig().joinHostname())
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

func isRemoved(host *apicluster.Host) bool {
	return host.Hostname == clusterConfig().joinHostname()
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
	leader := manager.Config.Spec.Hosts.Controllers().First()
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
