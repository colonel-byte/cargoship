// Copyright 2023 k0sctl authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from k0sctl:
// https://github.com/k0sproject/k0sctl
//
// Modifications Copyright 2026 colonel-byte.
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

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// UpgradeWorkers phase state
type UpgradeWorkers struct {
	UpgradeHosts
	WorkerConcurrent string
}

// Title for the phase
func (p *UpgradeWorkers) Title() string {
	return "Upgrade Worker"
}

// Explanation about the current phase, used for documentation generation
func (p *UpgradeWorkers) Explanation() string {
	return "If the remote node is a worker and is running an older version of the engine, wait for any other package manager on the host, run the distro's own upgrade step if it has one, drain the node, stop the service, upgrade the engine, write any file its config names that is not there yet, start the service, and uncordon the node by the set concurrency limit"
}

// Prepare the phase
func (p *UpgradeWorkers) Prepare(ctx context.Context, _ *cluster.Cluster, d *distro.Distro) error {
	control := p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, p.Distro.GetControllerService()) && h.IsController()
	})
	if len(control) > 0 {
		p.leader = control[0]
	} else {
		return ErrNoControllers
	}
	p.hosts = p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return !h.IsController() &&
			h.Metadata.DistroVersion != UnknownVersion &&
			p.VersionLess(h, d.Spec.Version)
	})
	logger.From(ctx).Debug("number of systems that need to be updated", "hosts", len(p.hosts))
	p.service = p.Distro.GetWorkerService()
	p.dis = d

	return nil
}

// Run the phase
func (p *UpgradeWorkers) Run(ctx context.Context) error {
	return p.batchedParallelPerProfileWithMessage(
		ctx,
		"upgrading worker nodes",
		p.hosts,
		p.WorkerConcurrent,
		p.waitForPackageManager,
		p.checkEngineFiles,
		p.preStartUpgrade,
		p.drainNode,
		p.stopService,
		p.installDistro,
		p.writeMissingFiles,
		p.startService,
		p.waitForNodeReady,
		p.uncordonNode,
	)
}

func (p *UpgradeWorkers) stopService(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("waiting for the service to stop", "service", p.service, "host", h)
	return p.Distro.StopWorkerService(h)
}
