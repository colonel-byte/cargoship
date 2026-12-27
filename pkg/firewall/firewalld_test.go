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

package firewall

import (
	"context"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/k0sproject/rig/v2/remotefs"
	"github.com/stretchr/testify/require"
)

func TestFirewalldZoneCmd(t *testing.T) {
	tests := []struct {
		name string
		rule cluster.FirewallRule
		want string
	}{
		{
			name: "port only becomes add-port",
			rule: cluster.FirewallRule{Action: "allow", Port: "6443", Protocol: "tcp"},
			want: "firewall-cmd --permanent --zone=public --add-port=6443/tcp",
		},
		{
			name: "port range keeps firewalld's dash form",
			rule: cluster.FirewallRule{Action: "allow", Port: "30000-32767", Protocol: "tcp"},
			want: "firewall-cmd --permanent --zone=public --add-port=30000-32767/tcp",
		},
		{
			name: "a source becomes a rich rule",
			rule: cluster.FirewallRule{Action: "allow", Source: "10.0.0.0/8", Port: "9100", Protocol: "tcp"},
			want: `firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source address="10.0.0.0/8" port port="9100" protocol="tcp" accept'`,
		},
		{
			name: "protocol without a port",
			rule: cluster.FirewallRule{Action: "allow", Source: "10.0.0.0/8", Protocol: "sctp"},
			want: `firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source address="10.0.0.0/8" protocol value="sctp" accept'`,
		},
		{
			name: "an ipv6 address picks the ipv6 family",
			rule: cluster.FirewallRule{Action: "deny", Source: "fd00::/8"},
			want: `firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv6" source address="fd00::/8" drop'`,
		},
		{
			name: "an out rule matches on the destination",
			rule: cluster.FirewallRule{
				Action: "reject", Direction: "out", Destination: "10.43.0.10", Port: "53", Protocol: "udp",
			},
			want: `firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" destination address="10.43.0.10" port port="53" protocol="udp" reject'`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := firewalldZoneCmd(tt.rule)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}

	t.Run("no match at all", func(t *testing.T) {
		_, err := firewalldZoneCmd(cluster.FirewallRule{Action: "allow"})
		require.ErrorContains(t, err, "needs a source, destination, or port")
	})

	t.Run("a bare port cannot be denied", func(t *testing.T) {
		_, err := firewalldZoneCmd(cluster.FirewallRule{Action: "deny", Port: "80", Protocol: "tcp"})
		require.ErrorContains(t, err, "can only allow a port")
	})

	t.Run("unknown action", func(t *testing.T) {
		_, err := firewalldZoneCmd(cluster.FirewallRule{Action: "drop", Port: "80", Protocol: "tcp"})
		require.ErrorContains(t, err, "unknown firewall action")
	})
}

// fakeFirewalldHost is a host's filesystem and connection, recording what is done to it in order.
type fakeFirewalldHost struct {
	remotefs.FS
	files     map[string]string
	performed []string
}

func (f *fakeFirewalldHost) FileExist(path string) bool {
	_, ok := f.files[path]
	return ok
}

func (f *fakeFirewalldHost) ReadFile(path string) ([]byte, error) {
	return []byte(f.files[path]), nil
}

func (f *fakeFirewalldHost) WriteFile(path string, data []byte, _ fs.FileMode) error {
	f.files[path] = string(data)
	f.performed = append(f.performed, "write "+path)
	return nil
}

func (f *fakeFirewalldHost) Remove(path string) error {
	delete(f.files, path)
	f.performed = append(f.performed, "delete "+path)
	return nil
}

func (f *fakeFirewalldHost) String() string                { return "kc0" }
func (f *fakeFirewalldHost) Protocol() string              { return "fake" }
func (f *fakeFirewalldHost) ProtocolName() string          { return "fake" }
func (f *fakeFirewalldHost) IPAddress() string             { return "10.0.0.1" }
func (f *fakeFirewalldHost) IsConnected() bool             { return true }
func (f *fakeFirewalldHost) IsWindows() bool               { return false }
func (f *fakeFirewalldHost) Connect(context.Context) error { return nil }
func (f *fakeFirewalldHost) Disconnect()                   {}
func (f *fakeFirewalldHost) Wait() error                   { return nil }

func (f *fakeFirewalldHost) StartProcess(_ context.Context, cmd string, _ io.Reader, _, _ io.Writer) (protocol.Waiter, error) {
	if _, arg, ok := strings.Cut(cmd, "--zone=public "); ok {
		f.performed = append(f.performed, strings.TrimSuffix(arg, "'"))
	} else if strings.Contains(cmd, "firewall-cmd --reload") {
		f.performed = append(f.performed, "reload")
	}
	return f, nil
}

func TestFirewalldPortsFollowThePlan(t *testing.T) {
	fake := &fakeFirewalldHost{files: map[string]string{}}
	client, err := rig.NewClient(
		rig.WithConnection(fake),
		rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
	)
	require.NoError(t, err)
	h := &cluster.Host{}
	h.Client = client
	h.SetFS(fake)
	apply := func(ports ...cluster.HostPort) []string {
		fake.performed = nil
		require.NoError(t, (&Firewalld{}).applyPorts(h, Plan{Ports: ports}))
		return fake.performed
	}

	require.Empty(t, apply(), "a node cargoship never opened a port on")

	require.Equal(t, []string{
		"write " + firewalldPortServicePath,
		"reload",
		"--add-service=" + firewalldPortService,
	}, apply(cluster.HostPort{Port: "6443", Protocol: "tcp"}, cluster.HostPort{Port: "9345", Protocol: "tcp"}))
	require.Contains(t, fake.files[firewalldPortServicePath], "9345")
	apply(cluster.HostPort{Port: "6443", Protocol: "tcp"})
	require.Contains(t, fake.files[firewalldPortServicePath], "6443")
	require.NotContains(t, fake.files[firewalldPortServicePath], "9345", "a dropped port outlived the rewrite")

	require.Equal(t, []string{
		"--remove-service=" + firewalldPortService,
		"delete " + firewalldPortServicePath,
	}, apply())
	require.Empty(t, apply(), "a second run found something to remove")
}

func TestFirewalldPolicy(t *testing.T) {
	got, err := firewalldPolicy(cluster.FirewallRule{
		Name: "ingress-http", Action: "allow", Direction: "forward",
		Ingress: "public", Egress: "trusted", Port: "80", Protocol: "tcp",
	})
	require.NoError(t, err)
	require.Equal(t, "ACCEPT", got.Target)
	require.Equal(t, "public", got.Ingress.Name)
	require.Equal(t, "trusted", got.Egress.Name)
	require.Equal(t, []cluster.FirewallPort{{Port: "80", Protocol: "tcp"}}, got.Ports)
	require.Equal(t, firewalldPolicyShort, got.Short)

	t.Run("no port means no port element", func(t *testing.T) {
		got, err := firewalldPolicy(cluster.FirewallRule{
			Action: "reject", Direction: "forward", Ingress: "public", Egress: "trusted",
		})
		require.NoError(t, err)
		require.Equal(t, "REJECT", got.Target)
		require.Empty(t, got.Ports)
	})
}

func TestFirewalldTarget(t *testing.T) {
	for action, want := range map[string]string{"allow": "ACCEPT", "deny": "DROP", "reject": "REJECT"} {
		got, err := firewalldTarget(action)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}

	_, err := firewalldTarget("continue")
	require.Error(t, err)
}

func TestPlanIsEmpty(t *testing.T) {
	require.True(t, Plan{}.IsEmpty())
	require.False(t, Plan{NodeAddresses: []string{"10.0.0.1"}}.IsEmpty())
	require.False(t, Plan{TrustedCIDRs: []string{"10.123.0.0/16"}}.IsEmpty())
	require.False(t, Plan{TrustedInterfaces: []string{"cilium_host"}}.IsEmpty())
	require.False(t, Plan{Ports: []cluster.HostPort{{Port: "80", Protocol: "tcp"}}}.IsEmpty())
	require.False(t, Plan{Policies: map[string]cluster.FirewallPolicyConfig{"p": {}}}.IsEmpty())
}

func TestSortedKeys(t *testing.T) {
	got := sortedKeys(map[string]int{"c": 1, "a": 2, "b": 3})
	require.Equal(t, []string{"a", "b", "c"}, got)
}

func TestBackendsOrder(t *testing.T) {
	got := Backends()
	require.Len(t, got, 3)
	require.Equal(t, FirewalldService, got[0].Name())
	require.Equal(t, UFWService, got[1].Name())
	require.Equal(t, NftablesService, got[2].Name())
}

func TestDetectWithoutAConfigurer(t *testing.T) {
	ctx := context.Background()
	require.False(t, (&Firewalld{}).Detect(ctx, &cluster.Host{}))
	require.False(t, (&UFW{}).Detect(ctx, &cluster.Host{}))
	require.False(t, (&Nftables{}).Detect(ctx, &cluster.Host{}))
	require.Nil(t, Select(ctx, &cluster.Host{}).Backend)
	require.Nil(t, Select(ctx, &cluster.Host{}).Skipped)
}

func TestInstalledWithoutAConfigurer(t *testing.T) {
	ctx := context.Background()
	require.False(t, (&Firewalld{}).Installed(ctx, &cluster.Host{}))
	require.False(t, (&UFW{}).Installed(ctx, &cluster.Host{}))
	require.False(t, (&Nftables{}).Installed(ctx, &cluster.Host{}))
}

func TestPreferredFirewallWithoutAConfigurer(t *testing.T) {
	require.Empty(t, preferredFirewall(nil))
	require.Empty(t, preferredFirewall(&cluster.Host{}))
}
