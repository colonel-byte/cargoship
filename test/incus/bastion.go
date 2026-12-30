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
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/k0sproject/rig/v2/protocol/ssh"
)

const (
	bastionName  = "bastion"
	bastionUser  = "jump"
	bastionImage = ubuntuImage

	// The bastion's interfaces: eth0 is on the default profile's network, eth1 on the fleet's.
	bastionPublic  = "eth0"
	bastionPrivate = "eth1"
)

//go:embed templates/network-config-bastion.yaml
var bastionNetworkConfig string

// Bastion is the jump host of a fleet whose nodes are on a network of their own.
type Bastion struct {
	// Address is where this machine reaches the bastion.
	Address string
	// PrivateAddress is the bastion's address on the fleet's network, which is where the nodes see
	// their connections come from.
	PrivateAddress string
}

// sshConfig is the inventory's `ssh.bastion` for the fleet, or nil where the nodes are reached directly.
func (f Fleet) sshConfig() *ssh.Config {
	if f.Bastion == nil {
		return nil
	}
	return &ssh.Config{
		Address: f.Bastion.Address,
		User:    bastionUser,
		Port:    22,
		KeyPath: &f.KeyPath,
	}
}

// launchBastion creates and starts the bastion. It is a container, since all it does is relay SSH.
//
// It returns the cluster member the nodes have to go on, empty where any will do. A bridge such as
// incusbr0 is a separate network on every member, so there it is the one the bastion landed on.
func launchBastion(ctx context.Context, spec Spec, f Fleet, publicKey string) (string, error) {
	data, err := renderUserData("bastion", seedView{
		Name:      bastionName,
		User:      bastionUser,
		PublicKey: publicKey,
	})
	if err != nil {
		return "", err
	}
	name := f.instanceName(Node{Name: bastionName})
	for _, args := range [][]string{
		append([]string{
			"create", bastionImage, name,
			"-c", "cloud-init.user-data=" + data,
			"-c", "cloud-init.network-config=" + bastionNetworkConfig,
		}, spec.storageArgs()...),
		{"config", "device", "add", name, bastionPrivate, "nic", "name=" + bastionPrivate, "network=" + spec.PrivateNetwork},
		{"start", name},
	} {
		if _, err := incusCmd(ctx, args...); err != nil {
			return "", err
		}
	}
	network, err := incusCmd(ctx, "query", networkPath(spec.Remote, spec.PrivateNetwork))
	if err != nil {
		return "", err
	}
	if spans, err := spansMembers(network); err != nil || spans {
		return "", err
	}
	out, err := incusCmd(ctx, listArgs(f.Remote, f.Name+"-"+bastionName, "L")...)
	if err != nil {
		return "", err
	}
	return memberName(out), nil
}

// networkPath is the API path of a network, on the CLI's current remote when none is named.
func networkPath(remote, network string) string {
	path := "/1.0/networks/" + network
	if remote != "" {
		return remote + ":" + path
	}
	return path
}

// spansMembers reports whether a network, as the API describes it, is one network on every member.
func spansMembers(network string) (bool, error) {
	var got struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal([]byte(network), &got); err != nil {
		return false, fmt.Errorf("reading the fleet's network: %w", err)
	}
	return got.Type != "bridge", nil
}

// moveToPrivate takes the nodes off the default profile's network and puts them on the fleet's.
//
// It runs once cloud-init is done, because that installs packages and the fleet's network may have
// no way out. The device is the default profile's eth0, which `incus admin init` creates.
func moveToPrivate(ctx context.Context, network string, f Fleet) error {
	for _, n := range f.Nodes {
		name := f.instanceName(n)
		if err := waitForBoot(ctx, f, n); err != nil {
			return err
		}
		for _, args := range [][]string{
			{"stop", name},
			{"config", "device", "override", name, bastionPublic, "network=" + network},
			{"start", name},
		} {
			if _, err := incusCmd(ctx, args...); err != nil {
				return err
			}
		}
	}
	for _, n := range f.Nodes {
		if err := waitForCloudInit(ctx, f, n); err != nil {
			return err
		}
	}
	return nil
}

// waitForBoot blocks until systemd has started everything on a node. The guest agent answers before
// logind does, and a VM asked to stop in between loses the request and never shuts down.
func waitForBoot(ctx context.Context, f Fleet, n Node) error {
	for {
		out, _ := exec.CommandContext(ctx, "incus", "exec", f.instanceName(n), "--", "systemctl", "is-system-running").Output() //nolint:errcheck // it exits non-zero for every state but running
		if booted(string(out)) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s did not finish booting, so it cannot be moved to the fleet's network: %w", n.Name, ctx.Err())
		case <-time.After(pollInterval):
		}
	}
}

// booted reads `systemctl is-system-running`. A degraded node has finished booting too.
func booted(out string) bool {
	state := strings.TrimSpace(out)
	return state == "running" || state == "degraded"
}

// defaultRouteScript changes nothing on a node whose network handed out a default route. On any other it
// writes a systemd unit that adds one on every boot, and starts it. The interface is its first argument.
const defaultRouteScript = `set -e
interface="$1"

if ip route show default | grep -q .; then
  exit 0
fi

# Restart is for Ubuntu, which can start the unit before the interface is up.
cat >/etc/systemd/system/e2e-default-route.service <<UNIT
[Unit]
Description=Default route for the e2e fleet
Wants=network-online.target
After=network-online.target
StartLimitIntervalSec=0

[Service]
Type=oneshot
RemainAfterExit=yes
Restart=on-failure
RestartSec=1
ExecStart=/bin/sh -c 'ip route replace default dev $interface'

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
systemctl enable --now e2e-default-route.service
`

// ensureDefaultRoute gives a node a default route when its network hands out none. K3s and RKE2 need
// one to exist, though not to lead anywhere: https://docs.k3s.io/installation/airgap. The kernel
// module steps reboot the nodes, so the route has to come back on its own.
func ensureDefaultRoute(ctx context.Context, f Fleet, n Node, iface string) error {
	_, err := incusCmd(ctx, "exec", f.instanceName(n), "--", "sh", "-c", defaultRouteScript, "sh", iface)
	return err
}

// memberName reads the location column, which says "none" on a daemon that is not clustered.
func memberName(out string) string {
	if member := strings.TrimSpace(out); member != "none" {
		return member
	}
	return ""
}

// bastionOf waits for the bastion to be ready and reads its address on both networks.
func bastionOf(ctx context.Context, f Fleet) (*Bastion, error) {
	if err := waitForCloudInit(ctx, f, Node{Name: bastionName}); err != nil {
		return nil, err
	}
	for {
		out, err := incusCmd(ctx, listArgs(f.Remote, f.Name+"-"+bastionName, "4")...)
		if err != nil {
			return nil, err
		}
		addrs := addressesByInterface(out)
		if addrs[bastionPublic] != "" && addrs[bastionPrivate] != "" {
			return &Bastion{
				Address:        addrs[bastionPublic],
				PrivateAddress: addrs[bastionPrivate],
			}, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("%s has no IPv4 address on both networks", f.instanceName(Node{Name: bastionName}))
		case <-time.After(pollInterval):
		}
	}
}

// addressesByInterface reads every IPv4 address out of incus's address column.
func addressesByInterface(out string) map[string]string {
	addrs := map[string]string{}
	for _, m := range ipv4.FindAllStringSubmatch(out, -1) {
		addrs[m[2]] = m[1]
	}
	return addrs
}
