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
			name: "real kubeadm init tail with line continuation",
			out: `Your Kubernetes control-plane has initialized successfully!

kubeadm join 10.0.0.1:6443 --token abcdef.0123456789abcdef \
	--discovery-token-ca-cert-hash sha256:deadbeef00112233445566778899aabbccddeeff00112233445566778899aa
`,
			wantToken: "abcdef.0123456789abcdef",
			wantHash:  "sha256:deadbeef00112233445566778899aabbccddeeff00112233445566778899aa",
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
	// succeed; see TestEnsureRuntimeBringsContainerdUp for that half.
	host := (&fakeHost{allowServiceChanges: true}).attach(&cluster.Host{Role: cluster.RoleWorker})

	err := d.Bootstrap(context.Background(), host, cluster.RuntimeMeta{}, distro.Distro{})

	if !errors.Is(err, ErrNoLeader) {
		t.Fatalf("Bootstrap() error = %v, want %v", err, ErrNoLeader)
	}
}

func TestUpstreamBootstrapJoinReadsTokenAndHashFromLeader(t *testing.T) {
	d := newTestUpstream()
	leaderCfg := &fakeHost{files: map[string]string{
		upstreamJoinTokenFile:  "worker-token.0123456789abcdef\n",
		upstreamCACertHashFile: "sha256:abc\n",
	}, fileExist: map[string]bool{}}
	leader := leaderCfg.attach(&cluster.Host{Hostname: "leader-1", Metadata: cluster.HostMetadata{IsLeader: true}})

	workerCfg := &fakeHost{
		fileExist:           map[string]bool{},
		allowServiceChanges: true,
	}
	worker := workerCfg.attach(&cluster.Host{Hostname: "worker-1", Role: cluster.RoleWorker})

	run := cluster.RuntimeMeta{Leader: leader, LoadBalancer: "lb.example.com"}

	err := d.Bootstrap(context.Background(), worker, run, distro.Distro{})

	if !errors.Is(err, cluster.ErrNotConnected) {
		t.Fatalf("Bootstrap() error = %v, want %v (kubeadm join itself is unmockable)", err, cluster.ErrNotConnected)
	}

	if want := []string{containerdService, "kubelet"}; !slices.Equal(workerCfg.enabled, want) {
		t.Fatalf("enabled = %v, want %v: a node that reboots has to come back", workerCfg.enabled, want)
	}

	content, ok := workerCfg.files[kubeadmConfigPath]
	if !ok {
		t.Fatalf("Bootstrap() did not rewrite %s before joining, files = %+v", kubeadmConfigPath, workerCfg.files)
	}
	if !strings.Contains(content, "worker-token.0123456789abcdef") {
		t.Fatalf("kubeadm config = %q, want the real token from the leader", content)
	}
	if !strings.Contains(content, "caCertHashes") || !strings.Contains(content, "sha256:abc") {
		t.Fatalf("kubeadm config = %q, want the real CA cert hash from the leader", content)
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

// TestUpstreamBootstrapAdditionalControllerFetchesCertsBeforeWriting guards the fix #288 makes: an
// additional controller must dispatch to bootstrapJoinController, not bootstrapJoin. Before that
// fix, a non-leader controller went through the plain worker join path and would happily write a
// kubeadm-config.yaml with a controlPlane block missing certificateKey -- a join kubeadm rejects.
// kubeadm init phase upload-certs (bootstrapJoinController's first exec call) is as unmockable
// here as kubeadm join itself, so this only asserts it fails before ever reaching the write --
// unlike the worker case above, which writes successfully before its own unmockable join call.
func TestUpstreamBootstrapAdditionalControllerFetchesCertsBeforeWriting(t *testing.T) {
	d := newTestUpstream()
	leaderCfg := &fakeHost{files: map[string]string{
		upstreamJoinTokenFile:  "controller-token.0123456789abcdef\n",
		upstreamCACertHashFile: "sha256:abc\n",
	}, fileExist: map[string]bool{}}
	leader := leaderCfg.attach(&cluster.Host{Hostname: "leader-1", Metadata: cluster.HostMetadata{IsLeader: true}})

	controllerCfg := &fakeHost{
		fileExist:           map[string]bool{},
		allowServiceChanges: true,
	}
	controller := controllerCfg.attach(&cluster.Host{Hostname: "controller-2", Role: cluster.RoleController})

	run := cluster.RuntimeMeta{Leader: leader, LoadBalancer: "lb.example.com"}

	err := d.Bootstrap(context.Background(), controller, run, distro.Distro{})

	if !errors.Is(err, cluster.ErrNotConnected) {
		t.Fatalf("Bootstrap() error = %v, want %v (kubeadm init phase upload-certs is unmockable)", err, cluster.ErrNotConnected)
	}
	if _, ok := controllerCfg.files[kubeadmConfigPath]; ok {
		t.Fatalf("Bootstrap() wrote %s before the upload-certs re-run could fail, want it to fail first", kubeadmConfigPath)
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
