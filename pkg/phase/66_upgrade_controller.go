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
	"slices"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// UpgradeController phase state
type UpgradeController struct {
	UpgradeHosts
}

// Title for the phase
func (p *UpgradeController) Title() string {
	return "Upgrade Controller"
}

// Explanation about the current phase, used for documentation generation
func (p *UpgradeController) Explanation() string {
	return "If the remote node is a controller and is running an older version of the engine, run the distro's own upgrade step if it has one, drain the node, stop the service, upgrade the engine, start the service, and uncordon the node sequentially"
}

// Prepare the phase
func (p *UpgradeController) Prepare(ctx context.Context, _ *cluster.Cluster, d *distro.Distro) error {
	control := p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, p.Distro.GetControllerService()) && h.IsController()
	})
	if len(control) > 0 {
		// A controller this run just added is running too, so the one elected before it is kept.
		if p.leader = control.Find(isLeader); p.leader == nil {
			p.leader = control[0]
		}
		markLeader(p.manager.Config.Spec.Hosts.Controllers(), p.leader)
	} else {
		return ErrNoControllers
	}
	p.hosts = p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return h.IsController() &&
			h.Metadata.DistroVersion != UnknownVersion &&
			p.VersionLess(h, d.Spec.Version)
	})
	// The leader goes first: kubeadm upgrades the cluster from it before any other node can follow.
	slices.SortStableFunc(p.hosts, func(a, b *cluster.Host) int {
		switch p.leader {
		case a:
			return -1
		case b:
			return 1
		}
		return 0
	})
	logger.From(ctx).Debug("number of systems that need to be updated", "hosts", len(p.hosts))
	p.service = p.Distro.GetControllerService()
	p.dis = d

	return nil
}

// Run the phase
func (p *UpgradeController) Run(ctx context.Context) error {
	return p.batchedParallelWithMessage(
		ctx,
		"upgrading controller nodes",
		p.hosts,
		1,
		p.preStartUpgrade,
		p.drainNode,
		p.stopService,
		p.installDistro,
		p.startService,
		p.waitForNodeReady,
		p.uncordonNode,
	)
}

func (p *UpgradeController) stopService(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("waiting for the service to stop", "service", p.service, "host", h)
	return p.Distro.StopControllerService(h)
}
