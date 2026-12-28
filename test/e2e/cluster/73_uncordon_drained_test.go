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
	"errors"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/phase"
)

// errInterrupted is what the interrupted install fails with.
var errInterrupted = errors.New("interrupted by the test")

// Test_73_ResumesAnInterruptedUpgrade covers phase/60_start_stopped_engines.go and
// phase/73_uncordon_drained.go. It breaks off the real upgrade phases on a worker and a controller
// between stopping the engine and starting it, then runs the two phases a later apply recovers with.
//
// Another node is cordoned by hand, the way an operator would, and has to stay cordoned.
func (s *UpgradePhaseSuite) Test_73_ResumesAnInterruptedUpgrade() {
	dis := s.harness.distro
	controllers, workers := s.harness.controllers(), s.harness.engineWorkers()
	s.runPhase(&phase.GatherFactsDistro{Distro: dis})

	// Every fleet the walk runs on has either two workers or three controllers.
	cordoned := controllers.First()
	if len(workers) > 1 {
		cordoned = workers.Last()
	}
	s.Require().NotSame(cordoned, controllers.Last(), "the fleet is too small to keep a node out of this")
	leader := controllers.First()
	kubectl := func(command string, h *apicluster.Host) {
		s.Require().NoError(leader.SudoExec(dis.KubectlCmdf(leader, dis.DataDirPath(), command, h.Hostname)))
	}
	kubectl("cordon %s", cordoned)

	interrupt := func(victim *apicluster.Host, p phase.Phase) {
		// The host runs the package's version by now, so it is made to look older to be claimed.
		victim.Metadata.DistroVersion = installedVersion()
		victim.Metadata.Install = func(context.Context, *apicluster.Host) error { return errInterrupted }
		s.Require().ErrorIs(s.harness.run(s.ctx, p), errInterrupted)
	}
	// The worker first, since a fleet with one controller has no API server once that one is down.
	victims := apicluster.Hosts{controllers.Last()}
	if len(workers) > 0 {
		victims = append(victims, workers.First())
		interrupt(workers.First(), &phase.UpgradeWorkers{
			UpgradeHosts:     phase.UpgradeHosts{Distro: dis},
			WorkerConcurrent: s.harness.opts.WorkerConcurrent,
		})
	}
	interrupt(controllers.Last(), &phase.UpgradeController{UpgradeHosts: phase.UpgradeHosts{Distro: dis}})

	service := func(h *apicluster.Host) string {
		if h.IsController() {
			return dis.GetControllerService()
		}
		return dis.GetWorkerService()
	}
	for _, host := range victims {
		s.Require().Falsef(host.ServiceIsRunning(s.ctx, service(host)), "%s: the upgrade was not interrupted", host)
	}

	s.runPhase(&phase.GatherFactsDistro{Distro: dis})
	start := &phase.StartStoppedEngines{Distro: dis}
	s.runPhase(start)
	s.Require().True(ran(start), "the stopped engines were not found")
	s.runPhase(&phase.UncordonDrained{Distro: dis})

	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	for _, host := range victims {
		s.Require().Truef(host.ServiceIsRunning(s.ctx, service(host)), "%s: the engine was left stopped", host)
		s.Require().Equalf("Ready", nodes[host.Hostname], "%s was left cordoned: %v", host, nodes)
	}
	s.Require().Equalf("Ready,SchedulingDisabled", nodes[cordoned.Hostname], "the operator's cordon on %s was undone: %v", cordoned, nodes)
	kubectl("uncordon %s", cordoned)
	s.requireSchedulable(s.harness.engineHosts())
}
