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
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// ErrUnmanagedNodes is returned when the cluster holds a node no host in the config accounts for.
// Apply removes nothing, so continuing would report success over a machine that is still running
// the engine and still joined.
var ErrUnmanagedNodes = errors.New("the cluster holds nodes the config does not: add the host back to the config, run `cargoship reset` against it, or pass --allow-unmanaged-nodes to apply anyway")

// listNodes asks for every node as JSON, so the result unmarshals straight into the typed list the
// comparison below works on. It runs through the leader over SSH, like every other cluster command
// in the phases, rather than through a Kubernetes client dialled at the load balancer: a cluster
// whose firewall admits only SSH from outside is an ordinary deployment, and the check has to work
// there.
const listNodes = `get nodes -o json`

// controlPlaneLabels are the labels a distro puts on a node that runs the control plane. Which
// one is present varies by distro and by version, so any of them counts.
var controlPlaneLabels = []string{
	"node-role.kubernetes.io/control-plane",
	"node-role.kubernetes.io/master",
	"node-role.kubernetes.io/etcd",
}

// DetectRemovedHosts state.
//
// Apply drives the cluster towards the config, but only ever forwards: every phase after this one
// reads Spec.Hosts and acts on what it finds there. A host deleted from the config is therefore
// invisible to all of them, and the machine keeps running the engine and stays joined to the
// cluster while apply reports success. This phase is what stops that from being silent.
//
// It detects and refuses. It does not reconcile, and the reason is not effort: apply cannot reach
// the machine it would have to clean up. Draining a node and deleting its Node object needs only
// the name, which the API gives us. Uninstalling the engine needs an SSH connection, and the
// address, user and key for that lived in the host block that was just deleted. Deleting the Node
// object without the uninstall is worse than doing nothing, because it looks like the removal
// worked while the machine keeps its certificates and tries to rejoin -- and for a controller it
// stays an etcd member, so the quorum arithmetic silently moves against a member nobody can reach.
//
// The layer that does hold the connection details for a removed host is the OpenTofu provider,
// which still has the old host block in its state file when it plans the destroy. That is where a
// real removal path belongs, and it can call reset against exactly that host. Until then this
// phase makes the gap loud instead of invisible.
type DetectRemovedHosts struct {
	GenericPhase
	Distro distrocfg.Distro
	// AllowUnmanaged downgrades the refusal to a warning. A cluster can hold nodes cargoship
	// never joined, and refusing on those would block every apply on a working setup, so the
	// operator needs a way to say the extra nodes are deliberate.
	AllowUnmanaged bool
	leader         *cluster.Host
	// down holds the controllers with an engine installed when none of them is running it.
	down cluster.Hosts
}

// controllerDown is what the operator is told about each controller in down.
const controllerDown = "engine installed but not running, so nodes missing from the config were not checked for: investigate this controller"

// Warnings repeats the skipped check in the recap and the receipt. See warningReporter in 05_manager.go.
func (p *DetectRemovedHosts) Warnings() []Warning {
	var out []Warning
	for _, h := range p.down {
		out = append(out, Warning{Host: h.ConfiguredAddress(), Reason: controllerDown})
	}
	return out
}

// Title for the phase
func (p *DetectRemovedHosts) Title() string {
	return "Checking for nodes no longer in the config"
}

// Explanation about the current phase, used for documentation generation
func (p *DetectRemovedHosts) Explanation() string {
	return "Compares the nodes joined to the cluster against the hosts in the config and stops the apply when the cluster holds a node the config does not, since nothing later in an apply removes a node"
}

// ReadOnly marks this phase safe under a dry run, and returns the reason for the phase docs.
func (p *DetectRemovedHosts) ReadOnly() string {
	return "Checking for removed nodes lists the nodes joined to the cluster and compares them to the config. It writes nothing, and a dry run is exactly when an operator wants to be told that a host they deleted from the config is still running."
}

// Prepare the phase.
//
// The leader is any host in the config already running the controller service, which is the same
// way the label and delete phases find one. On a first install there is no leader and no engine, and
// ShouldRun turns the phase off: a cluster that does not exist yet cannot have had a host removed
// from it. An engine with no leader is a cluster that is stopped or still starting, and Run warns.
func (p *DetectRemovedHosts) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	control := p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return h.IsController() && h.ServiceIsRunning(ctx, p.Distro.GetControllerService())
	})
	if len(control) > 0 {
		p.leader = control[0]
		return nil
	}
	p.down = p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return h.IsController() && h.Metadata.DistroVersion != UnknownVersion
	})
	return nil
}

// ShouldRun is true once there is a running controller to ask, or an installed one to warn about
func (p *DetectRemovedHosts) ShouldRun() bool {
	return p.leader != nil || len(p.down) > 0
}

// Run the phase.
//
// Only positive evidence stops the apply. Failing to reach the cluster says nothing about whether
// a host was removed, and this phase runs before every phase that does the real work, so treating
// an unreachable cluster as a refusal would turn a transient failure into a failed apply that had
// nothing to do with removals. Those cases warn and continue.
func (p *DetectRemovedHosts) Run(ctx context.Context) error {
	if p.leader == nil {
		for _, h := range p.down {
			logger.From(ctx).Warn(controllerDown, "host", h, "service", p.Distro.GetControllerService())
		}
		return nil
	}

	nodes, err := listClusterNodes(p.leader, p.Distro)
	if err != nil {
		logger.From(ctx).Warn("cannot check for removed hosts, skipping the check", "error", err)
		return nil
	}

	unmanaged := unmanagedNodes(p.manager.Config.Spec.Hosts, nodes)
	if len(unmanaged) == 0 {
		return nil
	}

	if p.AllowUnmanaged {
		logger.From(ctx).Warn(
			"the cluster holds nodes the config does not, and this apply will leave them alone",
			"nodes", strings.Join(unmanaged, ", "),
		)
		return nil
	}

	return fmt.Errorf("%w: %s", ErrUnmanagedNodes, strings.Join(unmanaged, ", "))
}

// kubectlNodeList is the subset of `kubectl get nodes -o json` this phase reads.
//
// The node list arrives as JSON from kubectl on the leader rather than from an API
// client, so decoding it needs a shape, not the Kubernetes API types. Five fields are
// read; depending on k8s.io/api for them linked the whole core/v1 group into the
// binary for a struct this file can spell in twelve lines.
type kubectlNodeList struct {
	Items []kubectlNode `json:"items"`
}

// kubectlNode is one node in that list.
type kubectlNode struct {
	Metadata struct {
		Name        string            `json:"name"`
		Labels      map[string]string `json:"labels"`
		Annotations map[string]string `json:"annotations"`
	} `json:"metadata"`
	Status struct {
		Addresses []kubectlNodeAddress `json:"addresses"`
	} `json:"status"`
}

// kubectlNodeAddress is one entry in a node's status.addresses. Only the address is
// read: the comparison matches any address a node reports against any identifier a
// host carries, so the type discriminator never enters into it.
type kubectlNodeAddress struct {
	Address string `json:"address"`
}

// listClusterNodes returns every node joined to the cluster, read with kubectl on the leader.
func listClusterNodes(leader *cluster.Host, d distrocfg.Distro) ([]kubectlNode, error) {
	if leader == nil {
		return nil, ErrNoControllers
	}

	out, err := leader.SudoExecOutput(d.KubectlCmdf(leader, d.DataDirPath(), listNodes))
	if err != nil {
		return nil, fmt.Errorf("failed to list nodes: %w", err)
	}

	var list kubectlNodeList
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return nil, fmt.Errorf("failed to parse the node list: %w", err)
	}
	return list.Items, nil
}

// unmanagedNodes returns the names of the nodes joined to the cluster that no host in the config
// accounts for, sorted, each tagged with its role so the message says how dangerous it is to leave
// one behind.
//
// Matching is deliberately generous, because a false positive here stops an apply on a working
// cluster. A host contributes every identifier cargoship knows for it: the hostname the facts
// phase read off the machine, the hostname in the config for a host not yet visited, the private
// address, and the connection address. A node contributes its name and every address it reports.
// Any overlap means the node is managed.
//
// The name alone is not enough. A node's name is usually its hostname, but an operator can set
// `node-name` in the engine config and break that, and matching on names alone would then report
// every node in the cluster as removed. The addresses are what survive that.
//
// The comparison is case-insensitive: a node name is always lowercase, while a config hostname
// need not be.
func unmanagedNodes(hosts cluster.Hosts, nodes []kubectlNode) []string {
	known := make(map[string]struct{}, len(hosts)*4)
	for _, h := range hosts {
		for _, id := range []string{h.Metadata.Hostname, h.Hostname, h.PrivateAddress, h.Address()} {
			if id != "" {
				known[strings.ToLower(id)] = struct{}{}
			}
		}
	}

	var unmanaged []string
	for i := range nodes {
		if isKnownNode(&nodes[i], known) {
			continue
		}
		unmanaged = append(unmanaged, fmt.Sprintf("%s (%s)", nodes[i].Metadata.Name, nodeRole(&nodes[i])))
	}
	sort.Strings(unmanaged)
	return unmanaged
}

// isKnownNode reports whether any identifier the node carries names a host in the config.
func isKnownNode(node *kubectlNode, known map[string]struct{}) bool {
	if _, ok := known[strings.ToLower(node.Metadata.Name)]; ok {
		return true
	}
	for _, addr := range node.Status.Addresses {
		if addr.Address == "" {
			continue
		}
		if _, ok := known[strings.ToLower(addr.Address)]; ok {
			return true
		}
	}
	return false
}

// nodeRole is "controller" for a node carrying any of the control plane labels, "worker"
// otherwise. Removing a controller is the dangerous case: its etcd membership outlives the Node
// object, so a cluster that looks smaller is still counting it towards quorum.
func nodeRole(node *kubectlNode) string {
	for _, label := range controlPlaneLabels {
		if _, ok := node.Metadata.Labels[label]; ok {
			return "controller"
		}
	}
	return "worker"
}
