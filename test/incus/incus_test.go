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
	"regexp"
	"strings"
	"testing"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

// TestNodes covers the derivation the backend's fleet spec and join walk lean on: the names,
// their order, and that the Rocky workers come last -- the suite extends the last worker
// group with the join machine, and the node joining late is the one that has to come through
// the SELinux and fapolicyd branches on its own.
func TestNodes(t *testing.T) {
	nodes, err := Spec{
		Controllers:   1,
		Workers:       2,
		UbuntuWorkers: 1,
	}.Nodes()
	require.NoError(t, err)

	names := make([]string, 0, len(nodes))
	for _, n := range nodes {
		names = append(names, n.Name)
	}
	require.Equal(t, []string{"kc0", "uw0", "kw0", "kw1"}, names)

	require.Equal(t, apicluster.RoleController, nodes[0].Role)
	require.Equal(t, "rocky", nodes[0].OSID)
	require.Equal(t, "ubuntu", nodes[1].OSID)
	require.Equal(t, apicluster.RoleWorker, nodes[1].Role)
	require.Equal(t, "rocky", nodes[3].OSID)
}

func TestNormalizeRejects(t *testing.T) {
	tests := []struct {
		name string
		spec Spec
	}{
		{
			name: "no controller",
			spec: Spec{Workers: 2},
		},
		{
			name: "negative workers",
			spec: Spec{Controllers: 1, Workers: -1},
		},
		{
			name: "over the node cap",
			spec: Spec{Controllers: 1, Workers: maxNodes},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.spec.Normalize()
			require.Error(t, err)
		})
	}
}

// TestInventory covers the rendering the suite consumes: the leader as load balancer, the
// firewall-expansion sources, and each host reachable at its own real address, on the
// interface that address was reported on.
func TestInventory(t *testing.T) {
	f := Fleet{
		Name:    "cargoship-e2e",
		KeyPath: "/tmp/key",
		Nodes: []Node{
			{
				Name:      "kc0",
				OSID:      "rocky",
				Role:      apicluster.RoleController,
				Profile:   apicluster.RoleController,
				Address:   "10.158.0.10",
				Interface: "enp5s0",
			},
			{
				Name:      "uw0",
				OSID:      "ubuntu",
				Role:      apicluster.RoleWorker,
				Profile:   apicluster.RoleWorker,
				Address:   "10.158.0.11",
				Interface: "enp5s0",
			},
		},
	}

	inv := Inventory(f)
	require.Equal(t, "10.158.0.10", inv.Spec.Config.LoadBalancer)
	require.Equal(t, []string{"192.0.2.0/24", "198.51.100.10-198.51.100.12"}, inv.Spec.Config.Trust.Sources)
	require.Len(t, inv.Spec.Hosts, 2)

	worker := inv.Spec.Hosts[1]
	require.Equal(t, "uw0", worker.Hostname)
	require.Equal(t, "10.158.0.11", worker.PrivateAddress)
	require.Equal(t, "enp5s0", worker.PrivateInterface)
	require.Equal(t, apicluster.RoleWorker, worker.Role)
	require.Equal(t, "10.158.0.11", worker.ConnectionConfig.SSH.Address)
	require.Equal(t, "root", worker.ConnectionConfig.SSH.User)
	require.Equal(t, "/tmp/key", *worker.ConnectionConfig.SSH.KeyPath)
	for _, host := range inv.Spec.Hosts {
		require.Equal(t, []apicluster.HostPort{{Port: "6443", Protocol: "tcp"}}, host.Host.Ports)
	}
}

// TestInventoryBehindABastion holds every host to the jump host, and to the jump host's own user.
func TestInventoryBehindABastion(t *testing.T) {
	inv := Inventory(Fleet{
		KeyPath: "/tmp/key",
		Nodes: []Node{
			{
				Name:    "kc0",
				Address: "10.84.10.20",
			},
			{
				Name:    "uw0",
				Address: "10.84.10.21",
			},
		},
		Bastion: &Bastion{
			Address:        "10.3.10.130",
			PrivateAddress: "10.84.10.2",
		},
	})
	for _, host := range inv.Spec.Hosts {
		require.Equal(t, "root", host.ConnectionConfig.SSH.User)
		require.Equal(t, 22, host.ConnectionConfig.SSH.Port)
		require.NotNil(t, host.ConnectionConfig.SSH.Bastion)
		require.Equal(t, "10.3.10.130", host.ConnectionConfig.SSH.Bastion.Address)
		require.Equal(t, bastionUser, host.ConnectionConfig.SSH.Bastion.User)
	}

	data, err := renderUserData("bastion", seedView{Name: bastionName, User: bastionUser, PublicKey: "ssh-ed25519 AAAA test"})
	require.NoError(t, err)
	require.Contains(t, data, "name: "+bastionUser)
	require.Contains(t, data, "ssh-ed25519 AAAA test")
}

// TestMemberName covers the location column on a cluster and on a daemon of its own.
func TestMemberName(t *testing.T) {
	require.Equal(t, "jupiter-01", memberName("jupiter-01\n"))
	require.Empty(t, memberName("none\n"))
}

// TestAddressesByInterface covers a guest on two networks, which incus quotes over two lines.
func TestAddressesByInterface(t *testing.T) {
	require.Equal(t, map[string]string{
		"eth0": "10.3.10.130",
		"eth1": "10.84.10.2",
	}, addressesByInterface("\"10.84.10.2 (eth1)\n10.3.10.130 (eth0)\"\n"))
}

// TestUserData covers the seeding decisions: the key authorized for root, the services the
// gated phases need running, and -- on Ubuntu -- SSH allowed before ufw comes up, because
// enabling a default-deny firewall first locks the node out before the key is ever used.
func TestUserData(t *testing.T) {
	rocky, err := userData(Node{Name: "kc0", OSID: "rocky"}, "ssh-ed25519 AAAA test", false)
	require.NoError(t, err)
	require.Contains(t, rocky, "ssh-ed25519 AAAA test")
	require.Contains(t, rocky, "hostname: kc0")
	require.Contains(t, rocky, "fapolicyd")
	require.Contains(t, rocky, "firewalld")
	require.Contains(t, rocky, "python3-dnf-plugin-versionlock")
	require.Contains(t, rocky, "container-selinux", "phase 21 installs it by name")

	ubuntu, err := userData(Node{Name: "uw0", OSID: "ubuntu"}, "ssh-ed25519 AAAA test", false)
	require.NoError(t, err)
	require.Contains(t, ubuntu, "ssh-ed25519 AAAA test")
	for _, data := range []string{rocky, ubuntu} {
		require.Contains(t, data, "openssh-server")
		require.Contains(t, data, "iptables")
		require.NotContains(t, data, "6443", "opening it is the firewall phase's work, from the inventory")
		require.NotContains(t, data, "ssh_pwauth", "it displaces the packaged sshd_config")
	}
	require.Contains(t, rocky, "/etc/ssh/sshd_config.rpmnew")
	allow := strings.Index(ubuntu, `[ufw, allow, "22/tcp"]`)
	enable := strings.Index(ubuntu, "[ufw, --force, enable]")
	require.GreaterOrEqual(t, allow, 0)
	require.Greater(t, enable, allow, "ufw must allow SSH before it is enabled")
}

// TestContainerUserData holds a container to what it can run: no fapolicyd or firewall, and the
// iptables the CNI needs, which no RPM brings in.
func TestContainerUserData(t *testing.T) {
	for _, osID := range []string{"rocky", "ubuntu"} {
		data, err := userData(Node{Name: "n0", OSID: osID}, "ssh-ed25519 AAAA test", true)
		require.NoError(t, err)
		require.Contains(t, data, "ssh-ed25519 AAAA test")
		require.Contains(t, data, "openssh-server")
		require.Contains(t, data, "iptables")
		for _, absent := range []string{"fapolicyd", "firewalld", "ufw", "semodule", "ssh_pwauth"} {
			require.NotContains(t, data, absent, osID)
		}
	}
}

func TestStorageArgs(t *testing.T) {
	require.Empty(t, Spec{}.storageArgs(), "an unset pool leaves the default profile's alone")
	require.Equal(t, []string{"-d", "root,pool=local"}, Spec{StoragePool: "local"}.storageArgs())
}

func TestBooted(t *testing.T) {
	require.True(t, booted("running\n"))
	require.True(t, booted("degraded\n"))
	require.False(t, booted("starting\n"))
	require.False(t, booted(""))
}

// TestInstanceName covers the remote qualification every CLI call goes through.
func TestInstanceName(t *testing.T) {
	n := Node{Name: "kc0"}
	require.Equal(t, "cargoship-e2e-kc0", Fleet{Name: "cargoship-e2e"}.instanceName(n))
	require.Equal(t, "lab:cargoship-e2e-kc0", Fleet{Name: "cargoship-e2e", Remote: "lab"}.instanceName(n))
}

// TestListArgs holds the remote apart from the name filter, which list silently matches nothing without.
func TestListArgs(t *testing.T) {
	require.Equal(t, []string{"list", "lab:", "^cargoship-e2e-kc0$", "-f", "csv", "-c", "4"}, listArgs("lab", "cargoship-e2e-kc0", "4"))
	require.Equal(t, []string{"list", "^cargoship-e2e-kc0$", "-f", "csv", "-c", "n"}, listArgs("", "cargoship-e2e-kc0", "n"))
}

// TestInstancesOf holds a fleet to its own instances, since teardown deletes everything it matches.
func TestInstancesOf(t *testing.T) {
	own := regexp.MustCompile("^" + instancesOf("cargoship-e2e") + "$")
	for _, name := range []string{"cargoship-e2e-kc0", "cargoship-e2e-kw12", "cargoship-e2e-uw0", "cargoship-e2e-bastion"} {
		require.True(t, own.MatchString(name), name)
	}
	for _, name := range []string{"cargoship-e2e-quorum-kc0", "cargoship-e2e-bastion-bastion", "cargoship-e2e-kc0-kc0", "cargoship-e2e-other"} {
		require.False(t, own.MatchString(name), name)
	}
}

// TestSpansMembers decides whether the nodes are held to the bastion's cluster member.
func TestSpansMembers(t *testing.T) {
	for network, want := range map[string]bool{
		`{"type": "bridge"}`:   false,
		`{"type": "ovn"}`:      true,
		`{"type": "physical"}`: true,
	} {
		got, err := spansMembers(network)
		require.NoError(t, err)
		require.Equal(t, want, got, network)
	}
	_, err := spansMembers("")
	require.Error(t, err)
}

// TestStateDirPerFleet keeps one fleet's bring-up from clearing the SSH key of another.
func TestStateDirPerFleet(t *testing.T) {
	a, err := Spec{Fleet: "a", Controllers: 1}.Normalize()
	require.NoError(t, err)
	b, err := Spec{Fleet: "b", Controllers: 1}.Normalize()
	require.NoError(t, err)
	require.NotEqual(t, a.StateDir, b.StateDir)
}

// TestIPv4 covers reading both halves of the address column.
func TestIPv4(t *testing.T) {
	require.Equal(t, []string{"10.3.10.52", "enp5s0"}, ipv4.FindStringSubmatch("10.3.10.52 (enp5s0)\n")[1:])
	require.Nil(t, ipv4.FindStringSubmatch("\n"))
}

// TestCloudInitWaitingOn tells a guest agent that is not answering from a cloud-init that is
// still running, which a wait that timed out has to report differently.
func TestCloudInitWaitingOn(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{
			name: "no output, the exec never reached the guest",
			out:  "",
			want: agentNotAnswering,
		},
		{
			name: "cloud-init answered that it is running",
			out:  "status: running\n",
			want: "cloud-init is still running",
		},
		{
			name: "cloud-init answered with extra lines",
			out:  "\nstatus: running\nextended_status: running\n",
			want: "cloud-init is still running",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cloudInitWaitingOn(tc.out); got != tc.want {
				t.Errorf("cloudInitWaitingOn(%q) = %q, want %q", tc.out, got, tc.want)
			}
		})
	}
}
