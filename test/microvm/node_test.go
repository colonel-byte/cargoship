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

package microvm

import (
	"strings"
	"testing"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

func TestSpecNormalizeDefaultsAndRejections(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		spec    Spec
		wantErr string
		want    Spec
	}{
		{
			name: "defaults fill in around a controller count",
			spec: Spec{
				Controllers: 1,
			},
			want: Spec{
				Fleet:       "dev",
				Controllers: 1,
				Workers:     0,
				Infra:       0,
				MemoryMiB:   4096,
				CPUs:        2,
				DiskSize:    "20G",
				Distro:      "k3s",
			},
		},
		{
			name: "explicit values are left alone",
			spec: Spec{
				Fleet:       "probe",
				Controllers: 3,
				Workers:     2,
				Infra:       1,
				MemoryMiB:   2048,
				CPUs:        4,
				DiskSize:    "40G",
				Distro:      "rke2",
			},
			want: Spec{
				Fleet:       "probe",
				Controllers: 3,
				Workers:     2,
				Infra:       1,
				MemoryMiB:   2048,
				CPUs:        4,
				DiskSize:    "40G",
				Distro:      "rke2",
			},
		},
		{
			name: "no controller",
			spec: Spec{
				Controllers: 0,
			},
			wantErr: "at least one controller",
		},
		{
			name: "negative workers",
			spec: Spec{
				Controllers: 1,
				Workers:     -1,
			},
			wantErr: "cannot have -1 workers",
		},
		{
			name: "past the node cap",
			spec: Spec{
				Controllers: 1,
				Workers:     maxNodes,
			},
			wantErr: "exceeds the 32 node limit",
		},
		{
			name: "infra nodes count toward the cap",
			spec: Spec{
				Controllers: 1,
				Workers:     16,
				Infra:       16,
			},
			wantErr: "exceeds the 32 node limit",
		},
		{
			name: "negative infra",
			spec: Spec{
				Controllers: 1,
				Infra:       -1,
			},
			wantErr: "cannot have -1 infra nodes",
		},
		{
			name: "upstream is accepted",
			spec: Spec{
				Controllers: 1,
				Distro:      "upstream",
			},
			want: Spec{
				Fleet:       "dev",
				Controllers: 1,
				Distro:      "upstream",
				MemoryMiB:   4096,
				CPUs:        2,
				DiskSize:    "20G",
			},
		},
		{
			name: "unknown distro",
			spec: Spec{
				Controllers: 1,
				Distro:      "openshift",
			},
			wantErr: "must be k3s, rke2, upstream or k0s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.spec.Normalize()
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

// TestSpecNodesNamesAndRoles pins the names, because they are not free to change: the e2e
// suite maps a hostname prefix onto a role, and the same two prefixes have to claim a fleet
// node and a bootloose machine.
func TestSpecNodesNamesAndRoles(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:       "dev",
		Controllers: 2,
		Workers:     3,
	}.Nodes()
	require.NoError(t, err)

	var gotNames []string
	for _, n := range nodes {
		gotNames = append(gotNames, n.Name)
	}
	require.Equal(t, []string{"kc0", "kc1", "kw0", "kw1", "kw2"}, gotNames,
		"controllers come first so that index 1 is the leader")

	for i, n := range nodes {
		require.Equal(t, i+1, n.Index, "indexes are 1-based and run across both roles")
		if strings.HasPrefix(n.Name, controllerPrefix) {
			require.Equal(t, apicluster.RoleController, n.Role)
		} else {
			require.Equal(t, apicluster.RoleWorker, n.Role)
		}
	}
}

// TestSpecNodesDerivationIsUnique is the property every other command depends on: nothing
// per-node is stored, so Down, List and SSH recompute what Up used. Two nodes colliding on a
// port, an address or a MAC would make a fleet that half works.
func TestSpecNodesDerivationIsUnique(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:       "dev",
		Controllers: 3,
		Workers:     5,
		Infra:       3,
	}.Nodes()
	require.NoError(t, err)

	ports := map[int]string{}
	addrs := map[string]string{}
	macs := map[string]string{}
	for _, n := range nodes {
		require.NotContains(t, ports, n.SSHPort, "ssh port reused")
		ports[n.SSHPort] = n.Name
		require.NotContains(t, addrs, n.PrivateAddress, "private address reused")
		addrs[n.PrivateAddress] = n.Name

		for _, mac := range []string{n.MgmtMAC, n.LANMAC} {
			require.NotContains(t, macs, mac, "mac reused")
			macs[mac] = n.Name
		}

		for _, f := range n.HostFwd {
			require.NotContains(t, ports, f.HostPort, "forward collides with an ssh port")
			ports[f.HostPort] = n.Name
		}
	}
}

// TestSpecNodesSeparatesFleets covers running two fleets side by side, which only works if
// nothing about one is derivable from the node index alone.
func TestSpecNodesSeparatesFleets(t *testing.T) {
	t.Parallel()

	one, err := Spec{
		Fleet:       "dev",
		Controllers: 1,
		Workers:     1,
	}.Nodes()
	require.NoError(t, err)

	two, err := Spec{
		Fleet:       "other",
		Controllers: 1,
		Workers:     1,
	}.Nodes()
	require.NoError(t, err)

	require.NotEqual(t, fleetID("dev"), fleetID("other"), "the fixture relies on these differing")

	for i := range one {
		require.NotEqual(t, one[i].SSHPort, two[i].SSHPort)
		require.NotEqual(t, one[i].PrivateAddress, two[i].PrivateAddress)
		require.NotEqual(t, one[i].MgmtMAC, two[i].MgmtMAC)
		require.NotEqual(t, one[i].LANMAC, two[i].LANMAC)
	}
	require.NotEqual(t, mcastFor(fleetID("dev")), mcastFor(fleetID("other")),
		"two fleets sharing a multicast group would share a broadcast domain")
}

// TestLeaderForwards covers the one place the engine choice reaches the command line: rke2
// serves its join endpoint on a port of its own, and k3s does not.
func TestLeaderForwards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		distro         string
		wantGuestPorts []int
	}{
		{
			name:           "k3s multiplexes onto the api port",
			distro:         "k3s",
			wantGuestPorts: []int{6443},
		},
		{
			name:           "rke2 adds its join endpoint",
			distro:         "rke2",
			wantGuestPorts: []int{6443, 9345},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			nodes, err := Spec{
				Fleet:       "dev",
				Controllers: 2,
				Workers:     1,
				Distro:      tt.distro,
			}.Nodes()
			require.NoError(t, err)

			var got []int
			for _, f := range nodes[0].HostFwd {
				got = append(got, f.GuestPort)
			}
			require.Equal(t, tt.wantGuestPorts, got)

			for _, n := range nodes[1:] {
				require.Empty(t, n.HostFwd, "only the leader forwards engine ports")
			}
		})
	}
}

// TestSpecNodesInfraGroup covers what an infra node is. The engine has no infra role, so these
// join as workers and are distinguished by their profile -- which is what phase 81 turns into
// a node-role label, and the only way that phase is tested against a profile that is not
// simply a restatement of the role.
func TestSpecNodesInfraGroup(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:       "dev",
		Controllers: 1,
		Workers:     2,
		Infra:       3,
	}.Nodes()
	require.NoError(t, err)

	var gotNames []string
	for _, n := range nodes {
		gotNames = append(gotNames, n.Name)
	}
	require.Equal(t, []string{"kc0", "kw0", "kw1", "ki0", "ki1", "ki2"}, gotNames,
		"infra comes last so that adding it does not renumber the workers ahead of it")

	for _, n := range nodes {
		switch {
		case strings.HasPrefix(n.Name, infraPrefix):
			require.Equal(t, apicluster.RoleWorker, n.Role, "the engine has no infra role")
			require.Equal(t, infraProfile, n.Profile)
		case strings.HasPrefix(n.Name, controllerPrefix):
			require.Equal(t, apicluster.RoleController, n.Role)
			require.Equal(t, apicluster.RoleController, n.Profile)
		default:
			require.Equal(t, apicluster.RoleWorker, n.Role)
			require.Equal(t, apicluster.RoleWorker, n.Profile)
		}
	}
}

// TestPrefixesPartitionTheNames is what lets every match on these prefixes ignore order: no
// prefix is a prefix of another, so exactly one of the three claims any given name.
func TestPrefixesPartitionTheNames(t *testing.T) {
	t.Parallel()

	prefixes := []string{controllerPrefix, workerPrefix, infraPrefix}
	for i, a := range prefixes {
		for j, b := range prefixes {
			if i == j {
				continue
			}
			require.Falsef(t, strings.HasPrefix(a, b),
				"%q starts with %q, so a match on these would depend on test order", a, b)
		}
	}
}

// TestSpecNodesWithoutInfraIsUnchanged covers the numbering promise: a fleet asked for no
// infra nodes is addressed exactly as it was before the group existed, so an inventory written
// by an older bring-up still describes the same hosts.
func TestSpecNodesWithoutInfraIsUnchanged(t *testing.T) {
	t.Parallel()

	plain, err := Spec{
		Fleet:       "dev",
		Controllers: 1,
		Workers:     2,
	}.Nodes()
	require.NoError(t, err)

	withInfra, err := Spec{
		Fleet:       "dev",
		Controllers: 1,
		Workers:     2,
		Infra:       2,
	}.Nodes()
	require.NoError(t, err)

	require.Equal(t, plain, withInfra[:len(plain)])
}

// TestSpecNodesMixedFleet covers the opt-in second guest. A Rocky-only fleet is what every
// caller gets without asking; Ubuntu nodes are how the branches a single-distribution fleet
// cannot reach -- the APT upload phase, the ufw backend, and the SELinux and fapolicyd gates
// correctly doing nothing -- get exercised against a real kernel.
func TestSpecNodesMixedFleet(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:             "dev",
		Controllers:       1,
		Workers:           1,
		UbuntuControllers: 1,
		UbuntuWorkers:     2,
		Infra:             1,
	}.Nodes()
	require.NoError(t, err)

	var gotNames []string
	for _, n := range nodes {
		gotNames = append(gotNames, n.Name)
	}
	require.Equal(t, []string{"kc0", "uc0", "kw0", "uw0", "uw1", "ki0"}, gotNames,
		"controllers first, Rocky before Ubuntu so the leader can run either engine, infra last")

	byName := map[string]Node{}
	for _, n := range nodes {
		byName[n.Name] = n
	}
	require.Equal(t, "rocky", byName["kc0"].Image)
	require.Equal(t, "rocky", byName["ki0"].Image)
	require.Equal(t, "ubuntu", byName["uc0"].Image)
	require.Equal(t, "ubuntu", byName["uw1"].Image)
	require.Equal(t, "ubuntu", byName["uw1"].OSID,
		"phase 09 resolves a Configurer from the os-release ID, which is what the family routing reads")

	require.NotEmpty(t, byName["kc0"].HostFwd, "the leader is the first Rocky controller")
	require.Empty(t, byName["uc0"].HostFwd, "an Ubuntu controller is not the leader when a Rocky one exists")
}

// TestSpecNodesDefaultsToRockyOnly is the opt-in half of that: a spec that asks for no Ubuntu
// nodes is numbered and imaged exactly as it was before the second guest existed.
func TestSpecNodesDefaultsToRockyOnly(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:       "dev",
		Controllers: 1,
		Workers:     2,
	}.Nodes()
	require.NoError(t, err)

	require.Len(t, nodes, 3)
	for _, n := range nodes {
		require.Equal(t, "rocky", n.Image, "%s should run the default guest", n.Name)
		require.Equal(t, "rocky", n.OSID)
	}
}

// TestSpecNormalizeAcceptsAnUbuntuOnlyControlPlane covers a fleet with no Rocky controller at
// all, which is legitimate for k3s -- it installs from a binary and runs on either guest.
func TestSpecNormalizeAcceptsAnUbuntuOnlyControlPlane(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:             "dev",
		Controllers:       0,
		UbuntuControllers: 1,
		UbuntuWorkers:     1,
	}.Nodes()
	require.NoError(t, err)

	require.Equal(t, "uc0", nodes[0].Name)
	require.NotEmpty(t, nodes[0].HostFwd, "the only controller is the leader")

	_, err = Spec{Fleet: "dev"}.Nodes()
	require.ErrorContains(t, err, "at least one controller",
		"a fleet with neither kind of controller is still refused")
}

// TestSpecNodesRocky9Workers covers the opt-in previous major: the same os-release ID as the
// default guest on another image, so a walk reaches a second Enterprise Linux release.
func TestSpecNodesRocky9Workers(t *testing.T) {
	t.Parallel()

	nodes, err := Spec{
		Fleet:         "dev",
		Controllers:   1,
		Workers:       1,
		Rocky9Workers: 1,
		Infra:         1,
	}.Nodes()
	require.NoError(t, err)

	byName := map[string]Node{}
	var gotNames []string
	for _, n := range nodes {
		gotNames = append(gotNames, n.Name)
		byName[n.Name] = n
	}
	require.Equal(t, []string{"kc0", "kw0", "r9w0", "ki0"}, gotNames, "infra stays last, so nothing ahead of it is renumbered")
	require.Equal(t, "rocky9", byName["r9w0"].Image)
	require.Equal(t, "rocky", byName["r9w0"].OSID, "both majors report the same ID; only VERSION_ID tells them apart")
	require.Equal(t, "rocky", byName["kw0"].Image)

	_, err = Spec{
		Controllers:   1,
		Rocky9Workers: -1,
	}.Normalize()
	require.ErrorContains(t, err, "Rocky 9 workers")
}

// TestEveryImageIsPinnedAndVerifiable pins the shape of the image registry rather than the
// values: a guest with no digest cannot be verified, and one whose id does not match its key
// cannot be asked for by name.
func TestEveryImageIsPinnedAndVerifiable(t *testing.T) {
	t.Parallel()

	require.Equal(t, []string{"rocky", "rocky9", "ubuntu"}, ImageIDs())
	require.Contains(t, images, DefaultImageID)

	for id, img := range images {
		require.Equal(t, id, img.id, "the registry key and the image id have to agree")
		require.Len(t, img.sha256, 64, "%s has no sha256 digest", id)
		require.Contains(t, img.url, img.file, "%s's url does not name its file", id)
		require.NotEmpty(t, img.osID, "%s names no os-release ID", id)
		require.NotContains(t, img.url, "latest",
			"%s is pinned to a moving alias rather than a dated build", id)
	}
}
