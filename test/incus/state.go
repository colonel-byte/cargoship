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
	"path/filepath"
	"strings"
)

// Fleet is a brought-up fleet: where its local state lives, how to reach it, and what is in
// it. The instances themselves live on the Incus daemon; only the key and the inventory are
// local.
type Fleet struct {
	// Name is the fleet name, and the prefix of every instance on the Incus host.
	Name string
	// Remote is the Incus remote the instances are on. Empty means the CLI's current remote.
	Remote string
	// Dir is the fleet's local state directory.
	Dir string
	// KeyPath is the private half of the key every node trusts for root.
	KeyPath string
	// Nodes are the fleet's nodes, controllers first, with addresses filled in.
	Nodes []Node
	// Bastion is the jump host in front of the nodes, nil when they are reached directly.
	Bastion *Bastion
}

// InventoryPath is where Up writes the fleet's Cluster inventory.
func (f Fleet) InventoryPath() string {
	return filepath.Join(f.Dir, "inventory.yaml")
}

// instanceName is a node's name on the Incus host, qualified with the remote when one is
// set: what every incus CLI call names the instance by.
func (f Fleet) instanceName(n Node) string {
	name := f.Name + "-" + n.Name
	if f.Remote != "" {
		return f.Remote + ":" + name
	}
	return name
}

// Node returns the named node.
func (f Fleet) Node(name string) (Node, error) {
	for _, n := range f.Nodes {
		if n.Name == name {
			return n, nil
		}
	}
	names := make([]string, 0, len(f.Nodes))
	for _, n := range f.Nodes {
		names = append(names, n.Name)
	}
	return Node{}, fmt.Errorf("no node %q in fleet %s; it has %s", name, f.Name, strings.Join(names, ", "))
}
