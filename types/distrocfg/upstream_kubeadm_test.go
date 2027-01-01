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
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/pkg/engineconfig/extract"
	"github.com/k0sproject/dig"
	"github.com/stretchr/testify/require"
)

func TestBuildClusterConfigurationDefaults(t *testing.T) {
	dis := distro.Distro{}
	dis.Spec.Version = "v1.35.3"

	cc := buildClusterConfiguration(context.Background(), dis, cluster.RuntimeMeta{})

	if cc["kind"] != "ClusterConfiguration" {
		t.Fatalf("kind = %v, want ClusterConfiguration", cc["kind"])
	}
	if cc["kubernetesVersion"] != "v1.35.3" {
		t.Fatalf("kubernetesVersion = %v, want v1.35.3", cc["kubernetesVersion"])
	}
	networking, ok := cc[keyNetworking].(dig.Mapping)
	if !ok {
		t.Fatalf("networking = %v, want a mapping", cc[keyNetworking])
	}
	if networking[keyServiceSubnet] != upstreamServiceCIDR {
		t.Fatalf("serviceSubnet = %v, want %v", networking[keyServiceSubnet], upstreamServiceCIDR)
	}
	if _, ok := networking[keyPodSubnet]; ok {
		t.Fatalf("podSubnet = %v, want absent when unset", networking[keyPodSubnet])
	}
	if _, ok := cc["apiServer"]; ok {
		t.Fatalf("apiServer = %v, want absent when nothing configures it", cc["apiServer"])
	}
}

func TestBuildClusterConfigurationPodSubnetAndCertSANs(t *testing.T) {
	dis := distro.Distro{}
	dis.Spec.Config.Engine = dig.Mapping{
		"config": dig.Mapping{
			keyNetworking: dig.Mapping{keyPodSubnet: "10.10.0.0/16"},
		},
	}
	run := cluster.RuntimeMeta{ControllerTLS: []string{"cluster.example.com"}}

	cc := buildClusterConfiguration(context.Background(), dis, run)

	networking, ok := cc[keyNetworking].(dig.Mapping)
	if !ok {
		t.Fatalf("networking = %v, want a mapping", cc[keyNetworking])
	}
	if networking[keyPodSubnet] != "10.10.0.0/16" {
		t.Fatalf("podSubnet = %v, want 10.10.0.0/16", networking[keyPodSubnet])
	}
	apiServer, ok := cc["apiServer"].(dig.Mapping)
	if !ok {
		t.Fatalf("apiServer = %v, want a mapping with certSANs", cc["apiServer"])
	}
	sans, ok := apiServer["certSANs"].([]string)
	if !ok {
		t.Fatalf("certSANs = %v, want a []string", apiServer["certSANs"])
	}
	if len(sans) != 1 || sans[0] != "cluster.example.com" {
		t.Fatalf("certSANs = %v, want [cluster.example.com]", sans)
	}
}

func TestBuildClusterConfigurationAuditAndPSSMountHostPaths(t *testing.T) {
	dis := distro.Distro{}
	dis.Spec.Config.Engine = dig.Mapping{
		"audit":       dig.Mapping{"rules": []any{dig.Mapping{"level": "Metadata"}}},
		"podSecurity": dig.Mapping{"defaults": dig.Mapping{"enforce": "restricted"}},
	}

	cc := buildClusterConfiguration(context.Background(), dis, cluster.RuntimeMeta{})

	apiServer, ok := cc["apiServer"].(dig.Mapping)
	if !ok {
		t.Fatalf("apiServer = %v, want a mapping", cc["apiServer"])
	}
	vols, ok := apiServer["extraVolumes"].([]dig.Mapping)
	if !ok || len(vols) != 2 {
		t.Fatalf("extraVolumes = %v, want 2 hostPath mounts", apiServer["extraVolumes"])
	}
	args, ok := apiServer["extraArgs"].([]any)
	if !ok {
		t.Fatalf("extraArgs = %v, want a list", apiServer["extraArgs"])
	}
	var flags []string
	for _, a := range args {
		m := a.(dig.Mapping)                      //nolint:errcheck
		flags = append(flags, m["name"].(string)) //nolint:errcheck
	}
	want := []string{"audit-policy-file", "audit-log-path", "admission-control-config-file"}
	if strings.Join(flags, ",") != strings.Join(want, ",") {
		t.Fatalf("extraArgs names = %v, want %v", flags, want)
	}
}

func TestBuildClusterConfigurationExtraArgsPassthrough(t *testing.T) {
	dis := distro.Distro{}
	dis.Spec.Config.Engine = dig.Mapping{
		"config": dig.Mapping{
			"controllerManager": dig.Mapping{
				"extraArgs": []any{extraArg("cluster-signing-key-file", "/etc/kubernetes/ca.key")},
			},
		},
	}

	cc := buildClusterConfiguration(context.Background(), dis, cluster.RuntimeMeta{})

	cm, ok := cc["controllerManager"].(dig.Mapping)
	if !ok {
		t.Fatalf("controllerManager = %v, want a mapping", cc["controllerManager"])
	}
	args, ok := cm["extraArgs"].([]any)
	if !ok {
		t.Fatalf("extraArgs = %v, want a []any", cm["extraArgs"])
	}
	if len(args) != 1 {
		t.Fatalf("extraArgs = %v, want 1 entry", args)
	}
}

func TestBuildClusterConfigurationImageRepository(t *testing.T) {
	dis := distro.Distro{}
	dis.Spec.Config.ImagesConfig.Images = []string{"registry.k8s.io/kube-apiserver:v1.35.3"}

	cc := buildClusterConfiguration(context.Background(), dis, cluster.RuntimeMeta{})

	if cc["imageRepository"] != "registry.k8s.io" {
		t.Fatalf("imageRepository = %v, want registry.k8s.io", cc["imageRepository"])
	}
}

func TestBuildInitConfiguration(t *testing.T) {
	host := &cluster.Host{Hostname: "controller-1"}

	ic := buildInitConfiguration(host)

	if ic["kind"] != "InitConfiguration" {
		t.Fatalf("kind = %v, want InitConfiguration", ic["kind"])
	}
	nr, ok := ic["nodeRegistration"].(dig.Mapping)
	if !ok || nr["name"] != "controller-1" || nr["criSocket"] != containerdSocket {
		t.Fatalf("nodeRegistration = %v, want name controller-1 and criSocket %v", nr, containerdSocket)
	}
	if _, ok := ic["bootstrapTokens"]; ok {
		t.Fatalf("bootstrapTokens = %v, want absent", ic["bootstrapTokens"])
	}
}

func TestBuildJoinConfigurationWorker(t *testing.T) {
	host := &cluster.Host{Hostname: "worker-1", Role: cluster.RoleWorker}
	run := cluster.RuntimeMeta{AgentToken: "agent-token", LoadBalancer: "lb.example.com"}

	jc := buildJoinConfiguration(host, run)

	if jc["kind"] != "JoinConfiguration" {
		t.Fatalf("kind = %v, want JoinConfiguration", jc["kind"])
	}
	discovery, ok := jc["discovery"].(dig.Mapping)
	if !ok {
		t.Fatalf("discovery = %v, want a mapping", jc["discovery"])
	}
	bt, ok := discovery["bootstrapToken"].(dig.Mapping)
	if !ok || bt["token"] != "agent-token" || bt["apiServerEndpoint"] != "lb.example.com:6443" {
		t.Fatalf("bootstrapToken = %v, want agent-token/lb.example.com", bt)
	}
	if _, ok := jc["controlPlane"]; ok {
		t.Fatalf("controlPlane = %v, want absent for a worker", jc["controlPlane"])
	}
}

func TestBuildJoinConfigurationController(t *testing.T) {
	host := &cluster.Host{Hostname: "controller-2", Role: cluster.RoleController}
	run := cluster.RuntimeMeta{ControllerToken: "controller-token"}

	jc := buildJoinConfiguration(host, run)

	discovery, ok := jc["discovery"].(dig.Mapping)
	if !ok {
		t.Fatalf("discovery = %v, want a mapping", jc["discovery"])
	}
	bt, ok := discovery["bootstrapToken"].(dig.Mapping)
	if !ok {
		t.Fatalf("bootstrapToken = %v, want a mapping", discovery["bootstrapToken"])
	}
	if bt["token"] != "controller-token" {
		t.Fatalf("bootstrapToken.token = %v, want controller-token", bt["token"])
	}
	if _, ok := jc["controlPlane"]; !ok {
		t.Fatalf("controlPlane = %v, want present for a joining controller", jc["controlPlane"])
	}
}

func TestNodeRegistrationProviderID(t *testing.T) {
	nr := nodeRegistration(&cluster.Host{Hostname: "worker-1"})
	if _, ok := nr["kubeletExtraArgs"]; ok {
		t.Fatalf("kubeletExtraArgs = %v, want absent without a provider id", nr["kubeletExtraArgs"])
	}

	nr = nodeRegistration(&cluster.Host{
		Hostname: "worker-1",
		Engine:   cluster.HostEngine{ProviderID: "lxc:///worker-1"},
	})
	args, ok := nr["kubeletExtraArgs"].([]any)
	if !ok || len(args) != 1 {
		t.Fatalf("kubeletExtraArgs = %v, want one entry", nr["kubeletExtraArgs"])
	}
	arg, ok := args[0].(dig.Mapping)
	if !ok || arg["name"] != "provider-id" || arg["value"] != "lxc:///worker-1" {
		t.Fatalf("kubeletExtraArgs[0] = %v, want provider-id=lxc:///worker-1", args[0])
	}
}

func TestPrivateAddressReachesKubeadm(t *testing.T) {
	const (
		address    = "10.0.0.5"
		providerID = "lxc:///node-1"
	)

	tests := []struct {
		name          string
		address       string
		providerID    string
		wantAdvertise any
		wantArgs      any
	}{
		{
			name:          "private address",
			address:       address,
			wantAdvertise: address,
			wantArgs:      []any{extraArg("node-ip", address)},
		},
		{
			name: "no private address leaves the choice to kubeadm",
		},
		{
			name:          "private address and provider id",
			address:       address,
			providerID:    providerID,
			wantAdvertise: address,
			wantArgs: []any{
				extraArg("node-ip", address),
				extraArg("provider-id", providerID),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := cluster.HostEngine{ProviderID: tt.providerID}
			controller := &cluster.Host{Role: cluster.RoleController, PrivateAddress: tt.address, Engine: engine}
			worker := &cluster.Host{Role: cluster.RoleWorker, PrivateAddress: tt.address, Engine: engine}

			initConfig := buildInitConfiguration(controller)
			require.Equal(t, tt.wantAdvertise, initConfig.Dig("localAPIEndpoint", "advertiseAddress"))
			require.Equal(t, tt.wantArgs, initConfig.Dig("nodeRegistration", "kubeletExtraArgs"))

			controllerJoin := buildJoinConfiguration(controller, cluster.RuntimeMeta{})
			require.Equal(t, tt.wantAdvertise, controllerJoin.Dig("controlPlane", "localAPIEndpoint", "advertiseAddress"))
			require.Equal(t, tt.wantArgs, controllerJoin.Dig("nodeRegistration", "kubeletExtraArgs"))

			workerJoin := buildJoinConfiguration(worker, cluster.RuntimeMeta{})
			require.NotContains(t, workerJoin, "controlPlane")
			require.Equal(t, tt.wantArgs, workerJoin.Dig("nodeRegistration", "kubeletExtraArgs"))
		})
	}
}

// TestDualStackClusterKeepsNodeIP holds upstream to what k3s and rke2 do, where k0s skips node-ip.
func TestDualStackClusterKeepsNodeIP(t *testing.T) {
	dis := distro.Distro{}
	dis.Spec.Config.Engine = dig.Mapping{
		"config": dig.Mapping{
			keyNetworking: dig.Mapping{
				keyPodSubnet:     "10.244.0.0/16,fd00:10:244::/56",
				keyServiceSubnet: "10.96.0.0/16,fd00:10:96::/112",
			},
		},
	}
	files := &fakeHost{fileExist: map[string]bool{}}
	leader := files.attach(&cluster.Host{Role: cluster.RoleController, PrivateAddress: "10.0.0.5"})
	leader.Metadata.IsLeader = true

	require.NoError(t, newTestUpstream().ConfigureEngine(t.Context(), leader, cluster.RuntimeMeta{}, dis))

	rendered := files.files[kubeadmConfigPath]
	require.Contains(t, rendered, "podSubnet: 10.244.0.0/16,fd00:10:244::/56", "the cluster was not rendered dual-stack, so nothing was tested")
	require.Contains(t, rendered, "advertiseAddress: 10.0.0.5")
	require.Contains(t, rendered, "- name: node-ip\n      value: 10.0.0.5")
}

func TestBuildKubeletConfiguration(t *testing.T) {
	kc := buildKubeletConfiguration()

	if kc["kind"] != "KubeletConfiguration" || kc["cgroupDriver"] != "systemd" {
		t.Fatalf("KubeletConfiguration = %v, want cgroupDriver systemd", kc)
	}
}

func TestMarshalYAMLDocsConcatenatesDocuments(t *testing.T) {
	b, err := marshalYAMLDocs(dig.Mapping{"kind": "A"}, dig.Mapping{"kind": "B"})
	if err != nil {
		t.Fatalf("marshalYAMLDocs() error = %v, want nil", err)
	}

	out := string(b)
	if strings.Count(out, "---") != 2 {
		t.Fatalf("marshalYAMLDocs() = %q, want 2 document separators", out)
	}
	if !strings.Contains(out, "kind: A") || !strings.Contains(out, "kind: B") {
		t.Fatalf("marshalYAMLDocs() = %q, want both documents", out)
	}
}

func TestValidateNestedEngineConfigKnownVersionDropsUnknownTopLevelKey(t *testing.T) {
	ctx, buf := testLoggerContext()

	cfg := dig.Mapping{
		"imageRepository": "registry.k8s.io",
		"totally-typod":   "value",
	}

	validateNestedEngineConfig(ctx, DistroUpstream, "1.35.8", cfg)

	require.Contains(t, cfg, "imageRepository")
	require.NotContains(t, cfg, "totally-typod")

	out := buf.String()
	require.Contains(t, out, "engine config key not recognized")
	require.Contains(t, out, `key=totally-typod`)
}

func TestValidateNestedEngineConfigDropsUnknownNestedKey(t *testing.T) {
	ctx, buf := testLoggerContext()

	cfg := dig.Mapping{
		"networking": dig.Mapping{
			"podSubnet":     "10.10.0.0/16",
			"totally-typod": "value",
		},
	}

	validateNestedEngineConfig(ctx, DistroUpstream, "1.35.8", cfg)

	networking, ok := cfg["networking"].(dig.Mapping)
	require.True(t, ok)
	require.Contains(t, networking, "podSubnet")
	require.NotContains(t, networking, "totally-typod")

	out := buf.String()
	require.Contains(t, out, "engine config key not recognized")
	require.Contains(t, out, `key=totally-typod`)
}

func TestValidateNestedEngineConfigLeavesSliceLeafUntouched(t *testing.T) {
	ctx, _ := testLoggerContext()

	cfg := dig.Mapping{
		"apiServer": dig.Mapping{
			"certSANs": []string{"cluster.example.com", "totally-typod"},
		},
	}

	validateNestedEngineConfig(ctx, DistroUpstream, "1.35.8", cfg)

	apiServer, ok := cfg["apiServer"].(dig.Mapping)
	require.True(t, ok)
	sans, ok := apiServer["certSANs"].([]string)
	require.True(t, ok)
	require.Equal(t, []string{"cluster.example.com", "totally-typod"}, sans)
}

func TestValidateNestedEngineConfigUnknownVersionBlindlyKeepsAllKeys(t *testing.T) {
	ctx, buf := testLoggerContext()

	cfg := dig.Mapping{"anything": "goes", "totally-typod": "value"}

	validateNestedEngineConfig(ctx, DistroUpstream, "9.99.99", cfg)

	require.Equal(t, dig.Mapping{"anything": "goes", "totally-typod": "value"}, cfg)

	out := buf.String()
	require.Contains(t, out, "no generated engine config schema for this distro/version")
	require.NotContains(t, out, "engine config key not recognized")
}

func TestDropUnknownNestedKnownBranchKeepsKnownLeaf(t *testing.T) {
	ctx, buf := testLoggerContext()

	node := extract.FieldNode{Children: map[string]extract.FieldNode{
		"networking": {Children: map[string]extract.FieldNode{
			"podSubnet": {},
		}},
	}}
	cfg := dig.Mapping{
		"networking": dig.Mapping{"podSubnet": "10.10.0.0/16"},
	}

	dropUnknownNested(ctx, DistroUpstream, "1.35.8", cfg, node)

	networking, ok := cfg["networking"].(dig.Mapping)
	require.True(t, ok)
	require.Equal(t, "10.10.0.0/16", networking["podSubnet"])
	require.Empty(t, buf.String())
}
