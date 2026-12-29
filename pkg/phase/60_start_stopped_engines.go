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

package phase

import (
	"context"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// stoppedEngineTimeout is how long an engine gets to come up here. The manager's timeout can be an hour,
// and holding the run that long for an engine with a broken config keeps back the phases that repair it.
const stoppedEngineTimeout = 10 * time.Minute

// StartStoppedEngines starts the engine on every host that has one and is not running it, which is
// how a run that failed between stopping a node and starting it again leaves the host.
type StartStoppedEngines struct {
	GenericPhase
	Distro distrocfg.Distro
	hosts  cluster.Hosts
}

// Title for the phase
func (p *StartStoppedEngines) Title() string {
	return "Start stopped engines"
}

// Explanation about the current phase, used for documentation generation
func (p *StartStoppedEngines) Explanation() string {
	return "Starts the engine on any host that has it installed and is not running it, such as one an interrupted upgrade stopped. One that does not start is only warned about here, since a later phase may replace what is wrong with it"
}

// Prepare the phase
func (p *StartStoppedEngines) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	p.hosts = stoppedEngines(ctx, p.manager.Config.Spec.Hosts, p.Distro)
	return nil
}

// ShouldRun is true when a host has a stopped engine
func (p *StartStoppedEngines) ShouldRun() bool {
	return len(p.hosts) > 0
}

// Run the phase
func (p *StartStoppedEngines) Run(ctx context.Context) error {
	// All together, because a controller waits for its etcd peers.
	return p.parallelDo(ctx, p.hosts, func(ctx context.Context, h *cluster.Host) error {
		ctx, cancel := context.WithTimeout(ctx, stoppedEngineTimeout)
		defer cancel()
		service := engineService(h, p.Distro)
		logger.From(ctx).Info("starting the stopped engine", "host", h, "service", service)
		if err := p.startAndEnableService(ctx, h, service); err != nil {
			logger.From(ctx).Warn("the engine did not start", "host", h, "service", service, "error", err)
		}
		return nil
	})
}

// stoppedEngines are the hosts with an engine installed that is not running.
func stoppedEngines(ctx context.Context, hosts cluster.Hosts, d distrocfg.Distro) cluster.Hosts {
	return hosts.Filter(func(h *cluster.Host) bool {
		return engineInstalled(h, d) && !h.ServiceIsRunning(ctx, engineService(h, d))
	})
}

// engineService is the service that runs the engine on h.
func engineService(h *cluster.Host, d distrocfg.Distro) string {
	if h.IsController() {
		return d.GetControllerService()
	}
	return d.GetWorkerService()
}
