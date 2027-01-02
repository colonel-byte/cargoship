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
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// readyTimeout bounds the wait for the whole fleet to become usable, meaning cloud-init has
// finished: that is what installs the packages which open the fapolicyd and firewall gates,
// and what authorizes the key. One budget for the fleet rather than per node, and generous,
// for the reasons recorded on microvm's readyTimeout -- the wait is really on a package
// mirror, whose speed varies by minutes between days.
const readyTimeout = 15 * time.Minute

// pollInterval is how often a node is asked whether it is there yet.
const pollInterval = 5 * time.Second

// progressEvery is how often a wait that has not finished says so.
const progressEvery = 30 * time.Second

// progressf reports what a bring-up is waiting on, on stderr so stdout stays parseable.
func progressf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
}

// incusCmd is one incus CLI invocation.
func incusCmd(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "incus", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("incus %s: %w: %s", strings.Join(args, " "), err, out)
	}
	return string(out), nil
}

// checkTools reports the missing executables a bring-up needs.
func checkTools() error {
	var missing []string
	for _, tool := range []string{"incus", "ssh-keygen"} {
		if _, err := exec.LookPath(tool); err != nil {
			missing = append(missing, tool)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing %s; the incus CLI comes from the incus-client package", strings.Join(missing, ", "))
	}
	return nil
}

// Up brings a fleet up and returns it, with cloud-init finished on every node, each node's
// address resolved, and the inventory written. It refuses a fleet that is already up rather
// than adopting it, for the same reason microvm.Up does: a node carrying the state of a
// previous run is the one thing that makes a phase failure impossible to reason about.
func Up(ctx context.Context, spec Spec) (Fleet, error) {
	spec, err := spec.Normalize()
	if err != nil {
		return Fleet{}, err
	}
	if err := checkTools(); err != nil {
		return Fleet{}, err
	}
	nodes, err := spec.Nodes()
	if err != nil {
		return Fleet{}, err
	}

	fleet := Fleet{
		Name:   spec.Fleet,
		Remote: spec.Remote,
		Dir:    spec.StateDir,
		Nodes:  nodes,
	}
	if existing, err := instanceNames(ctx, spec.Remote, spec.Fleet); err != nil {
		return Fleet{}, err
	} else if len(existing) > 0 {
		return Fleet{}, fmt.Errorf("fleet %s is already up (%s); tear it down first with `mage dev:incusDown -fleet=%s`",
			fleet.Name, strings.Join(existing, ", "), fleet.Name)
	}

	if err := os.RemoveAll(fleet.Dir); err != nil {
		return Fleet{}, fmt.Errorf("clearing %s: %w", fleet.Dir, err)
	}
	if err := os.MkdirAll(fleet.Dir, 0o755); err != nil {
		return Fleet{}, fmt.Errorf("creating %s: %w", fleet.Dir, err)
	}
	// Absolute because it is written into the inventory, and cargoship runs from wherever the
	// developer happens to be.
	keyPath, err := filepath.Abs(filepath.Join(fleet.Dir, "key"))
	if err != nil {
		return Fleet{}, fmt.Errorf("resolving the fleet key path: %w", err)
	}
	fleet.KeyPath = keyPath
	publicKey, err := writeKeyPair(fleet.KeyPath)
	if err != nil {
		return Fleet{}, err
	}

	member := ""
	if spec.PrivateNetwork != "" {
		if member, err = launchBastion(ctx, spec, fleet, publicKey); err != nil {
			Down(fleet.Name, fleet.Remote, fleet.Dir) //nolint:errcheck // the launch failure is the one worth reporting
			return Fleet{}, err
		}
	}
	for _, n := range fleet.Nodes {
		if err := launch(ctx, spec, fleet, n, publicKey, member); err != nil {
			// A half-started fleet is torn down rather than left for the developer, and the
			// launch failure is the one worth reporting.
			Down(fleet.Name, fleet.Remote, fleet.Dir) //nolint:errcheck // the launch failure is the one worth reporting
			return Fleet{}, err
		}
	}

	waitCtx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	progressf("waiting for %d node(s) to finish cloud-init, up to %s\n", len(fleet.Nodes), readyTimeout)
	for _, n := range fleet.Nodes {
		started := time.Now()
		if err := waitForCloudInit(waitCtx, fleet, n); err != nil {
			return Fleet{}, err
		}
		progressf("  ready: %-5s %s\n", n.Name, time.Since(started).Round(time.Second))
	}

	if spec.PrivateNetwork != "" {
		if fleet.Bastion, err = bastionOf(waitCtx, fleet); err != nil {
			return Fleet{}, err
		}
		progressf("  ready: %s at %s\n", bastionName, fleet.Bastion.Address)
	}

	// A container has the host's kernel, so there is no policy of its own to enforce.
	if !spec.Containers {
		if err := enforceSELinux(waitCtx, fleet); err != nil {
			return Fleet{}, err
		}
	}

	if spec.PrivateNetwork != "" {
		if err := moveToPrivate(waitCtx, spec.PrivateNetwork, fleet); err != nil {
			return Fleet{}, err
		}
	}

	for i, n := range fleet.Nodes {
		addr, iface, err := addressOf(waitCtx, fleet, n)
		if err != nil {
			return Fleet{}, err
		}
		if spec.PrivateNetwork != "" {
			if err := ensureDefaultRoute(waitCtx, fleet, n, iface); err != nil {
				return Fleet{}, err
			}
		}
		fleet.Nodes[i].Address, fleet.Nodes[i].Interface = addr, iface
	}

	if err := writeInventory(fleet); err != nil {
		return Fleet{}, err
	}
	return fleet, nil
}

// containerArgs are the settings docs/guides/lxc-containers.md gives a container RKE2 runs in. They
// are set per instance, so a run does not depend on a profile somebody made on the daemon.
var containerArgs = []string{ //nolint:gochecknoglobals
	"-c", "linux.kernel_modules=overlay,br_netfilter,nf_conntrack,vxlan",
	"-c", "security.nesting=true",
	"-c", "security.privileged=true",
	"-c", "raw.lxc=lxc.apparmor.profile=unconfined\nlxc.cap.drop=\nlxc.mount.auto=proc:rw sys:rw",
}

//go:embed templates/network-config-container.yaml
var containerNetworkConfig string

// launch creates and starts one node, on the named cluster member unless that is empty.
func launch(ctx context.Context, spec Spec, f Fleet, n Node, publicKey, member string) error {
	data, err := userData(n, publicKey, spec.Containers)
	if err != nil {
		return err
	}
	name := f.instanceName(n)
	create := []string{
		"create", imageFor(n), name,
		"-c", "limits.cpu=" + fmt.Sprint(spec.CPUs),
		"-c", "limits.memory=" + spec.Memory,
		"-d", "root,size=" + rootDiskSize,
		"-c", "cloud-init.user-data=" + data,
	}
	create = append(create, spec.storageArgs()...)
	if member != "" {
		create = append(create, "--target", member)
	}
	// Enterprise Linux kernels ship no 9p, so their VM images refuse to start without the agent disk.
	device := []string{"config", "device", "add", name, "agent", "disk", "source=agent:config"}
	if spec.Containers {
		create = append(create, containerArgs...)
		create = append(create, "-c", "cloud-init.network-config="+containerNetworkConfig)
		// The kubelet exits without it: a privileged container has no user namespace to excuse the lack.
		device = []string{"config", "device", "add", name, "kmsg", "unix-char", "source=/dev/kmsg", "path=/dev/kmsg"}
	} else {
		create = append(create, "--vm")
	}
	for _, args := range [][]string{
		create,
		device,
		{"start", name},
	} {
		if _, err := incusCmd(ctx, args...); err != nil {
			return err
		}
	}
	return nil
}

// waitForCloudInit blocks until cloud-init has finished on a node, asking through the Incus
// guest agent rather than SSH -- the agent answers before the key is authorized, and it does
// not ride the guest's network.
//
// The agent itself takes a while to come up inside a fresh VM, so an exec that fails is a
// node still booting rather than an error. An agent that never answers is reported as that,
// because cloud-init may well have finished behind it.
func waitForCloudInit(ctx context.Context, f Fleet, n Node) error {
	started := time.Now()
	nextReport := progressEvery
	waitingOn := agentNotAnswering

	for {
		if elapsed := time.Since(started); elapsed > nextReport {
			progressf("  waiting: %-5s %s (%s)\n", n.Name, waitingOn, elapsed.Round(time.Second))
			nextReport += progressEvery
		}
		out, err := exec.CommandContext(ctx, "incus", "exec", f.instanceName(n), "--", "cloud-init", "status").Output()
		status := parseCloudInitStatus(string(out))
		waitingOn = cloudInitWaitingOn(string(out))
		switch {
		case err == nil && status == "done":
			return nil
		case status == "error":
			detail, _ := exec.CommandContext(ctx, "incus", "exec", f.instanceName(n), "--", "cloud-init", "status", "--long").Output() //nolint:errcheck // reported as context, not acted on
			return fmt.Errorf("cloud-init failed on %s:\n%s", n.Name, strings.TrimSpace(string(detail)))
		}
		select {
		case <-ctx.Done():
			if waitingOn == agentNotAnswering {
				return fmt.Errorf("the Incus guest agent on %s was not answering when the fleet's %s budget ran out, so whether cloud-init finished is not known; the fleet is still up so it can be read -- `incus console --show-log %s` shows how far the node got -- and `mage dev:incusDown` removes it",
					n.Name, readyTimeout, f.instanceName(n))
			}
			return fmt.Errorf("cloud-init did not finish on %s within the fleet's %s budget; the fleet is still up so it can be read -- `incus exec %s -- cloud-init status --long` -- and `mage dev:incusDown` removes it",
				n.Name, readyTimeout, f.instanceName(n))
		case <-time.After(pollInterval):
		}
	}
}

// enforceSELinux restarts the Rocky nodes and waits for each to come back enforcing.
//
// The community image carries no policy: cloud-init installs it as a dependency, after a boot
// that ran without one, and leaves /.autorelabel behind. The restart relabels permissively and
// then reboots itself, so only an enforcing answer means the node is done.
func enforceSELinux(ctx context.Context, f Fleet) error {
	var rocky []Node
	for _, n := range f.Nodes {
		if n.OSID == "rocky" {
			rocky = append(rocky, n)
		}
	}
	for _, n := range rocky {
		if _, err := incusCmd(ctx, "restart", f.instanceName(n)); err != nil {
			return err
		}
	}
	progressf("waiting for %d Rocky node(s) to relabel and enforce SELinux\n", len(rocky))
	for _, n := range rocky {
		for {
			out, err := exec.CommandContext(ctx, "incus", "exec", f.instanceName(n), "--", "getenforce").Output()
			if err == nil && strings.TrimSpace(string(out)) == "Enforcing" {
				progressf("  enforcing: %s\n", n.Name)
				break
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("%s did not come back enforcing SELinux; read `incus console --show-log %s`, and `mage dev:incusDown` removes the fleet",
					n.Name, f.instanceName(n))
			case <-time.After(pollInterval):
			}
		}
	}
	return nil
}

// agentNotAnswering is what a wait reports while `incus exec` cannot reach the guest.
const agentNotAnswering = "the Incus guest agent is not answering"

// cloudInitWaitingOn says what a wait that has not finished is waiting on, from the output of
// `cloud-init status`. Output with no status line never came from cloud-init: the exec did
// not reach the guest, which is the agent's doing and not a slow cloud-init.
func cloudInitWaitingOn(out string) string {
	if !strings.Contains(out, "status:") {
		return agentNotAnswering
	}
	return "cloud-init is still running"
}

// parseCloudInitStatus pulls the status out of `cloud-init status` output. An unparseable or
// empty answer reads as "running", since that is what a node still coming up gives.
func parseCloudInitStatus(out string) string {
	for line := range strings.SplitSeq(out, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "status:"); ok {
			return strings.TrimSpace(rest)
		}
	}
	return "running"
}

// ipv4 matches the first IPv4 address in incus's column output and the interface it is on,
// which incus renders as "10.0.0.5 (enp5s0)".
var ipv4 = regexp.MustCompile(`((?:[0-9]{1,3}\.){3}[0-9]{1,3}) \(([^)]+)\)`) //nolint:gochecknoglobals

// addressOf is a node's IPv4 address and its interface, asked of the daemon. The wait is only
// for DHCP being a beat behind cloud-init; by this point the guest has long been up.
func addressOf(ctx context.Context, f Fleet, n Node) (addr, iface string, err error) {
	for {
		out, err := incusCmd(ctx, listArgs(f.Remote, f.Name+"-"+n.Name, "4")...)
		if err != nil {
			return "", "", err
		}
		if m := ipv4.FindStringSubmatch(out); m != nil {
			return m[1], m[2], nil
		}
		select {
		case <-ctx.Done():
			return "", "", fmt.Errorf("%s has no IPv4 address", f.instanceName(n))
		case <-time.After(pollInterval):
		}
	}
}

// listArgs is an `incus list` of the instances whose whole name matches pattern. The remote is an
// argument of its own: joined to the pattern as remote:name, the way every other command takes
// it, list matches nothing and still exits zero.
func listArgs(remote, pattern, columns string) []string {
	args := []string{"list"}
	if remote != "" {
		args = append(args, remote+":")
	}
	return append(args, "^"+pattern+"$", "-f", "csv", "-c", columns)
}

// instancesOf matches the fleet's own instances. The fleet name as a prefix is not enough: teardown
// deletes what this matches, and cargoship-e2e is a prefix of cargoship-e2e-quorum's instances too.
func instancesOf(fleet string) string {
	return fmt.Sprintf("%s-(%s|(%s|%s|%s)[0-9]+)",
		regexp.QuoteMeta(fleet), bastionName, controllerPrefix, workerPrefix, ubuntuWorkerPrefix)
}

// instanceNames lists the fleet's instances on the daemon.
func instanceNames(ctx context.Context, remote, fleet string) ([]string, error) {
	out, err := incusCmd(ctx, listArgs(remote, instancesOf(fleet), "n")...)
	if err != nil {
		return nil, err
	}
	var names []string
	for line := range strings.SplitSeq(strings.TrimSpace(out), "\n") {
		if line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}

// Down tears a fleet down and removes its local state. It is not an error to tear down a
// fleet that is not running: that is the state Down is asked to reach. The daemon is the
// authority on what exists, so the instances deleted are the ones listed rather than the
// ones a spec would derive.
func Down(fleet, remote, stateDir string) error {
	spec, err := Spec{Fleet: fleet, Remote: remote, StateDir: stateDir, Controllers: 1}.Normalize()
	if err != nil {
		return err
	}
	if err := checkTools(); err != nil {
		return err
	}

	ctx := context.Background()
	names, err := instanceNames(ctx, spec.Remote, spec.Fleet)
	if err != nil {
		return err
	}
	for _, name := range names {
		if spec.Remote != "" {
			name = spec.Remote + ":" + name
		}
		if _, err := incusCmd(ctx, "delete", "--force", name); err != nil {
			return err
		}
	}
	if err := os.RemoveAll(spec.StateDir); err != nil {
		return fmt.Errorf("removing %s: %w", spec.StateDir, err)
	}
	return nil
}

// Status is one instance's name and state as the daemon reports it.
type Status struct {
	Name  string
	State string
}

// List reports the fleet's instances and their states, straight from the daemon.
func List(fleet, remote string) ([]Status, error) {
	spec, err := Spec{Fleet: fleet, Remote: remote, Controllers: 1}.Normalize()
	if err != nil {
		return nil, err
	}
	if err := checkTools(); err != nil {
		return nil, err
	}

	out, err := incusCmd(context.Background(), listArgs(spec.Remote, instancesOf(spec.Fleet), "ns")...)
	if err != nil {
		return nil, err
	}

	var statuses []Status
	for line := range strings.SplitSeq(strings.TrimSpace(out), "\n") {
		name, state, ok := strings.Cut(line, ",")
		if !ok {
			continue
		}
		statuses = append(statuses, Status{Name: name, State: state})
	}
	return statuses, nil
}

// writeKeyPair generates the fleet's SSH key and returns the public half. A key per fleet,
// not per developer: it is generated by the bring-up, lives in the fleet directory, and goes
// away with it.
func writeKeyPair(path string) (string, error) {
	out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "",
		"-C", "cargoship-incus", "-f", path).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("generating the fleet key at %s: %w: %s", path, err, out)
	}
	pub, err := os.ReadFile(path + ".pub")
	if err != nil {
		return "", fmt.Errorf("reading the generated public key: %w", err)
	}
	return strings.TrimSpace(string(pub)), nil
}
