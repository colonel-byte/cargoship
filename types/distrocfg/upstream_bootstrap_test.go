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
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
)

func TestParseJoinCommand(t *testing.T) {
	tests := []struct {
		name      string
		out       string
		wantToken string
		wantHash  string
		wantErr   bool
	}{
		{
			name: "line continuation, as kubeadm init prints it",
			out: `Your Kubernetes control-plane has initialized successfully!

kubeadm join 10.0.0.1:6443 --token abcdef.0123456789abcdef \
	--discovery-token-ca-cert-hash sha256:deadbeef00112233445566778899aabbccddeeff00112233445566778899aa
`,
			wantToken: "abcdef.0123456789abcdef",
			wantHash:  "sha256:deadbeef00112233445566778899aabbccddeeff00112233445566778899aa",
		},
		{
			name:      "one line, as token create --print-join-command prints it",
			out:       "kubeadm join 10.0.0.1:6443 --token abcdef.0123456789abcdef --discovery-token-ca-cert-hash sha256:abc \n",
			wantToken: "abcdef.0123456789abcdef",
			wantHash:  "sha256:abc",
		},
		{
			name:    "missing token",
			out:     "--discovery-token-ca-cert-hash sha256:abc",
			wantErr: true,
		},
		{
			name:    "missing hash",
			out:     "--token abcdef.0123456789abcdef",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, hash, err := parseJoinCommand(tt.out)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseJoinCommand() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseJoinCommand() error = %v, want nil", err)
			}
			if token != tt.wantToken || hash != tt.wantHash {
				t.Fatalf("parseJoinCommand() = (%q, %q), want (%q, %q)", token, hash, tt.wantToken, tt.wantHash)
			}
		})
	}
}

func TestUpstreamIsBootstrapped(t *testing.T) {
	d := newTestUpstream()

	notYet := (&fakeHost{fileExist: map[string]bool{}}).attach(&cluster.Host{})
	if d.IsBootstrapped(notYet) {
		t.Fatalf("IsBootstrapped() = true, want false when %s is absent", upstreamKubeletConfPath)
	}

	done := (&fakeHost{fileExist: map[string]bool{upstreamKubeletConfPath: true}}).attach(&cluster.Host{})
	if !d.IsBootstrapped(done) {
		t.Fatalf("IsBootstrapped() = false, want true when %s exists", upstreamKubeletConfPath)
	}
}

func TestUpstreamBootstrapLeaderNotConnected(t *testing.T) {
	d := newTestUpstream()
	host := &cluster.Host{Metadata: cluster.HostMetadata{IsLeader: true}}

	err := d.Bootstrap(context.Background(), host, cluster.RuntimeMeta{}, distro.Distro{})

	if !errors.Is(err, cluster.ErrNotConnected) {
		t.Fatalf("Bootstrap() error = %v, want %v", err, cluster.ErrNotConnected)
	}
}

func TestUpstreamBootstrapJoinNoLeader(t *testing.T) {
	d := newTestUpstream()
	// The runtime step Bootstrap starts with is not what this test is about, so the fake lets it
	// succeed; see TestRestartRuntimeBringsContainerdUp for that half.
	host := (&fakeHost{allowServiceChanges: true}).attach(&cluster.Host{Role: cluster.RoleWorker})

	err := d.Bootstrap(context.Background(), host, cluster.RuntimeMeta{}, distro.Distro{})

	if !errors.Is(err, ErrNoLeader) {
		t.Fatalf("Bootstrap() error = %v, want %v", err, ErrNoLeader)
	}
}

// TestUpstreamBootstrapJoinMintsATokenFirst asserts a join asks the leader for a token before it
// touches this host's config. A saved token would be read here instead, and is dead after a day.
func TestUpstreamBootstrapJoinMintsATokenFirst(t *testing.T) {
	for _, role := range []string{cluster.RoleWorker, cluster.RoleController} {
		t.Run(role, func(t *testing.T) {
			d := newTestUpstream()
			leader := (&fakeHost{}).attach(&cluster.Host{Hostname: "leader-1", Metadata: cluster.HostMetadata{IsLeader: true}})
			cfg := &fakeHost{allowServiceChanges: true}
			host := cfg.attach(&cluster.Host{Hostname: "node-2", Role: role})

			err := d.Bootstrap(context.Background(), host, cluster.RuntimeMeta{Leader: leader}, distro.Distro{})

			if !errors.Is(err, cluster.ErrNotConnected) || !strings.Contains(err.Error(), "creating a join token on the leader") {
				t.Fatalf("Bootstrap() error = %v, want it to stop at the token (a leader's commands are unmockable)", err)
			}
			if want := []string{containerdService, "kubelet"}; !slices.Equal(cfg.enabled, want) {
				t.Fatalf("enabled = %v, want %v: a node that reboots has to come back", cfg.enabled, want)
			}
			if _, ok := cfg.files[kubeadmConfigPath]; ok {
				t.Fatalf("Bootstrap() wrote %s without a token to put in it", kubeadmConfigPath)
			}
		})
	}
}

func TestJoinConfig(t *testing.T) {
	run := cluster.RuntimeMeta{LoadBalancer: "lb.example.com"}

	worker, err := joinConfig(&cluster.Host{Role: cluster.RoleWorker}, run, distro.Distro{}, "minted.token", "sha256:abc", "")
	if err != nil {
		t.Fatalf("joinConfig() error = %v, want nil", err)
	}
	controller, err := joinConfig(&cluster.Host{Role: cluster.RoleController}, run, distro.Distro{}, "minted.token", "sha256:abc", "cert-key")
	if err != nil {
		t.Fatalf("joinConfig() error = %v, want nil", err)
	}

	for role, content := range map[string]string{"worker": string(worker), "controller": string(controller)} {
		for _, want := range []string{"token: minted.token", "caCertHashes", "sha256:abc"} {
			if !strings.Contains(content, want) {
				t.Errorf("%s config = %q, want %q in it", role, content, want)
			}
		}
	}
	if strings.Contains(string(worker), "certificateKey") {
		t.Errorf("worker config = %q, want no certificate key", worker)
	}
	// Without the key kubeadm rejects a control-plane join.
	if !strings.Contains(string(controller), "certificateKey: cert-key") {
		t.Errorf("controller config = %q, want the certificate key", controller)
	}
}

func TestUpstreamBootstrapJoinControllerNoLeader(t *testing.T) {
	d := newTestUpstream()
	host := (&fakeHost{allowServiceChanges: true}).attach(&cluster.Host{Role: cluster.RoleController})

	err := d.Bootstrap(context.Background(), host, cluster.RuntimeMeta{}, distro.Distro{})

	if !errors.Is(err, ErrNoLeader) {
		t.Fatalf("Bootstrap() error = %v, want %v", err, ErrNoLeader)
	}
}

func TestParseCertificateKey(t *testing.T) {
	tests := []struct {
		name    string
		out     string
		want    string
		wantErr bool
	}{
		{
			name: "real upload-certs tail",
			out: `[upload-certs] Storing the certificates in Secret "kubeadm-certs" in the "kube-system" Namespace
[upload-certs] Using certificate key:
e6a2eb8581237ab72a4f494f30285ec12a13dd4b972954d5e5194bff2b93e33a
`,
			want: "e6a2eb8581237ab72a4f494f30285ec12a13dd4b972954d5e5194bff2b93e33a",
		},
		{
			name:    "missing key",
			out:     `[upload-certs] Storing the certificates in Secret "kubeadm-certs" in the "kube-system" Namespace`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCertificateKey(tt.out)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseCertificateKey() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseCertificateKey() error = %v, want nil", err)
			}
			if got != tt.want {
				t.Fatalf("parseCertificateKey() = %q, want %q", got, tt.want)
			}
		})
	}
}
