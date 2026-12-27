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
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"log/slog"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/k0sproject/dig"
	rig "github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/log"
	"github.com/k0sproject/rig/v2/protocol"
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

// fakeShell is a connection that records the k0s and install commands run on a host and answers them.
type fakeShell struct {
	log.LoggerInjectable

	replies map[string]string
	fail    string
	ran     []string
	logged  bytes.Buffer
}

func (f *fakeShell) String() string                { return "fake" }
func (f *fakeShell) Protocol() string              { return "fake" }
func (f *fakeShell) ProtocolName() string          { return "fake" }
func (f *fakeShell) IPAddress() string             { return "10.0.0.1" }
func (f *fakeShell) IsConnected() bool             { return true }
func (f *fakeShell) IsWindows() bool               { return false }
func (f *fakeShell) Connect(context.Context) error { return nil }
func (f *fakeShell) Disconnect()                   {}
func (f *fakeShell) Wait() error                   { return nil }

func (f *fakeShell) StartProcess(_ context.Context, command string, _ io.Reader, stdout, _ io.Writer) (protocol.Waiter, error) {
	f.ran = append(f.ran, command)
	if f.fail != "" && strings.Contains(command, f.fail) {
		return nil, fmt.Errorf("fakeShell: %s", command)
	}
	for match, reply := range f.replies {
		if strings.Contains(command, match) {
			_, err := io.WriteString(stdout, reply)
			return f, err
		}
	}
	return f, nil
}

// connect gives h a shell to run commands through.
func (f *fakeShell) connect(t *testing.T, h *cluster.Host) *cluster.Host {
	t.Helper()
	client, err := rig.NewClient(
		rig.WithConnection(f),
		rig.WithLogger(slog.New(slog.NewTextHandler(&f.logged, &slog.HandlerOptions{Level: slog.LevelDebug}))),
		rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
	)
	require.NoError(t, err)
	h.Client = client
	return h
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
	shell := &fakeShell{}
	require.NoError(t, d.ConfigureEngine(context.Background(), shell.connect(t, running.attach(k0sHost(cluster.RoleController))), run, dis))
	require.Len(t, shell.ran, 1)
	require.Contains(t, shell.ran[0], "install -d -m 0755 /etc/k0s", "a strict umask would hide the API server's files from it")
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

func TestK0sBootstrapJoinsWithATokenForItsRole(t *testing.T) {
	const secret = "s3cret-join-token"
	for _, tc := range []struct {
		role    string
		service string
		install string
	}{
		{
			role:    cluster.RoleController,
			service: "k0scontroller",
			install: "install controller --enable-worker",
		},
		{
			role:    cluster.RoleWorker,
			service: "k0sworker",
			install: "install worker",
		},
	} {
		t.Run(tc.role, func(t *testing.T) {
			d := newK0s()
			leaderShell := &fakeShell{replies: map[string]string{"token create": secret}}
			run := cluster.RuntimeMeta{Leader: leaderShell.connect(t, (&fakeHost{}).attach(&cluster.Host{}))}

			fake, shell := &fakeHost{allowServiceChanges: true}, &fakeShell{}
			host := shell.connect(t, fake.attach(k0sHost(tc.role)))
			require.NoError(t, d.Bootstrap(context.Background(), host, run, distro.Distro{}))

			require.Contains(t, leaderShell.ran[0], "token create --role="+tc.role+" --expiry=1h")
			require.Equal(t, secret, fake.files[k0sJoinTokenFile])
			require.Equal(t, iofs.FileMode(0o600), fake.modes[k0sJoinTokenFile])
			require.Contains(t, shell.ran[0], tc.install)
			require.Contains(t, shell.ran[0], "--token-file="+k0sJoinTokenFile)
			require.Equal(t, []string{tc.service}, fake.enabled)
			require.Equal(t, []string{tc.service}, fake.restarted)

			require.Contains(t, leaderShell.logged.String(), "token create", "the log was not captured")
			require.NotContains(t, leaderShell.logged.String()+shell.logged.String(), secret)

			failed := &fakeHost{allowServiceChanges: true}
			broken := &fakeShell{fail: "k0s install"}
			require.ErrorContains(t, d.Bootstrap(context.Background(), broken.connect(t, failed.attach(k0sHost(tc.role))), run, distro.Distro{}), "k0s install")
			require.Empty(t, failed.restarted, "the service was started without its unit")
		})
	}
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

	lost := &fakeHost{statErr: errors.New("connection lost")}
	require.ErrorContains(t, d.RemoveMember(context.Background(), lost.attach(&cluster.Host{}), host), "connection lost")

	// The data directory is a directory, which FileExist would call missing and skip.
	etcd := &fakeHost{
		files: map[string]string{
			k0sEtcdDir + "/member/snap/db": "",
		},
	}
	require.ErrorContains(t, d.RemoveMember(context.Background(), etcd.attach(&cluster.Host{}), host), "etcd member-list")

	shell := &fakeShell{replies: map[string]string{"member-list": `{"members":{"kc0":"https://10.0.0.11:2380"}}`}}
	leader := shell.connect(t, etcd.attach(&cluster.Host{}))
	require.NoError(t, d.RemoveMember(context.Background(), leader, host))
	require.Contains(t, shell.ran[len(shell.ran)-1], "etcd leave --peer-address=10.0.0.11")

	shell.ran = nil
	host.PrivateAddress = "10.0.0.99"
	require.NoError(t, d.RemoveMember(context.Background(), leader, host))
	require.Len(t, shell.ran, 1, "a host that is not a member was asked to leave")
}
