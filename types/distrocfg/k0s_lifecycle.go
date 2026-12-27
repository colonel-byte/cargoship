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
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/retry"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/sh"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// k0sKubeletConf is written once a node has its kubelet credentials, so it marks a joined host.
	k0sKubeletConf = k0sDataDir + "/kubelet.conf"
	// k0sJoinTokenFile stays after the join, since the service unit names it. The token expires.
	k0sJoinTokenFile = k0sConfigDir + "/join-token"
	// k0sEtcdDir exists only on a controller that stores the cluster in embedded etcd.
	k0sEtcdDir = k0sDataDir + "/etcd"

	// k0sStartTimeout covers the image bundle import, which takes minutes on a slow disk.
	k0sStartTimeout = 10 * time.Minute
)

// IsBootstrapped reports whether host has already formed or joined the cluster.
func (d *K0s) IsBootstrapped(host *cluster.Host) bool {
	return host.FileExist(k0sKubeletConf)
}

// Bootstrap installs the k0s service, starts it, and waits for the host's node to register. Every
// host but the leader joins with a token the leader mints for its role.
func (d *K0s) Bootstrap(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error {
	if run.Leader == nil {
		return ErrNoLeader
	}

	if !host.Metadata.IsLeader {
		role := "worker"
		if host.IsController() {
			role = "controller"
		}
		token, err := run.Leader.SudoExecOutput(d.DistroCmdf("token create --role=%s --expiry=1h", role), cmd.HideOutput())
		if err != nil {
			return fmt.Errorf("creating a %s join token: %w", role, err)
		}
		if err := host.WriteFile(k0sJoinTokenFile, token, modeConfigFile); err != nil {
			return fmt.Errorf("writing %s: %w", k0sJoinTokenFile, err)
		}
	}

	if _, err := host.SudoExecOutput(d.installCommand(host, dis)); err != nil {
		return fmt.Errorf("k0s install: %w", err)
	}

	service := d.serviceFor(host)
	if err := host.EnableService(ctx, service); err != nil {
		return fmt.Errorf("enabling %s: %w", service, err)
	}
	// Restarted rather than started, so a retry over a host that got this far picks up the new unit.
	if err := host.RestartService(ctx, service); err != nil {
		return fmt.Errorf("starting %s: %w", service, err)
	}

	logger.From(ctx).Info("waiting for the node to register", "host", host, "service", service)
	if err := retry.Timeout(ctx, k0sStartTimeout, func(_ context.Context) error {
		return d.joined(host, run.Leader)
	}); err != nil {
		return fmt.Errorf("%s did not join the cluster, see `journalctl -u %s` on it: %w", host, service, err)
	}
	return nil
}

// joined returns nil once host's node is registered and, on a controller, its API server is ready.
func (d *K0s) joined(host, leader *cluster.Host) error {
	if host.IsController() {
		if err := host.SudoExec(d.KubectlCmdf(host, d.Data, "get --raw=/readyz")); err != nil {
			return err
		}
	}
	return leader.SudoExec(d.KubectlCmdf(leader, d.Data, "get node %s", sh.Quote(k0sNodeName(host))))
}

// installCommand renders the `k0s install` that writes the host's service unit.
func (d *K0s) installCommand(host *cluster.Host, dis distro.Distro) string {
	args := []string{"install", "worker"}
	if host.IsController() {
		// shortcut: every controller also runs a node; make --enable-worker optional to support ones that do not.
		args = []string{"install", "controller", "--enable-worker", "--config=" + d.ConfigPath()}
	}
	// --force replaces the unit an earlier failed run left, which k0s otherwise refuses to do.
	args = append(args, "--force")
	if !host.Metadata.IsLeader {
		args = append(args, "--token-file="+k0sJoinTokenFile)
	}
	if len(host.Engine.NodeLabels) > 0 {
		labels := NodeLabelsMapToList(host.Engine.NodeLabels)
		slices.Sort(labels)
		args = append(args, "--labels="+strings.Join(labels, ","))
	}
	if len(host.Engine.NodeTaints) > 0 {
		args = append(args, "--taints="+strings.Join(host.Engine.NodeTaints, ","))
	}

	kubelet := []string{"--hostname-override=" + k0sNodeName(host)}
	// A dual-stack kubelet needs an address per family and only one is known, so k0s is left to detect both.
	if host.PrivateAddress != "" && dis.Spec.Config.Engine.Dig(config.EngineConfig, "network", "dualStack", "enabled") != true {
		kubelet = append(kubelet, "--node-ip="+host.PrivateAddress)
	}
	if host.Engine.ProviderID != "" {
		kubelet = append(kubelet, "--provider-id="+host.Engine.ProviderID)
	}
	args = append(args, "--kubelet-extra-args="+strings.Join(kubelet, " "))

	return sh.Command(d.BinaryPath(), args...)
}

// RemoveMember takes host's etcd member out of the cluster, asking leader to do it.
func (d *K0s) RemoveMember(ctx context.Context, leader, host *cluster.Host) error {
	// Stat rather than FileExist, which is false for a directory. A cluster on kine has no members.
	if _, err := leader.Stat(k0sEtcdDir); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("looking for etcd on %s: %w", leader, err)
	}
	out, err := leader.SudoExecOutput(d.DistroCmdf("etcd member-list"))
	if err != nil {
		return fmt.Errorf("k0s etcd member-list: %w", err)
	}
	member, err := isK0sEtcdMember(out, host.PrivateAddress)
	if err != nil {
		return err
	}
	if !member {
		logger.From(ctx).Warn("no etcd member has this host's address, so none is removed", "host", host, "address", host.PrivateAddress, "members", out)
		return nil
	}
	if _, err := leader.SudoExecOutput(d.DistroCmdf("etcd leave --peer-address=%s", sh.Quote(host.PrivateAddress))); err != nil {
		return fmt.Errorf("k0s etcd leave: %w", err)
	}
	return nil
}

// isK0sEtcdMember reports whether `k0s etcd member-list` output holds a member at address.
func isK0sEtcdMember(out, address string) (bool, error) {
	var list struct {
		Members map[string]string `json:"members"`
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return false, fmt.Errorf("reading the k0s etcd member list %q: %w", out, err)
	}
	for _, peer := range list.Members {
		if u, err := url.Parse(peer); err == nil && u.Hostname() == address {
			return true, nil
		}
	}
	return false, nil
}

// PreUninstallReset stops the service and runs `k0s reset`, which refuses to work on a running node.
func (d *K0s) PreUninstallReset(_ context.Context, host *cluster.Host) error {
	service := d.serviceFor(host)
	if err := stopIfRunning(host, service); err != nil {
		return fmt.Errorf("stopping %s: %w", service, err)
	}
	if !host.FileExist(d.BinaryPath()) {
		return nil
	}
	if _, err := host.SudoExecOutput(d.DistroCmdf("reset")); err != nil {
		return fmt.Errorf("k0s reset: %w", err)
	}

	for _, c := range []string{
		"ip link delete kube-bridge",
		"ip link delete vxlan.calico",
		fmt.Sprintf(dropClusterRules, "iptables"),
		fmt.Sprintf(dropClusterRules, "ip6tables"),
	} {
		_ = host.SudoExec(c) //nolint:errcheck // best-effort; which links exist depends on the CNI
	}
	return nil
}
