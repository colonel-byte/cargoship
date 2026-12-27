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
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/k0sproject/dig"
	"github.com/stretchr/testify/require"
)

func k0sPackage(version string, engine dig.Mapping) distro.Distro {
	dis := distro.Distro{}
	dis.Spec.Type = DistroK0s
	dis.Spec.Version = version
	dis.Spec.Config.Engine = engine
	return dis
}

func k0sHost(role string) *cluster.Host {
	return &cluster.Host{
		Role:           role,
		PrivateAddress: "10.0.0.11",
		Metadata: cluster.HostMetadata{
			Hostname: "KC0",
		},
	}
}

func TestBuildK0sConfigFillsInTheInventory(t *testing.T) {
	run := cluster.RuntimeMeta{
		LoadBalancer:  "lb.example.com",
		ControllerTLS: []string{"lb.example.com", "", "kc0"},
	}
	dis := k0sPackage("v1.37.4+k0s.0", dig.Mapping{
		"config": dig.Mapping{
			"api":       dig.Mapping{"sans": []any{"api.example.com", "kc0"}},
			"network":   dig.Mapping{"provider": "calico"},
			"not-a-key": true,
		},
	})

	got := buildK0sConfig(context.Background(), k0sHost(cluster.RoleController), run, dis)
	spec := got.DigMapping("spec")

	require.Equal(t, "ClusterConfig", got["kind"])
	require.Equal(t, "10.0.0.11", spec.DigString("api", "address"))
	require.Equal(t, "lb.example.com", spec.DigString("api", "externalAddress"))
	require.Equal(t, []string{"api.example.com", "kc0", "lb.example.com"}, spec.Dig("api", "sans"))
	require.Equal(t, "10.0.0.11", spec.DigString("storage", "etcd", "peerAddress"))
	require.Equal(t, "calico", spec.DigString("network", "provider"))
	require.NotContains(t, spec, "not-a-key", "k0s refuses a config holding a key it does not know")
	require.Contains(t, dis.Spec.Config.Engine.DigMapping("config"), "not-a-key", "the package itself was modified")
}

func TestBuildK0sConfigKeepsWhatThePackageSet(t *testing.T) {
	dis := k0sPackage("v1.37.4+k0s.0", dig.Mapping{
		"config": dig.Mapping{
			"api":     dig.Mapping{"address": "192.0.2.1"},
			"storage": dig.Mapping{"type": "kine"},
			"network": dig.Mapping{
				"nodeLocalLoadBalancing": dig.Mapping{"enabled": true},
			},
		},
	})

	got := buildK0sConfig(context.Background(), k0sHost(cluster.RoleController), cluster.RuntimeMeta{LoadBalancer: "lb"}, dis)
	spec := got.DigMapping("spec")

	require.Equal(t, "192.0.2.1", spec.DigString("api", "address"))
	require.NotContains(t, spec.DigMapping("api"), "externalAddress", "k0s refuses it next to node-local load balancing")
	require.NotContains(t, spec.DigMapping("storage"), "etcd")
}

func TestK0sAuditAndPSSReachTheAPIServer(t *testing.T) {
	d := newK0s()
	dis := k0sPackage("v1.37.4+k0s.0", dig.Mapping{
		"audit":       dig.Mapping{"rules": []any{dig.Mapping{"level": "Metadata"}}},
		"podSecurity": dig.Mapping{"plugins": []any{}},
	})
	controller := k0sHost(cluster.RoleController)

	cfg := buildK0sConfig(context.Background(), controller, cluster.RuntimeMeta{}, dis)
	args := cfg.DigMapping("spec", "api", "extraArgs")
	files, err := d.DesiredFiles(context.Background(), controller, cluster.RuntimeMeta{}, dis)
	require.NoError(t, err)
	for _, flag := range []string{"audit-policy-file", "admission-control-config-file"} {
		path, ok := args[flag].(string)
		require.True(t, ok, flag)
		require.Contains(t, files, path)
		require.Equal(t, "0644", files[path].Mode, "the API server does not run as root")
	}

	files, err = d.DesiredFiles(context.Background(), k0sHost(cluster.RoleWorker), cluster.RuntimeMeta{}, dis)
	require.NoError(t, err)
	require.NotContains(t, files, k0sAuditFilePath)
}

func TestK0sRegistries(t *testing.T) {
	d := newK0s()
	run := cluster.RuntimeMeta{
		Registries: []cluster.Registries{
			{
				Name:           "docker.io",
				Authentication: cluster.RegistryAuth{Token: "abc"},
			},
		},
	}
	host := k0sHost(cluster.RoleWorker)

	files, err := d.DesiredFiles(context.Background(), host, run, k0sPackage("v1.36.8+k0s.0", nil))
	require.NoError(t, err)
	require.Contains(t, string(files[k0sRegistryDropIn].Content), `config_path = "/etc/k0s/containerd.d/certs.d"`)
	require.Contains(t, files, "/etc/k0s/containerd.d/certs.d/docker.io/hosts.toml")

	// The examples spell the build with a hyphen, which semver reads as a pre-release of 1.36.0.
	_, err = d.DesiredFiles(context.Background(), host, run, k0sPackage("1.36.0-k0s.0", nil))
	require.NoError(t, err)

	_, err = d.DesiredFiles(context.Background(), host, run, k0sPackage("v1.35.12+k0s.0", nil))
	require.ErrorIs(t, err, ErrK0sRegistriesNeedContainerd2)
}

// TestK0sConfigureEngineLeavesARunningNodeAlone matters because k0s reloads its containerd drop-ins on change.
func TestK0sConfigureEngineLeavesARunningNodeAlone(t *testing.T) {
	d := newK0s()
	run := cluster.RuntimeMeta{
		Registries: []cluster.Registries{
			{
				Name:           "docker.io",
				Authentication: cluster.RegistryAuth{Token: "abc"},
			},
		},
	}
	dis := k0sPackage("v1.37.4+k0s.0", nil)

	running := &fakeHost{serviceRunning: true}
	require.NoError(t, d.ConfigureEngine(context.Background(), running.attach(k0sHost(cluster.RoleController)), run, dis))
	require.NotContains(t, running.files, k0sRegistryDropIn)
	require.Contains(t, running.files, "/etc/k0s/k0s.yaml")

	fresh := &fakeHost{}
	require.NoError(t, d.ConfigureEngine(context.Background(), fresh.attach(k0sHost(cluster.RoleWorker)), run, dis))
	require.Contains(t, fresh.files, k0sRegistryDropIn)
	require.NotContains(t, fresh.files, "/etc/k0s/k0s.yaml", "a worker has no cluster config")
}

func TestK0sInstallCommand(t *testing.T) {
	leader := k0sHost(cluster.RoleController)
	leader.Metadata.IsLeader = true
	labelled := k0sHost(cluster.RoleWorker)
	labelled.Engine = cluster.HostEngine{
		NodeLabels: map[string]string{
			"b": "2",
			"a": "1",
		},
		NodeTaints: []string{"dedicated=gpu:NoSchedule"},
		ProviderID: "aws:///i-1",
	}

	tests := []struct {
		name   string
		host   *cluster.Host
		engine dig.Mapping
		want   string
	}{
		{
			name: "leader forms the cluster without a token",
			host: leader,
			want: `/usr/local/bin/k0s install controller --enable-worker --config=/etc/k0s/k0s.yaml --force '--kubelet-extra-args=--hostname-override=kc0 --node-ip=10.0.0.11'`,
		},
		{
			name: "another controller joins with a token",
			host: k0sHost(cluster.RoleController),
			want: `/usr/local/bin/k0s install controller --enable-worker --config=/etc/k0s/k0s.yaml --force --token-file=/etc/k0s/join-token '--kubelet-extra-args=--hostname-override=kc0 --node-ip=10.0.0.11'`,
		},
		{
			name: "worker carries its labels, taints and provider id",
			host: labelled,
			want: `/usr/local/bin/k0s install worker --force --token-file=/etc/k0s/join-token --labels=a=1,b=2 --taints=dedicated=gpu:NoSchedule '--kubelet-extra-args=--hostname-override=kc0 --node-ip=10.0.0.11 --provider-id=aws:///i-1'`,
		},
		{
			name: "dual stack leaves the addresses to k0s",
			host: k0sHost(cluster.RoleWorker),
			engine: dig.Mapping{
				"config": dig.Mapping{
					"network": dig.Mapping{
						"dualStack": dig.Mapping{"enabled": true},
					},
				},
			},
			want: `/usr/local/bin/k0s install worker --force --token-file=/etc/k0s/join-token --kubelet-extra-args=--hostname-override=kc0`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, newK0s().installCommand(tt.host, k0sPackage("v1.37.4+k0s.0", tt.engine)))
		})
	}
}

func TestK0sBootstrap(t *testing.T) {
	d := newK0s()
	require.ErrorIs(t, d.Bootstrap(context.Background(), k0sHost(cluster.RoleWorker), cluster.RuntimeMeta{}, distro.Distro{}), ErrNoLeader)

	joined := (&fakeHost{fileExist: map[string]bool{k0sKubeletConf: true}}).attach(&cluster.Host{})
	require.True(t, d.IsBootstrapped(joined))
	require.False(t, d.IsBootstrapped((&fakeHost{}).attach(&cluster.Host{})))
}

func TestK0sPreUninstallReset(t *testing.T) {
	d := newK0s()

	worker := &fakeHost{
		serviceRunning:      true,
		allowServiceChanges: true,
		fileExist: map[string]bool{
			"/usr/local/bin/k0s": true,
		},
	}
	err := d.PreUninstallReset(context.Background(), worker.attach(k0sHost(cluster.RoleWorker)))
	require.ErrorContains(t, err, "k0s reset")
	require.Equal(t, []string{"k0sworker"}, worker.stopped)

	neverInstalled := &fakeHost{}
	require.NoError(t, d.PreUninstallReset(context.Background(), neverInstalled.attach(k0sHost(cluster.RoleWorker))))
}

func TestK0sClusterCIDR(t *testing.T) {
	d := newK0s()
	require.Equal(t, []string{"10.96.0.0/12", "10.244.0.0/16"}, d.GetClusterCIDR(distro.Distro{}))
	require.Equal(t, []string{"10.96.0.0/12", "10.50.0.0/16", "fd00::/108"}, d.GetClusterCIDR(k0sPackage("", dig.Mapping{
		"config": dig.Mapping{
			"network": dig.Mapping{
				"podCIDR":   "10.50.0.0/16",
				"dualStack": dig.Mapping{"IPv6podCIDR": "", "IPv6serviceCIDR": "fd00::/108"},
			},
		},
	})))
}

func TestIsK0sEtcdMember(t *testing.T) {
	out := `{"members":{"kc0":"https://10.0.0.11:2380","kc1":"https://[fd00::12]:2380"}}`
	for address, want := range map[string]bool{
		"10.0.0.11": true,
		"fd00::12":  true,
		"10.0.0.1":  false,
		"":          false,
	} {
		got, err := isK0sEtcdMember(out, address)
		require.NoError(t, err)
		require.Equal(t, want, got, address)
	}
	_, err := isK0sEtcdMember("Error: etcd is down", "10.0.0.11")
	require.Error(t, err)
}

func TestK0sRemoveMember(t *testing.T) {
	d := newK0s()
	host := k0sHost(cluster.RoleController)

	kine := &fakeHost{}
	require.NoError(t, d.RemoveMember(context.Background(), kine.attach(&cluster.Host{}), host))

	// The data directory is a directory, which FileExist would call missing and skip.
	etcd := &fakeHost{
		files: map[string]string{
			k0sEtcdDir + "/member/snap/db": "",
		},
	}
	require.ErrorContains(t, d.RemoveMember(context.Background(), etcd.attach(&cluster.Host{}), host), "etcd member-list")
}
