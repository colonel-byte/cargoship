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

package incus

import (
	"fmt"
	"os"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	goyaml "github.com/goccy/go-yaml"
	rig "github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/protocol/ssh"
)

// sshUser is the account every node trusts the fleet key for. Root, for the same reason the
// microvm fleet uses it: the phases are privileged either way, and a wrapper account would
// add a layer that is not under test.
const sshUser = "root"

// Inventory renders a Cluster inventory for a fleet.
//
// PrivateAddress and PrivateInterface are both set. Discovery passes over the address SSH uses,
// which is the only one these nodes have, and does not look for an interface once an address is
// given.
func Inventory(f Fleet) apicluster.Cluster {
	hosts := make(apicluster.Hosts, 0, len(f.Nodes))
	for _, n := range f.Nodes {
		hosts = append(hosts, hostFromNode(n, f))
	}

	return apicluster.Cluster{
		Kind: "Cluster",
		Metadata: apicluster.Metadata{
			Name: "incus-" + f.Name,
		},
		Spec: apicluster.Spec{
			Config: apicluster.Config{
				// The leader's address: this is the address the other nodes join through.
				LoadBalancer: f.Nodes[0].Address,
				// Both accepted forms, so the firewall phase's expansion is exercised rather
				// than only its plumbing -- the same RFC 5737 documentation ranges, and the
				// same reasoning, as the microvm inventory.
				Trust: apicluster.Trust{
					Sources: []string{
						"192.0.2.0/24",
						"198.51.100.10-198.51.100.12",
					},
				},
			},
			Hosts: hosts,
		},
	}
}

// hostFromNode maps one node onto an inventory host.
func hostFromNode(n Node, f Fleet) *apicluster.Host {
	return &apicluster.Host{
		Hostname:         n.Name,
		PrivateAddress:   n.Address,
		PrivateInterface: n.Interface,
		Role:             n.Role,
		Profile:          n.Profile,
		// The suite's machine reaches the API server from outside the fleet the firewall phase trusts.
		Host: apicluster.HostConfig{
			Ports: []apicluster.HostPort{
				{
					Port:     "6443",
					Protocol: "tcp",
				},
			},
		},
		ClientWithConfig: rig.ClientWithConfig{
			ConnectionConfig: rig.CompositeConfig{
				SSH: &ssh.Config{
					Address: n.Address,
					User:    sshUser,
					Port:    22,
					KeyPath: &f.KeyPath,
					Bastion: f.sshConfig(),
				},
			},
		},
	}
}

// writeInventory marshals the fleet's inventory to its directory, with the same library
// cargoship parses a Cluster with.
func writeInventory(f Fleet) error {
	b, err := goyaml.Marshal(Inventory(f))
	if err != nil {
		return fmt.Errorf("marshalling the inventory for fleet %s: %w", f.Name, err)
	}
	if err := os.WriteFile(f.InventoryPath(), b, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", f.InventoryPath(), err)
	}
	return nil
}
