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
	"fmt"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/k0sproject/rig/v2/sh"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// nodeRoleLabelPrefix prefixes the Kubernetes node label cargoship uses to mark which
// profile group a node belongs to.
const nodeRoleLabelPrefix = "node-role.kubernetes.io/"

// labelNode sets one label on a node, replacing any other value it holds.
const labelNode = "label node %s %s --overwrite"

// LabelNodes phase state
type LabelNodes struct {
	GenericPhase
	Distro  distrocfg.Distro
	Enabled bool
	leader  *cluster.Host
}

// Title for the phase
func (p *LabelNodes) Title() string {
	return "Labeling nodes with their profile group"
}

// Explanation about the current phase, used for documentation generation
func (p *LabelNodes) Explanation() string {
	return "If enabled, this checks each node's `node-role.kubernetes.io/<profile>` label and adds it, set to \"true\", when missing or set to anything else"
}

// Prepare the phase
func (p *LabelNodes) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	control := p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, p.Distro.GetControllerService()) && h.IsController()
	})
	if len(control) > 0 {
		p.leader = control[0]
	} else {
		logger.From(ctx).Warn("there is no running controllers")
		return ErrNoControllers
	}
	return nil
}

// ShouldRun is true when enabled by flags
func (p *LabelNodes) ShouldRun() bool {
	return p.Enabled
}

// Run the phase
func (p *LabelNodes) Run(ctx context.Context) error {
	l := logger.From(ctx)

	nodes, err := listClusterNodes(p.leader, p.Distro)
	if err != nil {
		return err
	}

	for _, h := range p.manager.Config.Spec.Hosts {
		if h.Profile == "" {
			continue
		}

		node := nodeOf(h, nodes)
		if node == nil {
			l.Warn("node not found for host, skipping label check", "host", h)
			continue
		}

		labelKey := nodeRoleLabelPrefix + h.Profile
		if node.Metadata.Labels[labelKey] == "true" {
			continue
		}

		name := node.Metadata.Name
		if err := p.leader.SudoExec(p.Distro.KubectlCmdf(p.leader, p.Distro.DataDirPath(), labelNode, name, sh.Quote(labelKey+"=true"))); err != nil {
			return fmt.Errorf("failed to label node %s with %s=true: %w", name, labelKey, err)
		}

		l.Info("labeled node with profile group", "node", name, "label", labelKey)
	}

	return nil
}

// nodeOf is the node a host runs, or nil when it has not joined the cluster.
func nodeOf(h *cluster.Host, nodes []kubectlNode) *kubectlNode {
	for i := range nodes {
		identities := map[string]struct{}{strings.ToLower(nodes[i].Metadata.Name): {}}
		for _, addr := range nodes[i].Status.Addresses {
			identities[strings.ToLower(addr.Address)] = struct{}{}
		}
		if hostMatchesIdentities(h, identities) {
			return &nodes[i]
		}
	}
	return nil
}
