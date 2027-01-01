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
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/test"
	blcluster "github.com/k0sproject/bootloose/pkg/cluster"
	"github.com/k0sproject/bootloose/pkg/config"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// The cluster deliberately runs three OS families. Several apply phases route on the family --
// the RPM, APT and BIN upload phases, SELinux, fapolicyd, the firewall backend -- and a
// single-family cluster leaves every branch it does not match untested, with the gate
// assertions passing vacuously. Fedora brings the dnf/rpm and firewalld paths the Debian image
// never exercises. Alpine is neither family, which is the only way the BIN upload phase gets
// tested as the path it is rather than as a fallback; it does not run the engine, see
// uploadOnlyPrefix in cluster_inventory.go.
const (
	bootUbuntu = "ghcr.io/colonel-byte/bootloose/ubuntu-26:latest"
	bootFedora = "ghcr.io/colonel-byte/bootloose/fedora-44:latest"
	bootAlpine = "ghcr.io/colonel-byte/bootloose/alpine-3.23:latest"
)

// Machine name templates. The inventory maps a machine to a role by prefix, "kc" for
// controller and "kw" for worker, so the trailing letter marks the image without needing a
// second lookup: kc0, kc1, kcf0, kw0, kw1, kw2, kwf0, kwf1, kwf2, kwa0.
const (
	bootKC  = "kc%d"
	bootKCF = "kcf%d"
	bootKW  = "kw%d"
	bootKWF = "kwf%d"
	// bootKWA is built from uploadOnlyPrefix so that the name the machines get and the prefix
	// the inventory tests for cannot drift apart.
	bootKWA = uploadOnlyPrefix + "%d"
)

var (
	e2e   test.CargoE2ETest //nolint:gochecknoglobals
	ports = []config.PortMapping{
		{
			ContainerPort: 22,
		},
	}
	// engineData mounts a Docker volume over the engine's data directory on every machine.
	//
	// The engine runs its own containerd, whose default snapshotter is overlayfs, and overlayfs
	// cannot be stacked on itself: given an upperdir that is already on an overlay mount the
	// kernel refuses with EINVAL. Whether that happens depends on the storage driver of the
	// Docker running the nodes. With overlay2 -- the default, and what a GitHub hosted runner
	// uses -- a container's root filesystem is an overlay mount, so containerd's snapshotter
	// lands on one and the engine never gets past "server is not ready".
	//
	// An anonymous volume is not part of that root filesystem. Docker backs it with a directory
	// on whatever filesystem holds /var/lib/docker, so the snapshotter gets a plain one and
	// mounts normally. This is the same arrangement kind's node image makes with its VOLUME
	// declaration, for the same reason.
	//
	// The volume is anonymous rather than named on purpose: a named volume would carry one
	// run's engine state into the next, and every walk here assumes it starts from nodes with
	// no engine on them. The cost is that the volumes outlive `docker rm -f`, which does not
	// remove them -- stopBootlooseContainers in magefiles/test-e2e-cluster.go passes -v so a
	// local run does not accumulate them.
	engineData = []config.Volume{
		{
			Type:        "volume",
			Destination: "/var/lib/rancher",
		},
	}
	// stageOS is the inventory a stage-only run provisions instead: one machine per family per
	// role, and the upload-only Alpine node.
	//
	// Five is the floor rather than three, because the upload phases route on family and role
	// together -- APTUploadFiles.Prepare filters p.control and p.workers by both -- and the file
	// list is picked per role. With one machine per family each family has to take a single
	// role, and the other role's host set for that family is empty, so half the cells the
	// upload phases branch on go unvisited. That is the axis the bug in phase/55's host
	// claiming lived on, so it is the one cell a smaller inventory must not lose.
	//
	// Nothing else the staging phases do is sensitive to how many machines there are. The
	// upload batching is bounded by applyConcurrency, which is 300, so every host already goes
	// in one batch; and the WorkerConcurrent batching is only reached in the initialize and
	// upgrade phases, which a stage-only run skips.
	stageOS = fleetSpec{
		name: "cargoship-e2e",
		machines: []machineSpec{
			{nameTemplate: bootKC, image: bootUbuntu, osID: "ubuntu", count: 1},
			{nameTemplate: bootKCF, image: bootFedora, osID: "fedora", count: 1},
			{nameTemplate: bootKW, image: bootUbuntu, osID: "ubuntu", count: 1},
			{nameTemplate: bootKWF, image: bootFedora, osID: "fedora", count: 1},
			{nameTemplate: bootKWA, image: bootAlpine, osID: "alpine", count: 1},
		},
	}
)

// stageMachine builds one machine of stageOS or k3sOS. Every machine differs only in its name
// and its image; the rest is shared.
//
// Every machine is privileged, which is what lets the engine run in a container at all: the
// engine mounts filesystems, loads kernel modules and runs its own containerd, none of which an
// unprivileged container is allowed to do. It is also what lets the prepare phase finish. That
// phase runs `sysctl -p` on the file cargoship writes, and the example package carries keys that
// are not network namespaced -- vm.max_map_count, fs.file-max, kernel.panic. Unprivileged,
// /proc/sys is mounted read only, those keys are refused, and sysctl exits 1.
//
// The cost is that the settings land on the kernel of whatever machine runs the tests, because
// those keys are shared with the host. That is the same bargain every engine-in-Docker test
// harness makes.
//
// See engineData for the volume every machine gets.
func stageMachine(name, image string) *config.Machine {
	return &config.Machine{
		Name:         name,
		Image:        image,
		Privileged:   true,
		PortMappings: ports,
		Volumes:      engineData,
	}
}

// k3sOS is the inventory a full walk provisions: one controller and four workers split across
// the Ubuntu and Fedora images, no upload-only Alpine host. It is a single-controller k3s
// cluster -- SQLite datastore, no etcd raft quorum -- which is what lets it run reliably on a
// hosted runner: an earlier three-controller rke2 topology's embedded etcd raft quorum hit
// timeouts there under the CPU contention of ten nested node containers, and k3s's SQLite
// datastore has no quorum to time out. The Alpine upload-only host is left out because it
// exercises the BIN-upload fallback path, which the stage job's stageOS already covers.
var k3sOS = fleetSpec{ //nolint:gochecknoglobals
	name: "cargoship-e2e",
	machines: []machineSpec{
		{nameTemplate: bootKC, image: bootUbuntu, osID: "ubuntu", count: 1},
		{nameTemplate: bootKW, image: bootUbuntu, osID: "ubuntu", count: 2},
		{nameTemplate: bootKWF, image: bootFedora, osID: "fedora", count: 2},
	},
}

// clusterConfig is the fleet this run provisions: the smaller staging inventory when asked for
// that, and the full k3s inventory otherwise.
//
// The microvm backend has one fleet rather than two. Its reason for having a staging split
// does not apply: that split exists because a hosted runner could not reliably bring an engine
// up inside nested containers, and a virtual machine has none of that trouble. A stage-only
// run against VMs still stops before the engine phases, it just does so on the same nodes.
func clusterConfig() fleetSpec {
	switch name, err := backend(); {
	case err != nil:
	case name == backendInventory:
		// Derived from the operator's document, so a failure to read it surfaces as an empty
		// fleet here and as the real error from provision, which runs first.
		spec, err := externalFleet()
		if err != nil {
			return fleetSpec{}
		}
		return spec
	case name == backendMicroVM:
		return vmOS
	case name == backendIncus && controllersOnly():
		return incusControllers
	case name == backendIncus:
		return incusOS
	}
	if stageOnly() {
		return stageOS
	}
	return k3sOS
}

// stageOnlyEnvVar stops the run at the boundary phase/60 draws. The phases up to and including
// it stage files and render the engine config onto the nodes without starting anything; every
// phase after it installs, starts or queries the engine. It is off by default, so a local run
// walks everything.
//
// The two halves are worth separating because they cost different amounts and depend on
// different things. The staging half finishes in about three minutes and asks nothing of the
// machine beyond Docker. The engine half brings up a k3s cluster, which needs a container
// runtime nested inside the node containers -- see engineData for what that costs. Turning
// this on is how a runner that cannot give the engine half what it needs still covers the
// phases that do not need it.
const stageOnlyEnvVar = "CARGOSHIP_E2E_STAGE_ONLY"

// stageOnly reports whether the run was asked to stop before the engine phases.
func stageOnly() bool {
	on, err := strconv.ParseBool(os.Getenv(stageOnlyEnvVar))
	return err == nil && on
}

// keepClusterEnvVar leaves the machines running when the run failed, instead of deleting them
// on the way out.
//
// What a failed engine phase leaves behind is thin. The phase captures the journal of the one
// host whose wait timed out -- captureServiceLogsOnFailure in phase/06_service_logs.go -- and
// nothing at all from the hosts that came up before it. A controller that cannot join usually
// fails because of a node that started earlier, so those hosts are where the explanation is,
// and their containers are the only place their journals exist. Deleting the cluster takes
// them with it.
//
// It is off by default, because a local run that leaves five containers and their volumes
// behind is a surprise. CI turns it on and then removes the containers itself, in the step
// after the one that reads them.
const keepClusterEnvVar = "CARGOSHIP_E2E_KEEP_CLUSTER"

// keepCluster reports whether a failed run was asked to leave its machines running.
func keepCluster() bool {
	on, err := strconv.ParseBool(os.Getenv(keepClusterEnvVar))
	return err == nil && on
}

var (
	// rootDir is the repo root, which TestMain chdirs into before running any test.
	rootDir string //nolint:gochecknoglobals

	// The bootloose cluster is provisioned lazily by requireCluster rather than in TestMain,
	// so a filtered run (-short, or -run against a test that never calls it) still starts no
	// container and needs no Docker.
	clusterOnce    sync.Once          //nolint:gochecknoglobals
	testCluster    *blcluster.Cluster //nolint:gochecknoglobals
	testClusterErr error              //nolint:gochecknoglobals

	// The join walk's machine is provisioned the same way, on first use, so that a run that
	// never reaches the join walk starts one fewer container.
	joinOnce sync.Once //nolint:gochecknoglobals
	joinErr  error     //nolint:gochecknoglobals

	// fullClusterConfigPath is the inventory holding every machine, including the upload-only
	// Alpine node. The phase harness is built from it, because the upload phases are meant to
	// see that node. e2e.ClusterConfigPath points at the cluster-only inventory instead: the
	// whole-action steps run prepare, apply and reset, which would try to install the engine
	// on a host that cannot run it.
	fullClusterConfigPath string //nolint:gochecknoglobals

	// kubeconfigPath is the file KUBECONFIG points at for the whole run. TestMain owns it
	// rather than a suite, because the suites hand the cluster to each other: the apply walk
	// writes it, the upgrade walk rewrites it, and the reset walk asserts it survives a
	// teardown that can no longer reach a controller.
	kubeconfigPath string //nolint:gochecknoglobals
)

// TestClusterPhases runs the walks in the only order they work in. The dry-run walk reports over
// nodes with nothing on them and asserts it left them that way, the apply walk installs the distro
// on the shared cluster, the config-sync walk rolls a registry out to it and takes it back, the
// join walk adds a machine to it, the upgrade walk moves that cluster to a newer package, the
// removal walk takes the joined machine out again, and the reset walk takes the distro back off.
// They share one cluster and one kubeconfig, so they are subtests of one parent rather than
// top-level tests whose order would depend on declaration order.
//
// With fromReleaseEnvVar set, a published release does the install and the walks after it are the same.
//
// The join walk runs before the upgrade rather than after it so that the upgrade has to carry
// the node that joined late as well as the nodes the install bootstrapped.
func TestClusterPhases(t *testing.T) {
	if os.Getenv(fromReleaseEnvVar) != "" {
		if !t.Run("release", func(t *testing.T) { suite.Run(t, new(ReleaseSuite)) }) {
			t.Log("the release did not install, or this checkout could not take its cluster over")
			return
		}
	} else if !installWalks(t) {
		return
	}

	// The later walks run whatever the walk before them did. A half-joined or half-upgraded
	// cluster is still a cluster reset has to be able to tear down, and TestMain deletes the
	// containers either way.
	joined := false
	if canJoin() {
		joined = t.Run("join", func(t *testing.T) { suite.Run(t, new(JoinPhaseSuite)) })
	} else if !removesController() {
		t.Logf("the join walk needs a host that was not in the cluster when the install ran; this backend creates none, so name one with %s", joinHostEnvVar)
	}
	t.Run("upgrade", func(t *testing.T) { suite.Run(t, new(UpgradePhaseSuite)) })
	if joined || removesController() {
		t.Run("removal", func(t *testing.T) { suite.Run(t, new(RemovalSuite)) })
	} else {
		t.Log("the removal walk takes out the machine the join walk added, and none joined")
	}
	t.Run("reset", func(t *testing.T) { suite.Run(t, new(ResetSuite)) })
}

// installWalks installs the cluster with this checkout, and reports whether the later walks have one
// to start from.
func installWalks(t *testing.T) bool {
	t.Helper()

	// The dry-run walk goes first because it is the only walk whose assertions are negative:
	// it asserts the hosts carry nothing, which is only meaningful before the apply walk puts
	// something on them. A failure here does not stop the install, since a dry run that wrote
	// to a host is a bug in the dry run rather than a cluster the later walks cannot use.
	t.Run("dryrun", func(t *testing.T) { suite.Run(t, new(DryRunSuite)) })

	if !t.Run("apply", func(t *testing.T) { suite.Run(t, new(ApplyPhaseSuite)) }) {
		t.Log("apply failed: the join, upgrade and reset walks all need the cluster it installs")
		return false
	}

	// The later walks start from the cluster the apply walk installed, so a stage-only run has
	// nothing for them to act on. The apply walk skips its own engine steps one at a time; these
	// are skipped whole, because reaching them would mean provisioning the extra machine and
	// walking every phase again to arrive at suites of uniformly skipped tests.
	if stageOnly() {
		t.Log("stage-only run: the join, upgrade and reset walks all need a started cluster")
		return false
	}

	t.Run("config-sync", func(t *testing.T) { suite.Run(t, new(ConfigSyncSuite)) })

	return true
}

func TestMain(m *testing.M) {
	var err error
	// This suite calls the cargoship packages directly rather than shelling out, so it needs
	// the chdir into the repo root and the architecture, but no binary under build/.
	e2e, rootDir, err = test.BootstrapInProcess()
	if err != nil {
		log.Fatal(err)
	}

	kubeDir, err := os.MkdirTemp("", "cargoship-e2e-kube")
	if err != nil {
		log.Fatal(err)
	}
	kubeconfigPath = filepath.Join(kubeDir, "config")
	if err := os.Setenv("KUBECONFIG", kubeconfigPath); err != nil {
		log.Fatal(err)
	}

	code := m.Run()

	stopHostMonitor(code != 0)

	if err := os.RemoveAll(kubeDir); err != nil {
		log.Print(err)
	}

	// Removing the hosts takes a failed run's evidence with them; see keepClusterEnvVar. The
	// exit code is untouched either way, so a kept cluster is still a failed run.
	if code == 0 || !keepCluster() {
		if err := teardown(); err != nil {
			log.Print(err)
			os.Exit(1)
		}
	}
	os.Exit(code)
}

// requireCluster provisions the shared bootloose cluster on first use and points e2e at the
// generated inventory.
func requireCluster(t *testing.T) {
	t.Helper()

	clusterOnce.Do(func() {
		// Every backend that creates hosts regenerates their SSH host keys each time, so a
		// known-hosts entry is wrong by construction. Set before anything connects, watchHosts
		// included, or the first connection writes to the developer's own known_hosts.
		if testClusterErr = os.Setenv("SSH_KNOWN_HOSTS", ""); testClusterErr != nil {
			return
		}
		var inv apicluster.Cluster
		if inv, testClusterErr = provision(context.Background(), clusterConfig()); testClusterErr != nil {
			return
		}
		if testClusterErr = writeInventories(inv); testClusterErr != nil {
			return
		}
		watchHosts(t, inv)
		testClusterErr = blockRegistries(inv)
	})
	require.NoError(t, testClusterErr)
}

// requireJoinMachine adds the machine the join walk joins to the cluster, and rewrites both
// inventories so that every later walk sees it. It is the same bootloose config with one more
// Fedora worker in it: CreateMachine skips a container that already exists, so the call
// creates kwf2 and leaves the five machines the apply walk installed running.
//
// The new cluster object replaces testCluster. bootloose finds a cluster's machines by walking
// the config it was built from rather than by asking Docker, so the object built from the
// five-machine config would leave the sixth container behind on shutdown.
func requireJoinMachine(t *testing.T) {
	t.Helper()
	requireCluster(t)

	joinOnce.Do(func() {
		inv, err := provision(context.Background(), clusterConfig().withJoinMachine())
		if err != nil {
			joinErr = err
			return
		}
		if joinErr = writeInventories(inv); joinErr != nil {
			return
		}
		watchHosts(t, inv)
		joinErr = blockRegistries(inv)
	})
	require.NoError(t, joinErr)
}

// writeInventories writes an inventory into the two files the walks read: the full one the
// phase harness is built from, and the engine-only one the CLI-driven steps are given. The
// join walk calls it a second time, once its machine is up, so that both files name the node
// it added.
//
// It takes an already-rendered inventory rather than the thing that was provisioned. That is
// the whole seam between the suite and whatever provides its hosts: nothing downstream of
// these two files knows what they describe, because phase_harness.go loads them through
// load.ClusterDefinition exactly as the CLI does.
func writeInventories(inv apicluster.Cluster) error {
	invDir := filepath.Join(rootDir, "test/e2e/cluster")
	enableEtcdctl(&inv)
	enableEtcdSnapshot(&inv)
	inv.Spec.Config.Images.ControllersOnly = embeddedRegistry()

	fullPath := filepath.Join(invDir, withRunID("generated-cluster-full")+".yaml")
	if err := writeClusterInventory(inv, fullPath); err != nil {
		return err
	}
	fullClusterConfigPath = fullPath

	invPath := filepath.Join(invDir, withRunID("generated-cluster")+".yaml")
	if err := writeClusterInventory(engineHosts(inv), invPath); err != nil {
		return err
	}
	e2e.ClusterConfigPath = invPath

	return nil
}

// enableEtcdctl turns on the rke2 package's optional etcdctl tool, which is the only
// executable in its spec.config.files. Without it nothing in the suite exercises a
// `when`-gated executable upload, or the allow rule phase 22 generates for an executable
// target -- the rke2 package's own `os.fapolicyd` block would hide the generated file
// behind the hand-written one.
//
// Only the rke2 package declares `tools.etcdctl`, and the generated values.schema.json sets
// additionalProperties:false, so setting it for k3s or upstream would fail validation before
// a host was touched.

func enableEtcdctl(inv *apicluster.Cluster) {
	if distroID() != "rke2" {
		return
	}
	if inv.Spec.Config.Values == nil {
		inv.Spec.Config.Values = map[string]any{}
	}
	inv.Spec.Config.Values["tools"] = map[string]any{
		"etcdctl": map[string]any{"enabled": true},
	}
}

// setup provisions a fleet as bootloose containers.
func setup(spec fleetSpec) (*blcluster.Cluster, error) {
	cfg := spec.bootlooseConfig()
	cluster, err := blcluster.New(cfg)
	if err != nil {
		return nil, err
	}
	if err := cluster.Create(); err != nil {
		return nil, err
	}
	return cluster, detachHostsFile(cluster)
}

// bootlooseInventory renders the live bootloose machines as a Cluster inventory.
//
// The key path is resolved here rather than in renderClusterInventory because it is a property
// of how bootloose was asked to provision the cluster -- it generates the pair at that path on
// first Create -- and not of the cluster it produced.
func bootlooseInventory(c *blcluster.Cluster, spec fleetSpec) (apicluster.Cluster, error) {
	keyPath, err := filepath.Abs(spec.bootlooseConfig().Cluster.PrivateKey)
	if err != nil {
		return apicluster.Cluster{}, err
	}
	return renderClusterInventory(c, keyPath)
}

// detachHostsFileScript replaces the bind mount Docker puts over /etc/hosts with an ordinary
// file holding the same lines. It does nothing when /etc/hosts is already an ordinary file, so
// that it can run again over machines an earlier call already handled -- which is what the
// join walk does when it grows the cluster.
const detachHostsFileScript = `
if grep -q ' /etc/hosts ' /proc/mounts; then
	cp /etc/hosts /tmp/hosts.detach &&
	umount /etc/hosts &&
	cat /tmp/hosts.detach > /etc/hosts &&
	rm -f /tmp/hosts.detach
fi
`

// detachHostsFile runs that script on every machine in the cluster.
//
// Docker bind mounts a file it owns over /etc/hosts in every container, and a bind-mounted
// file cannot be replaced from inside: phase/25_modify_hosts_file.go writes a temp file and
// installs it over /etc/hosts, which is what a host expects and what fails here with EBUSY.
// The failure is the container, not the phase, and it is not even reported consistently --
// the Ubuntu image's install prints the error and exits 0, so the same broken write passes
// there and fails on Fedora and Alpine.
//
// Undoing the mount leaves the file it was covering, with the addresses Docker had already
// written into it, and the nodes can then rewrite it the way a real host would. What is given
// up is Docker's own upkeep of that file, which matters only if a machine's address changes
// while the cluster is up. Nothing in the suite restarts a machine, and the phase under test
// is the one that maintains those entries from then on.
func detachHostsFile(c *blcluster.Cluster) error {
	machines, err := c.Inspect(nil)
	if err != nil {
		return fmt.Errorf("failed to list the cluster's machines: %w", err)
	}
	for _, machine := range machines {
		name := machine.ContainerName()
		out, err := exec.Command("docker", "exec", name, "sh", "-c", detachHostsFileScript).CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to detach /etc/hosts on %s: %w: %s", name, err, out)
		}
	}
	return nil
}

func shutdown(cluster *blcluster.Cluster) error {
	return cluster.Delete()
}
