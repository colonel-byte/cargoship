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
	"errors"
	"fmt"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// ErrEngineStopped is returned when a host has the engine installed and nothing in the run got it running.
var ErrEngineStopped = errors.New("the engine is installed but not running")

// UncordonDrained puts back every node an earlier run drained and never uncordoned.
//
// It goes by the annotation drainClusterNode leaves, so a node an operator cordoned stays cordoned.
type UncordonDrained struct {
	GenericPhase
	Distro distrocfg.Distro
	leader *cluster.Host
}

// Title for the phase
func (p *UncordonDrained) Title() string {
	return "Uncordon drained nodes"
}

// Explanation about the current phase, used for documentation generation
func (p *UncordonDrained) Explanation() string {
	return "Waits for each node an interrupted run drained to be ready, then uncordons it. A node cordoned by anything other than Cargoship is left alone. Fails when a host still has an installed engine that is not running"
}

// Prepare the phase
func (p *UncordonDrained) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	p.leader = p.manager.Config.Spec.Hosts.Controllers().Find(func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, p.Distro.GetControllerService())
	})
	if p.leader == nil {
		return ErrNoControllers
	}
	return nil
}

// Run the phase
func (p *UncordonDrained) Run(ctx context.Context) error {
	hosts := p.manager.Config.Spec.Hosts
	if stopped := stoppedEngines(ctx, hosts, p.Distro); len(stopped) > 0 {
		return fmt.Errorf("%w: %s", ErrEngineStopped, stopped)
	}

	var nodes []kubectlNode
	// Retried, because a control plane started moments ago may not answer yet.
	err := p.manager.RetryTimeout(ctx, func(_ context.Context) error {
		var err error
		nodes, err = listClusterNodes(p.leader, p.Distro)
		return err
	})
	if err != nil {
		return err
	}

	return p.parallelDo(ctx, hosts, func(ctx context.Context, h *cluster.Host) error {
		name := drainedNode(h, nodes)
		if name == "" {
			return nil
		}
		logger.From(ctx).Info("uncordoning a node an earlier run left drained", "node", name)
		if err := p.waitNodeReady(ctx, p.leader, p.Distro, name); err != nil {
			return fmt.Errorf("node %s is still cordoned: %w", name, err)
		}
		return uncordonClusterNode(ctx, p.leader, p.Distro, name)
	})
}

// nodeIdentities is the set of names and addresses n is known by, as hostMatchesIdentities wants it.
func nodeIdentities(n kubectlNode) map[string]struct{} {
	identities := map[string]struct{}{strings.ToLower(n.Metadata.Name): {}}
	for _, a := range n.Status.Addresses {
		identities[strings.ToLower(a.Address)] = struct{}{}
	}
	return identities
}

// drainedNode is the name of h's node when Cargoship drained it and has yet to uncordon it.
func drainedNode(h *cluster.Host, nodes []kubectlNode) string {
	for _, n := range nodes {
		if _, drained := n.Metadata.Annotations[drainedAnnotation]; drained && hostMatchesIdentities(h, nodeIdentities(n)) {
			return n.Metadata.Name
		}
	}
	return ""
}
