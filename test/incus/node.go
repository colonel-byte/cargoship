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

// Package incus brings a fleet of mixed-family virtual machines up and down on an Incus
// daemon, local or remote, and renders a Cluster inventory pointing at them. It is the one
// backend that is both real VMs (SELinux enforcing, fapolicyd, firewalld -- the branches
// containers cannot reach) and mixed OS families (the dnf/apt and firewalld/ufw splits the
// single-distribution microvm fleet collapses), and the only one that can put the fleet on
// another machine's capacity.
//
// Everything goes through the incus CLI rather than the incus Go client: the client's
// dependency tree is not worth linking into a module with a binary size budget for a test
// harness that shells out to qemu and ssh everywhere else.
package incus

import (
	"errors"
	"fmt"
	"path/filepath"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

const (
	// defaultFleet names the fleet when no name is given, and prefixes every instance name on
	// the Incus host.
	defaultFleet = "cargoship-e2e"

	// Node name prefixes match the suite's and microvm's, so the same prefix-to-role mapping
	// reads every fleet: kc for Rocky controllers, kw for Rocky workers, uw for the Ubuntu
	// workers (a prefix of its own so the groups partition the names).
	controllerPrefix   = "kc"
	workerPrefix       = "kw"
	ubuntuWorkerPrefix = "uw"

	// Image aliases on the community remote. These are floating tags rather than digests:
	// Incus's image store has no digest pinning to offer on launch, so the bump procedure is
	// documentation -- see docs/dev/e2e-incus.md.
	rockyImage  = "images:rockylinux/10/cloud"
	ubuntuImage = "images:ubuntu/26.04/cloud"

	// rootDiskSize fits an upgrade, which holds the images of both versions. Incus defaults to 10GiB.
	rootDiskSize = "20GiB"

	// maxNodes caps a fleet, for the same reason microvm's cap exists: a typo should be an
	// error, not a fleet that exhausts somebody's Incus host.
	maxNodes = 32
)

// Spec describes a fleet to bring up. The zero value is not usable; Normalize fills in the
// defaults and rejects what cannot be defaulted.
type Spec struct {
	// Fleet names the fleet. It prefixes every instance on the Incus host, so two fleets with
	// different names coexist and two checkouts using the same name deliberately collide.
	Fleet string
	// Remote is the Incus remote to create the fleet on. Empty means the CLI's current remote.
	Remote string
	// Controllers and Workers are how many Rocky nodes of each role to create.
	Controllers int
	Workers     int
	// UbuntuWorkers is how many workers run Ubuntu instead of Rocky, which is what reaches
	// the APT upload phase, the ufw backend and the Debian Configurer on a real kernel.
	UbuntuWorkers int
	// CPUs and Memory are per node. Memory is in Incus syntax, e.g. "4GiB".
	CPUs   int
	Memory string
	// StateDir is where the fleet's key and inventory are written. Empty means build/incus/<fleet>,
	// the repository's scratch directory, for the same reasons microvm uses build/microvm.
	StateDir string
	// PrivateNetwork, when set, is the Incus network the nodes go on in place of the default
	// profile's, with a bastion on both as the way in. Nothing else about the fleet changes.
	PrivateNetwork string
	// StoragePool, when set, is the Incus storage pool the root disks go on, the bastion's included,
	// in place of the default profile's.
	StoragePool string
	// Containers makes the nodes privileged system containers instead of VMs. They start in seconds
	// and have no SELinux, fapolicyd or firewall, so only a package built for them installs there.
	Containers bool
}

// Node is one virtual machine in a fleet.
type Node struct {
	// Name is the node's name in the inventory and the suite: kc0, kw1, uw0. The instance on
	// the Incus host is this prefixed with the fleet name -- see Fleet.instanceName.
	Name string
	// OSID is the os-release ID the guest reports, which phase 09 asserts against.
	OSID string
	// Role is apicluster.RoleController or apicluster.RoleWorker.
	Role string
	// Profile matches Role; see the microvm inventory for what the field exercises.
	Profile string
	// Address is the instance's IPv4 address, filled in by Up once the guest has one. It is
	// both how SSH reaches the node and the node's address toward its peers: an Incus network
	// gives one real routable address per node, so there is no management/private split.
	Address string
	// Interface is the guest interface Address is on, filled in with it.
	Interface string
}

// storageArgs are the create arguments that put an instance's root disk on the spec's pool.
func (s Spec) storageArgs() []string {
	if s.StoragePool == "" {
		return nil
	}
	return []string{"-d", "root,pool=" + s.StoragePool}
}

// Normalize fills in the defaults a Spec leaves empty and reports what it cannot default.
func (s Spec) Normalize() (Spec, error) {
	if s.Fleet == "" {
		s.Fleet = defaultFleet
	}
	if s.CPUs == 0 {
		s.CPUs = 2
	}
	if s.Memory == "" {
		s.Memory = "4GiB"
	}
	if s.StateDir == "" {
		s.StateDir = filepath.Join("build", "incus", s.Fleet)
	}
	if s.Controllers < 1 {
		return Spec{}, errors.New("a fleet needs at least one controller")
	}
	if s.Workers < 0 || s.UbuntuWorkers < 0 {
		return Spec{}, fmt.Errorf("a fleet cannot have %d Rocky and %d Ubuntu workers", s.Workers, s.UbuntuWorkers)
	}
	if total := s.Controllers + s.Workers + s.UbuntuWorkers; total > maxNodes {
		return Spec{}, fmt.Errorf("a fleet of %d nodes exceeds the %d node limit", total, maxNodes)
	}
	return s, nil
}

// group is one set of like nodes.
type group struct {
	prefix string
	role   string
	osID   string
	count  int
}

// groups is the fleet's node sets, in the order they are created. Controllers first so the
// leader is always kc0; the Ubuntu workers before the Rocky ones so that the group a join
// machine extends -- the suite extends the last worker group -- is Rocky, and the node that
// joins late comes through the SELinux, fapolicyd and dnf branches on its own.
func (s Spec) groups() []group {
	return []group{
		{
			prefix: controllerPrefix,
			role:   apicluster.RoleController,
			osID:   "rocky",
			count:  s.Controllers,
		},
		{
			prefix: ubuntuWorkerPrefix,
			role:   apicluster.RoleWorker,
			osID:   "ubuntu",
			count:  s.UbuntuWorkers,
		},
		{
			prefix: workerPrefix,
			role:   apicluster.RoleWorker,
			osID:   "rocky",
			count:  s.Workers,
		},
	}
}

// Nodes derives the fleet's nodes from the spec. Addresses are empty until Up fills them in.
func (s Spec) Nodes() ([]Node, error) {
	spec, err := s.Normalize()
	if err != nil {
		return nil, err
	}
	var nodes []Node
	for _, g := range spec.groups() {
		for i := 0; i < g.count; i++ {
			nodes = append(nodes, Node{
				Name:    fmt.Sprintf("%s%d", g.prefix, i),
				OSID:    g.osID,
				Role:    g.role,
				Profile: g.role,
			})
		}
	}
	return nodes, nil
}

// imageFor is the image a node runs, read off its os-release ID.
func imageFor(n Node) string {
	if n.OSID == "ubuntu" {
		return ubuntuImage
	}
	return rockyImage
}
