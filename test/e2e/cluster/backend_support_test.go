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
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"sync"
	"testing"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/packager/load"
	"github.com/colonel-byte/cargoship/test/incus"
	"github.com/colonel-byte/cargoship/test/microvm"
	"github.com/stretchr/testify/require"
)

// backendEnvVar selects what provisions the suite's hosts.
//
// Containers by default, because that is what the suite has always used and what CI can run:
// a bootloose cluster asks nothing of the machine beyond Docker. The microvm backend asks for
// KVM, which a hosted runner does not reliably have, and spends a minute or two per bring-up
// where a container spends seconds.
//
// What it buys is the only thing containers cannot give. A container reports no SELinux, runs
// no fapolicyd and has no firewall of its own, so phases 21, 22 and 26 correctly do nothing
// there -- and phase 21 is fatal on failure, which makes the branch able to stop an apply the
// branch never taken. Against VMs those phases run for real, the *-selinux RPM scriptlets
// execute with a policy to load, and an engine configured `selinux: true` has to actually
// start. See docs/dev/microvm.md.
//
// It is not a replacement for the container backend, and choice-microvm-backend records why:
// the VM fleet runs one distribution, and the OS mix is the substantive part of what the
// bootloose cluster covers. Run both.
const backendEnvVar = "CARGOSHIP_E2E_BACKEND"

const (
	// backendBootloose provisions the hosts as privileged containers.
	backendBootloose = "bootloose"
	// backendMicroVM provisions them as local virtual machines.
	backendMicroVM = "microvm"
	// backendInventory provisions nothing and runs against hosts that already exist, named by
	// an inventory the operator supplies. See inventoryEnvVar.
	backendInventory = "inventory"
	// backendIncus provisions them as virtual machines on an Incus daemon, local or remote.
	// It is the one backend that is both real VMs and mixed OS families, so the SELinux,
	// fapolicyd and firewalld paths run for real on hosts that also exercise the dnf/apt and
	// firewalld/ufw splits. See docs/dev/e2e-incus.md.
	backendIncus = "incus"
)

// incusRemoteEnvVar names the Incus remote the incus backend creates its fleet on. Unset
// means the incus CLI's current remote.
const incusRemoteEnvVar = "INCUS_REMOTE"

// inventoryEnvVar names the Cluster document backendInventory runs against.
//
// This is the backend for hosts cargoship does not create: a fleet on AWS, vSphere, Proxmox,
// bare metal, anything already reachable over SSH. The suite provisions nothing, tears nothing
// down, and derives what it asserts from the document rather than from a fleet definition it
// owns -- so it is the only backend whose host count, roles and operating systems are not
// known until the file is read. See docs/dev/e2e-external-inventory.md.
const inventoryEnvVar = "CARGOSHIP_E2E_INVENTORY"

// joinHostEnvVar names the host in that document which the join walk should join.
//
// The join walk needs a host that was not in the cluster when the install ran. The other two
// backends create one on demand; against somebody else's fleet the operator creates it, adds
// it to the document, and names it here. It is then held out of the fleet the apply walk sees
// and put back by withJoinMachine, so every count and assertion downstream reads exactly as it
// does for a fleet this suite provisioned.
//
// Unset means the join walk is skipped, which is the right default: a document naming hosts
// that are all already in the cluster has nothing for it to join.
const joinHostEnvVar = "CARGOSHIP_E2E_JOIN_HOST"

// joinHost is the host the join walk should join, or empty when none was named.
func joinHost() string {
	return os.Getenv(joinHostEnvVar)
}

// backend reports which backend this run was asked for. An unrecognised value is an error
// rather than a silent fall back to the default, because the whole point of setting it is to
// get the other one.
func backend() (string, error) {
	switch v := os.Getenv(backendEnvVar); v {
	case "", backendBootloose:
		return backendBootloose, nil
	case backendMicroVM:
		return backendMicroVM, nil
	case backendInventory:
		return backendInventory, nil
	case backendIncus:
		return backendIncus, nil
	default:
		return "", fmt.Errorf("%s=%q is not a backend; it is %s, %s, %s or %s",
			backendEnvVar, v, backendBootloose, backendMicroVM, backendInventory, backendIncus)
	}
}

// vmOS is the fleet the microvm backend provisions: one controller and two workers, all Rocky.
//
// One worker runs Rocky 9 and the rest Rocky 10, so that what differs between Enterprise Linux
// majors - the base policy a compiled SELinux module links against, the per-release entry a
// module selector picks - is walked on both. The Rocky 9 group comes before the Rocky 10
// workers so that the join walk grows the default guest. Enterprise Linux 8 is not here: it is
// near the end of its life, and what selects an entry for it is unit-tested only.
//
// There is no upload-only node. That machine exists in the container fleets because rke2 links
// against glibc and the Alpine image is musl, which is the only way the BIN upload phase gets
// exercised as the path it is rather than as a fallback -- see uploadOnlyPrefix. Rocky is
// Enterprise Linux, so a fourth node here would be a second host on the RPM path and would
// cover nothing the first does not.
//
// The image field is empty because the backend picks the guest from the group, both pinned in
// test/microvm/image.go; vmRocky9 is the template microvmSpec reads the Rocky 9 count from.
var vmOS = fleetSpec{ //nolint:gochecknoglobals
	name: "cargoship-e2e",
	machines: []machineSpec{
		{nameTemplate: bootKC, osID: "rocky", count: 1},
		{nameTemplate: vmRocky9, role: apicluster.RoleWorker, osID: "rocky", count: 1},
		{nameTemplate: bootKW, osID: "rocky", count: 1},
	},
}

// vmRocky9 names the VM fleet's Rocky 9 workers, matching the prefix test/microvm gives them.
const vmRocky9 = "r9w%d"

// bastionNetworkEnvVar names the Incus network the incus backend puts its nodes on, behind a bastion
// that every connection then goes through. Unset means the nodes are reached directly.
const bastionNetworkEnvVar = "CARGOSHIP_E2E_BASTION_NETWORK"

// storagePoolEnvVar names the Incus storage pool the incus backend puts its root disks on. Unset means
// the default profile's.
const storagePoolEnvVar = "CARGOSHIP_E2E_STORAGE_POOL"

// vmMemoryEnvVar overrides the per-node memory the microvm and incus backends ask for, in MiB.
//
// The fleet is brought up at the size the join walk needs, so the default of 4096 asks for 16GiB
// at once and the bring-up refuses rather than letting the OOM killer choose. That makes the
// suite unrunnable on a smaller machine, and the refusal advises lowering the per-node memory --
// advice the suite had no way to take, since every other knob it has is an environment variable
// and this one was not. Unset leaves the package default.
const vmMemoryEnvVar = "CARGOSHIP_E2E_VM_MEMORY"

// vmMemoryMiB is the per-node memory this run asked for, or zero for the package default. An
// unparseable or non-positive value is ignored rather than failing the run: the consequence of
// getting it wrong is a fleet that does not fit, which the bring-up already reports clearly.
func vmMemoryMiB() int {
	mib, err := strconv.Atoi(os.Getenv(vmMemoryEnvVar))
	if err != nil || mib <= 0 {
		return 0
	}
	return mib
}

// microvmSpec is the fleet spec as the microvm backend wants it. The suite's spec is the
// authority on how many of each role there are; everything else is the backend's default.
func microvmSpec(f fleetSpec) microvm.Spec {
	counts := countsFor(f)
	rocky9 := 0
	for _, m := range f.machines {
		if m.nameTemplate == vmRocky9 {
			rocky9 += len(m.names())
		}
	}
	return microvm.Spec{
		Fleet:         "e2e",
		Controllers:   counts.controllers,
		Workers:       counts.workers - rocky9,
		Rocky9Workers: rocky9,
		Distro:        distroID(),
		MemoryMiB:     vmMemoryMiB(),
	}
}

// incusOS is the fleet the incus backend provisions: a Rocky controller, an Ubuntu worker,
// and a Rocky worker -- last, so the join machine withJoinMachine adds extends that group
// and the node joining late comes through the SELinux, fapolicyd and dnf branches on its
// own. The Ubuntu group states its role because no suite prefix claims "uw".
//
// There is no upload-only node: like the microvm fleet, both families here are engine
// hosts, and the BIN upload path keeps its coverage from the container fleets.
var incusOS = fleetSpec{ //nolint:gochecknoglobals
	name: "cargoship-e2e",
	machines: []machineSpec{
		{nameTemplate: bootKC, osID: "rocky", count: 1},
		{nameTemplate: "uw%d", osID: "ubuntu", role: apicluster.RoleWorker, count: 1},
		{nameTemplate: bootKW, osID: "rocky", count: 1},
	},
}

// controllersOnlyEnvVar gives the incus backend three controllers and no worker, which is the
// fleet that has an etcd quorum to keep: the removal walk then takes out a controller. See
// removedHostname for which.
//
// The k3s example does not set cluster-init, so definitionFor adds it.
const controllersOnlyEnvVar = "CARGOSHIP_E2E_CONTROLLERS_ONLY"

// controllersOnly reports whether the run was asked for that fleet.
func controllersOnly() bool {
	on, err := strconv.ParseBool(os.Getenv(controllersOnlyEnvVar))
	return err == nil && on
}

// incusControllers is the fleet controllersOnlyEnvVar asks for.
var incusControllers = fleetSpec{ //nolint:gochecknoglobals
	name: "cargoship-e2e",
	machines: []machineSpec{
		{nameTemplate: bootKC, osID: "rocky", count: 3},
	},
}

// runIDEnvVar names a run, so that several can go at once from one checkout: it is added to the
// fleet's name, the generated inventories and the log directory. Unset leaves all three as they are.
const runIDEnvVar = "CARGOSHIP_E2E_ID"

// runIDPattern is what fits in an instance name, which is a DNS label of at most 63 characters.
var runIDPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?$`) //nolint:gochecknoglobals

// withRunID adds the run's ID to name, when it has one.
func withRunID(name string) string {
	if id := os.Getenv(runIDEnvVar); id != "" {
		return name + "-" + id
	}
	return name
}

// checkRunID refuses an ID that cannot be a name, or a backend whose fleet it does not rename.
func checkRunID(backend string) error {
	id := os.Getenv(runIDEnvVar)
	switch {
	case id == "":
		return nil
	case backend != backendIncus:
		return fmt.Errorf("%s only works with %s=%s, not %q", runIDEnvVar, backendEnvVar, backendIncus, backend)
	case !runIDPattern.MatchString(id):
		return fmt.Errorf("%s=%q has to be at most 32 lowercase letters, digits and hyphens, and start and end with a letter or digit", runIDEnvVar, id)
	}
	return nil
}

// containers reports whether the run was asked for them.
func containers() bool {
	on, err := strconv.ParseBool(os.Getenv(containersEnvVar))
	name, _ := backend() //nolint:errcheck // provision reports a bad backend
	return err == nil && on && name == backendIncus
}

// checkContainers refuses what the container package cannot do, before anything is created.
func checkContainers() error {
	switch {
	case !containers():
		return nil
	case distroID() != "rke2":
		return fmt.Errorf("%s=1 installs %s, so it needs %s=rke2, not %q",
			containersEnvVar, exampleDefinitions[lxcDefinition].path, distroEnvVar, distroID())
	case upgradeEnabled():
		return fmt.Errorf("%s=1 has no newer package to upgrade to, so it cannot run with %s=1", containersEnvVar, upgradeEnvVar)
	}
	return nil
}

// incusSpec is the fleet spec as the incus backend wants it: the suite's spec is the
// authority on the role and family counts, the rest is the backend's default.
func incusSpec(f fleetSpec) incus.Spec {
	s := incus.Spec{
		Fleet:          withRunID(f.name),
		Remote:         os.Getenv(incusRemoteEnvVar),
		PrivateNetwork: os.Getenv(bastionNetworkEnvVar),
		StoragePool:    os.Getenv(storagePoolEnvVar),
		Containers:     containers(),
	}
	if mib := vmMemoryMiB(); mib > 0 {
		s.Memory = fmt.Sprintf("%dMiB", mib)
	}
	for _, m := range f.machines {
		switch {
		case m.roleOf() == apicluster.RoleController:
			s.Controllers += m.count
		case m.osID == "ubuntu":
			s.UbuntuWorkers += m.count
		default:
			s.Workers += m.count
		}
	}
	return s
}

// vmFleet is the fleet the microvm backend brought up, kept so that teardown can reach it.
var vmFleet *microvm.Fleet //nolint:gochecknoglobals

// incusFleet is the fleet the incus backend brought up, kept so that teardown can reach it.
var incusFleet *incus.Fleet //nolint:gochecknoglobals

// provision brings the run's hosts up and renders them as an inventory. It is the one place
// the two backends differ, and everything downstream of the returned inventory is identical
// for both.
func provision(ctx context.Context, spec fleetSpec) (apicluster.Cluster, error) {
	name, err := backend()
	if err != nil {
		return apicluster.Cluster{}, err
	}
	if err := checkRunID(name); err != nil {
		return apicluster.Cluster{}, err
	}

	switch name {
	case backendInventory:
		inv, err := readInventory()
		if err != nil {
			return apicluster.Cluster{}, err
		}
		return hostsNamedBy(inv, spec), nil

	case backendMicroVM:
		// The fleet is brought up once, at the size the join walk will need, and every
		// later call selects out of it rather than provisioning again.
		//
		// microvm.Up refuses a fleet that is already up rather than adopting one, on
		// purpose: a node carrying the state of a previous run is what makes a phase
		// failure impossible to reason about. bootloose has no such rule -- CreateMachine
		// skips a container that already exists -- so the join walk's second provision
		// is a no-op plus one new container there and a refusal here.
		//
		// Holding a host out of a walk is already how the external-inventory backend
		// works, so this reuses it: provision the superset, then narrow with
		// hostsNamedBy, which is what the apply walk's spec and the join walk's spec
		// differ by. See test/AGENTS.md.
		if vmFleet == nil {
			fleet, err := microvm.Up(ctx, microvmSpec(clusterConfig().withJoinMachine()))
			if err != nil {
				return apicluster.Cluster{}, err
			}
			vmFleet = &fleet
		}
		return hostsNamedBy(microvm.Inventory(*vmFleet), spec), nil

	case backendIncus:
		// Up once at the join walk's size and narrow per walk, exactly as the microvm case
		// above: incus.Up refuses a fleet that is already up for the same reason.
		if incusFleet == nil {
			if err := checkContainers(); err != nil {
				return apicluster.Cluster{}, err
			}
			fleet, err := incus.Up(ctx, incusSpec(clusterConfig().withJoinMachine()))
			if err != nil {
				return apicluster.Cluster{}, err
			}
			incusFleet = &fleet
			watchIncusOOB(ctx, fleet)
		}
		return hostsNamedBy(incus.Inventory(*incusFleet), spec), nil

	default:
		cluster, err := setup(spec)
		if err != nil {
			return apicluster.Cluster{}, err
		}
		testCluster = cluster
		return bootlooseInventory(cluster, spec)
	}
}

// teardown removes whatever provision brought up.
func teardown() error {
	name, err := backend()
	if err != nil {
		return err
	}

	switch name {
	case backendInventory:
		// The hosts were not created here, so they are not destroyed here either. A run
		// against somebody's cluster that deleted it on the way out would be a trap.
		return nil

	case backendMicroVM:
		if vmFleet == nil {
			return nil
		}
		return microvm.Down(vmFleet.Name, "")
	case backendIncus:
		if incusFleet == nil {
			return nil
		}
		saveIncusConsoles(*incusFleet)
		return incus.Down(incusFleet.Name, incusFleet.Remote, incusFleet.Dir)
	default:
		if testCluster == nil {
			return nil
		}
		return shutdown(testCluster)
	}
}

// OS families a fleet can carry, as the upload phases divide them. These are the families
// pkg/utils/os.go routes on.
const (
	familyEnterpriseLinux = "el"
	familyDebian          = "debian"
	familyOther           = "other"
)

// familyByOSID maps an os-release ID a replica group declares to the family the upload phases
// route it into. Anything absent is familyOther, which is the BIN upload path.
var familyByOSID = map[string]string{ //nolint:gochecknoglobals
	"ubuntu": familyDebian,
	"debian": familyDebian,
	"fedora": familyEnterpriseLinux,
	"rocky":  familyEnterpriseLinux,
}

// carriesFamily reports whether the fleet declares a host of the given family.
//
// The family-specific upload tests guard against a cluster that was meant to cover a branch
// and quietly stopped: without a Debian host, the APT phase is exercised only as a phase that
// declines every host. That guard is right for the container fleets and wrong for a fleet that
// never claimed the family -- a single-distribution fleet has nothing for the other branch to
// claim, and failing it would report a gap its own definition already states. This is the same
// shape binUploadFiles already uses for uploadOnlyCount.
func carriesFamily(f fleetSpec, family string) bool {
	for id := range f.osIDs() {
		got, ok := familyByOSID[id]
		if !ok {
			got = familyOther
		}
		if got == family {
			return true
		}
	}
	return false
}

// readInventory loads the operator's Cluster document.
//
// It goes through the same loader the CLI uses rather than a plain unmarshal, so that a
// document this backend accepts is one cargoship accepts: the inventory the suite is handed
// and the inventory a real run would be handed are parsed by the same code.
func readInventory() (apicluster.Cluster, error) {
	path := os.Getenv(inventoryEnvVar)
	if path == "" {
		return apicluster.Cluster{}, fmt.Errorf("%s=%s needs %s set to a Cluster document",
			backendEnvVar, backendInventory, inventoryEnvVar)
	}

	inv, err := load.ClusterDefinition(context.Background(), path, load.ClusterOptions{})
	if err != nil {
		return apicluster.Cluster{}, fmt.Errorf("reading %s: %w", path, err)
	}
	if len(inv.Spec.Hosts) == 0 {
		return apicluster.Cluster{}, fmt.Errorf("%s names no hosts", path)
	}
	if len(inv.Spec.Hosts.WithRole(apicluster.RoleController)) == 0 {
		return apicluster.Cluster{}, fmt.Errorf("%s names no controller, so there is nothing to install a control plane on", path)
	}
	return inv, nil
}

// inventoryFleet is the fleet spec for an externally supplied inventory, read once.
var inventoryFleet struct { //nolint:gochecknoglobals
	once sync.Once
	spec fleetSpec
	err  error
}

// externalFleet derives a fleet spec from the operator's inventory.
//
// Every group holds exactly one host, named literally rather than by a template, because an
// external inventory's hostnames are whatever the operator's fleet calls them -- `ip-10-0-1-5`,
// a vSphere VM name -- and nothing about them is a pattern this suite gets to choose.
//
// No group declares an osID. The operating systems are not knowable until phase 09 has asked
// the hosts, so the assertions that compare against a declared OS, and the family guards on the
// upload phases, all stand down for this backend rather than asserting against a guess.
func externalFleet() (fleetSpec, error) {
	inventoryFleet.once.Do(func() {
		inv, err := readInventory()
		if err != nil {
			inventoryFleet.err = err
			return
		}
		join := joinHost()
		spec := specFromInventory(inv, join)
		if join != "" && spec.joinGroup == nil {
			inventoryFleet.err = fmt.Errorf("%s=%s names no host in %s",
				joinHostEnvVar, join, os.Getenv(inventoryEnvVar))
			return
		}
		if len(spec.machines) == 0 {
			inventoryFleet.err = fmt.Errorf("%s=%s is the only host in %s, so there is no cluster for it to join",
				joinHostEnvVar, join, os.Getenv(inventoryEnvVar))
			return
		}
		inventoryFleet.spec = spec
	})
	return inventoryFleet.spec, inventoryFleet.err
}

// hostsNamedBy narrows a document to the hosts a spec names, preserving the document's own
// ordering so the leader stays first.
//
// This is what holds the join host out of the apply walk and lets the join walk have it: both
// read the same file, and the spec they are given is the difference. A spec naming every host
// -- which is every spec the other backends produce -- returns the document unchanged.
func hostsNamedBy(inv apicluster.Cluster, spec fleetSpec) apicluster.Cluster {
	wanted := make(map[string]bool, len(spec.machines))
	for _, name := range spec.hostnames() {
		wanted[name] = true
	}
	inv.Spec.Hosts = inv.Spec.Hosts.Filter(func(h *apicluster.Host) bool {
		return wanted[h.Hostname]
	})
	return inv
}

// specFromInventory derives a fleet from a document, holding out the host named by join.
//
// Separate from externalFleet because that memoises: this is the whole derivation and takes
// its inputs as arguments, so it can be exercised over several documents in one process.
func specFromInventory(inv apicluster.Cluster, join string) fleetSpec {
	spec := fleetSpec{name: inv.Metadata.Name}
	for _, h := range inv.Spec.Hosts {
		group := machineSpec{
			nameTemplate: h.Hostname,
			role:         h.Role,
			count:        1,
		}
		if join != "" && h.Hostname == join {
			spec.joinGroup = &group
			continue
		}
		spec.machines = append(spec.machines, group)
	}
	return spec
}

// provisions reports whether the backend creates the hosts it runs against.
//
// The join walk needs a host that did not exist when the install ran, which only a backend
// that creates hosts can produce. Against an external inventory it is skipped rather than
// failed: the suite has no way to add a node to somebody else's fleet, and saying so is more
// use than a failure that looks like a product defect.
func provisions() bool {
	name, err := backend()
	return err == nil && name != backendInventory
}

// canJoin reports whether the join walk has a host to join: one the backend will create, or
// one the operator created and named. A fleet with no worker group has nothing to grow.
func canJoin() bool {
	return joinHost() != "" || (provisions() && clusterConfig().joinHostname() != "")
}

// apiDialTimeout bounds the reachability probe below. It is a TCP connect to a host that is
// either a few milliseconds away or not reachable at all, so this only has to be long enough
// not to misreport a loaded machine.
const apiDialTimeout = 5 * time.Second

// reachesClusterAPI reports whether this machine can open a connection to the cluster's API
// server at the address the inventory names.
//
// Most of the suite drives the hosts over SSH, which is all any backend guarantees. Two
// steps instead talk to Kubernetes from here -- the kubeconfig the install writes and the
// health check that counts Ready nodes -- and those need a
// route to the load balancer address, which is a property of the environment rather than of
// cargoship.
//
// The VM fleet does not have one by construction: its load balancer is the leader's address on
// a multicast segment private to the qemu processes, because that is the address the other
// nodes join through, and once the firewall phase has run the only port reachable from here is
// ssh. The container fleet does have one, the docker-bridge address.
//
// So it is probed rather than declared per backend. A probe says the same thing for every
// backend, needs no flag, and cannot drift from what is actually true of the machine the suite
// is running on.
func reachesClusterAPI(loadBalancer string) bool {
	if loadBalancer == "" {
		return false
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(loadBalancer, "6443"), apiDialTimeout)
	if err != nil {
		return false
	}
	conn.Close() //nolint:errcheck // the probe is the dial; a close error says nothing about reachability
	return true
}

// TestIncusSpecTakesTheMemoryOverride holds the shared knob to the incus backend.
func TestIncusSpecTakesTheMemoryOverride(t *testing.T) {
	t.Setenv(vmMemoryEnvVar, "3072")
	require.Equal(t, "3072MiB", incusSpec(incusOS).Memory)

	t.Setenv(vmMemoryEnvVar, "")
	require.Empty(t, incusSpec(incusOS).Memory)
}

// TestVMMemoryMiB covers the knob's own parsing, which is the whole of it: a bad value has to
// read as "unset" rather than as a fleet sized zero, which qemu would refuse node by node after
// the bring-up had already fetched an image and written a key.
func TestVMMemoryMiB(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  string
		want int
	}{
		{
			name: "unset",
			set:  "",
			want: 0,
		},
		{
			name: "a size",
			set:  "2048",
			want: 2048,
		},
		{
			name: "not a number",
			set:  "2G",
			want: 0,
		},
		{
			name: "zero",
			set:  "0",
			want: 0,
		},
		{
			name: "negative",
			set:  "-1",
			want: 0,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(vmMemoryEnvVar, tt.set)
			require.Equal(t, tt.want, vmMemoryMiB())
		})
	}
}
