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

package distrocfg

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

// TestPreUninstallResetReachesKubeadmReset confirms PreUninstallReset dispatches to "kubeadm
// reset -f" first. An unconnected test host cannot run SudoExecOutput (the same limitation
// issue #288/#289 hit), so this is as far as dispatch can be observed without a real host.
func TestPreUninstallResetReachesKubeadmReset(t *testing.T) {
	d := &Upstream{}
	h := &cluster.Host{}

	err := d.PreUninstallReset(context.Background(), h)

	require.ErrorContains(t, err, "kubeadm reset")
	require.ErrorIs(t, err, cluster.ErrNotConnected)
}

// TestStopRuntimeTakesContainerdDown is the teardown half of the runtime lifecycle. The start in
// ConfigureEngine is cargoship's, so the stop has to be too: a decommissioned host that keeps
// containerd enabled comes back from a reboot serving a CRI socket for a cluster it has left.
//
// PreUninstallReset itself cannot be driven this far without a connection -- `kubeadm reset` needs
// a real host -- so the step is exercised where it can be.
func TestStopRuntimeTakesContainerdDown(t *testing.T) {
	d := &Upstream{}

	running := &fakeHost{
		serviceRunning:      true,
		allowServiceChanges: true,
	}
	host := running.attach(&cluster.Host{Hostname: "worker-1"})
	require.NoError(t, d.stopRuntime(context.Background(), host))
	require.Equal(t, []string{containerdService}, running.stopped,
		"the runtime was left running on a host the reset removed")

	// A runtime that is already down is not stopped again, which is what makes a re-run of a
	// reset over a half-removed host quiet rather than an error.
	stopped := &fakeHost{allowServiceChanges: true}
	require.NoError(t, d.stopRuntime(context.Background(), stopped.attach(&cluster.Host{Hostname: "worker-1"})))
	require.Empty(t, stopped.stopped)
}

// TestClusterRulePatternKeepsTheHostFirewall is what keeps a reset from locking an operator out: a
// ufw host drops inbound traffic by policy, so its own rules have to survive the cleanup.
func TestClusterRulePatternKeepsTheHostFirewall(t *testing.T) {
	pattern := regexp.MustCompile(clusterRulePattern)

	for _, kept := range []string{
		"*filter",
		":INPUT DROP [0:0]",
		":ufw-user-input - [0:0]",
		"-A INPUT -j ufw-before-input",
		"-A ufw-user-input -p tcp -m tcp --dport 22 -j ACCEPT",
		"-A INPUT -p tcp -m tcp --dport 22 -j ACCEPT",
		"-A DOCKER-USER -j RETURN",
		"COMMIT",
	} {
		require.NotRegexp(t, pattern, kept, "a reset would remove a rule that is not the cluster's")
	}

	for _, dropped := range []string{
		":KUBE-SERVICES - [0:0]",
		`-A INPUT -m conntrack --ctstate NEW -m comment --comment "kubernetes load balancer firewall" -j KUBE-PROXY-FIREWALL`,
		"-A POSTROUTING -j CNI-HOSTPORT-MASQ",
		`-A FORWARD -m comment --comment "cilium-feeder: CILIUM_FORWARD" -j CILIUM_FORWARD`,
		`-A POSTROUTING -m comment --comment "flanneld masq" -j FLANNEL-POSTRTG`,
		`-A INPUT -m comment --comment "cali:Cz_u1IQiXIMmKD4c" -j cali-INPUT`,
	} {
		require.Regexp(t, pattern, dropped, "a reset would leave a cluster rule behind")
	}
}

// TestCleanContainerdKeepsAnInstalledRuntime runs the command itself, since getting its condition
// backwards would wipe the images of a containerd that something else installed.
func TestCleanContainerdKeepsAnInstalledRuntime(t *testing.T) {
	for _, installed := range []bool{true, false} {
		root := t.TempDir()
		bin := t.TempDir()
		for _, dir := range []string{"etc/containerd", "var/lib/containerd"} {
			require.NoError(t, os.MkdirAll(filepath.Join(root, dir), 0o755))
		}
		rm, err := exec.LookPath("rm")
		require.NoError(t, err)
		require.NoError(t, os.Symlink(rm, filepath.Join(bin, "rm")))
		if installed {
			require.NoError(t, os.WriteFile(filepath.Join(bin, "containerd"), []byte("#!/bin/sh\n"), 0o755)) //nolint:gosec // has to be executable
		}

		sh, err := exec.LookPath("sh")
		require.NoError(t, err)
		script := strings.NewReplacer(" /etc", " "+root+"/etc", " /var", " "+root+"/var").Replace(cleanContainerdCommand)
		cmd := exec.Command(sh, "-c", script)
		cmd.Env = []string{"PATH=" + bin}
		require.NoError(t, cmd.Run())

		for _, dir := range []string{"etc/containerd", "var/lib/containerd"} {
			_, err := os.Stat(filepath.Join(root, dir))
			require.Equalf(t, installed, err == nil, "containerd installed: %t, %s kept: %t", installed, dir, err == nil)
		}
	}
}
