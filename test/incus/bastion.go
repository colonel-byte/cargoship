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
func launchBastion(ctx context.Context, spec Spec, f Fleet, publicKey string) error {
	data, err := renderUserData("bastion", seedView{
		Name:      bastionName,
		User:      bastionUser,
		PublicKey: publicKey,
	})
	if err != nil {
		return err
	}
	name := f.instanceName(Node{Name: bastionName})
	for _, args := range [][]string{
		{
			"create", bastionImage, name,
			"-c", "cloud-init.user-data=" + data,
			"-c", "cloud-init.network-config=" + bastionNetworkConfig,
		},
		{"config", "device", "add", name, bastionPrivate, "nic", "name=" + bastionPrivate, "network=" + spec.PrivateNetwork},
		{"start", name},
	} {
		if _, err := incusCmd(ctx, args...); err != nil {
			return err
		}
	}
	return nil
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
