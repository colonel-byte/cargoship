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

package cluster

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/distro"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/k0sproject/dig"
	"github.com/stretchr/testify/suite"
)

const (
	// syncRegistry is a registry no image in the package comes from, so redirecting it pulls nothing.
	syncRegistry = "registry.example.com"
	syncMirror   = "mirror.example.com"

	syncRegistryCAPath = distrocfg.StateDir + "/tls/" + syncMirror + ".crt"
)

// ConfigSyncSuite runs the engine-config-sync and refresh actions against the cluster the apply
// walk installed. The phase walks only assert that the sync phases find nothing to do, so this is
// where a node is drained, rewritten, restarted and put back.
type ConfigSyncSuite struct {
	suite.Suite
	ctx     context.Context
	pkgDir  string
	pkgPath string
	// registryCA is generated once per run, since a second sync has to be given the same one.
	registryCA string
	// stepFailed short-circuits the remaining steps, each of which needs the one before it.
	stepFailed bool
}

func (s *ConfigSyncSuite) SetupSuite() {
	if testing.Short() {
		s.T().Skip("the config sync needs a cluster with the distro installed")
	}

	ctx, err := phaseCtx(context.Background())
	s.Require().NoError(err)
	s.ctx = ctx
	s.pkgDir = s.T().TempDir()
	s.registryCA = s.newCA()

	config.CLIArch = e2e.Arch
	config.CommonOptions.TempDirectory = os.TempDir()
}

func (s *ConfigSyncSuite) SetupTest() {
	if s.stepFailed {
		s.T().Skip("skipping: an earlier config sync step failed")
	}
	s.T().Setenv("CARGOSHIP_CONFIG", "test/e2e/cargoship-config.yaml")
}

func (s *ConfigSyncSuite) TearDownTest() {
	if s.T().Failed() {
		s.stepFailed = true
	}
}

// Test_0_Package builds the package the cluster already runs.
func (s *ConfigSyncSuite) Test_0_Package() {
	cache, err := cachePath()
	s.Require().NoError(err)
	definition, err := definitionFor(examplePackage(), s.pkgDir)
	s.Require().NoError(err)

	s.pkgPath, err = distro.Create(s.ctx, definition, s.pkgDir, distro.CreateOptions{
		Architecture: config.CLIArch,
		CachePath:    cache,
	})
	s.Require().NoError(err)
}

// Test_1_AddRegistry rolls a registry out to nodes that are already running.
func (s *ConfigSyncSuite) Test_1_AddRegistry() {
	before := s.containerdStarts()
	s.Require().True(s.sync(s.registry()).Changed(), "a new registry changed nothing")
	s.requireRegistry()
	for host, started := range s.containerdStarts() {
		s.NotEqualf(before[host], started, "%s: containerd was not restarted onto its new config", host)
	}
}

// requireRegistry asserts every node carries the files registry puts on it, and is healthy.
func (s *ConfigSyncSuite) requireRegistry() {
	s.T().Helper()

	s.eachHost(func(host *apicluster.Host) {
		content, err := host.ReadFile(s.registriesPath())
		s.Require().NoError(err)
		s.Contains(content, "https://"+syncMirror, "%s", host)
		s.Contains(content, syncRegistryCAPath, "%s", host)

		info, err := host.Stat(s.registriesPath())
		s.Require().NoError(err)
		s.Equalf(os.FileMode(0o640), info.Mode().Perm(), "%s: %s holds credentials", host, s.registriesPath())

		_, err = host.Stat(syncRegistryCAPath)
		s.NoErrorf(err, "%s: %s is referenced but missing", host, syncRegistryCAPath)
	})
	s.requireNodesReady()
}

// Test_2_SyncIsIdempotent asserts a second sync drains nothing.
func (s *ConfigSyncSuite) Test_2_SyncIsIdempotent() {
	s.Require().False(s.sync(s.registry()).Changed(), "a sync of nodes already in step changed one")
}

// Test_3_RemoveRegistry drops the only registry, which has to take its credentials and its
// certificate off the nodes with it.
func (s *ConfigSyncSuite) Test_3_RemoveRegistry() {
	s.sync(nil)

	gone := []string{s.registriesPath(), syncRegistryCAPath}
	if embeddedRegistry() {
		// The file stays for the mirrors the embedded registry serves.
		gone = []string{syncRegistryCAPath}
	}
	s.eachHost(func(host *apicluster.Host) {
		if embeddedRegistry() {
			content, err := host.ReadFile(s.registriesPath())
			s.Require().NoError(err)
			s.NotContains(content, syncMirror, "%s", host)
			s.Contains(content, "docker.io", "%s", host)
		}
		for _, path := range gone {
			_, err := host.Stat(path)
			s.Errorf(err, "%s: %s outlived the registry it was written for", host, path)
		}
	})
	s.requireNodesReady()
}

// Test_3a_RemovePolicy drops the audit policy and the pod security level from the package, which has to leave
// an API server that starts without them, and puts them back. Only k3s can do that with a sync: the others name
// the files in the engine's own config, so there the sync has to refuse and an apply does it.
func (s *ConfigSyncSuite) Test_3a_RemovePolicy() {
	if distroID() == distrocfg.DistroUpstream {
		s.T().Skip("kubeadm's API server keeps the policy it was installed with")
	}
	change := s.syncWith
	if distroID() != distrocfg.DistroK3S {
		change = s.applyWith
	}
	with := func(m *phase.Manager) {
		if distroID() != distrocfg.DistroK0s {
			return
		}
		// No k0s example carries a policy.
		m.Distro.Spec.Config.Engine[config.EngineAudit] = dig.Mapping{
			"rules": []any{dig.Mapping{"level": "None"}},
		}
		m.Distro.Spec.Config.Engine[config.EnginePSS] = dig.Mapping{
			"plugins": []any{dig.Mapping{
				"name": "PodSecurity",
				"configuration": dig.Mapping{
					"apiVersion": "pod-security.admission.config.k8s.io/v1",
					"kind":       "PodSecurityConfiguration",
					"defaults":   dig.Mapping{"enforce": "restricted"},
					"exemptions": dig.Mapping{"namespaces": []string{"kube-system"}},
				},
			}},
		}
	}
	without := func(m *phase.Manager) {
		delete(m.Distro.Spec.Config.Engine, config.EngineAudit)
		delete(m.Distro.Spec.Config.Engine, config.EnginePSS)
	}

	if distroID() == distrocfg.DistroK0s {
		_, err := change(with)
		s.Require().NoError(err)
	}
	s.Require().Contains(s.privilegedPod(), "violates PodSecurity", "the package's level is not enforced")

	if distroID() != distrocfg.DistroK3S {
		result, err := s.syncWith(without)
		s.Require().ErrorIs(err, phase.ErrPolicyRemovalNeedsApply)
		s.Require().False(result.Changed(), "a refused sync changed a host")
		s.requireNodesReady()
		s.Require().Contains(s.privilegedPod(), "violates PodSecurity", "a refused sync dropped the level")
	}

	result, err := change(without)
	s.Require().NoError(err)
	s.Require().True(result.Changed(), "dropping the policy changed nothing")
	s.requireNodesReady()
	if distroID() == distrocfg.DistroRKE2 {
		// The example sets `profile: cis`, and RKE2 then enforces a restricted level of its own.
		s.Contains(s.privilegedPod(), "violates PodSecurity", "RKE2 did not fall back to its own level")
	} else {
		s.NotContains(s.privilegedPod(), "violates PodSecurity", "the level outlived the policy")
	}

	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	dir := filepath.Dir(dis.ConfigPath())
	s.eachHost(func(host *apicluster.Host) {
		for _, name := range []string{"audit.yaml", "pss.yaml"} {
			s.Falsef(host.FileExist(filepath.Join(dir, name)), "%s: %s outlived the policy", host, name)
		}
		// An engine told to read a file that is gone does not start again.
		named, err := host.SudoExecOutput("grep -rsE '(audit|pss)[.]yaml' " + dir + " || true")
		s.Require().NoError(err)
		s.Emptyf(named, "%s: the engine config still names a removed file", host)
	})
	if distroID() == distrocfg.DistroK0s {
		return
	}

	result, err = change(with)
	s.Require().NoError(err)
	s.Require().True(result.Changed(), "putting the policy back changed nothing")
	s.requireNodesReady()
	s.Contains(s.privilegedPod(), "violates PodSecurity", "the level is not enforced again")
}

// privilegedPod is what the API server answers to a privileged pod in the default namespace. Nothing is created.
func (s *ConfigSyncSuite) privilegedPod() string {
	s.T().Helper()

	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	var answer string
	s.eachHost(func(host *apicluster.Host) {
		if !host.IsController() {
			return
		}
		kubectl := dis.KubectlCmdf(host, dis.DataDirPath(), "run policy-probe --image=example.com/none --privileged --dry-run=server -n default")
		answer, err = host.SudoExecOutput(kubectl + " 2>&1 || true")
		s.Require().NoError(err)
	})
	s.Require().Regexp("violates PodSecurity|created", answer)
	return answer
}

// Test_4_KeepsAnOperatorsFile asserts a registry file cargoship did not write is not its to
// remove.
func (s *ConfigSyncSuite) Test_4_KeepsAnOperatorsFile() {
	if embeddedRegistry() {
		s.T().Skip("with the embedded registry on, registries.yaml is cargoship's to write")
	}
	const content = "mirrors: {}\n"
	s.eachHost(func(host *apicluster.Host) {
		s.Require().NoError(host.WriteFile(s.registriesPath(), content, "0600"))
	})

	s.False(s.sync(nil).Changed(), "a file cargoship did not write was read as drift")

	s.eachHost(func(host *apicluster.Host) {
		got, err := host.ReadFile(s.registriesPath())
		s.Require().NoError(err)
		s.Equal(content, got, "%s", host)
		s.NoError(host.DeleteFile(s.registriesPath()))
	})
}

// Test_5_Refresh asserts the read-only action reports the facts a caller reads off the hosts.
func (s *ConfigSyncSuite) Test_5_Refresh() {
	manager, err := newBareManager(s.ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
	s.Require().NoError(err)
	refresh, err := action.NewRefresh(action.RefreshOptions{Manager: manager})
	s.Require().NoError(err)

	ctx, sink := phase.WithResultSink(s.ctx)
	s.Require().NoError(refresh.Run(ctx))
	s.False(sink.Result().Changed(), "a refresh changed a host")

	for _, host := range manager.Config.Spec.Hosts {
		same, err := sameVersion(installedVersion(), host.Metadata.DistroVersion)
		s.Require().NoError(err)
		s.Truef(same, "%s: refresh read version %q", host, host.Metadata.DistroVersion)
		s.NotEmpty(host.Metadata.Hostname, "%s", host)
		s.NotEmpty(host.PrivateAddress, "%s", host)
	}
}

// registry is one registry using every file a registry entry can put on a node.
func (s *ConfigSyncSuite) registry() []apicluster.Registries {
	return []apicluster.Registries{
		{
			Name: syncRegistry,
			Authentication: apicluster.RegistryAuth{
				Username: "e2e",
				Password: "not-a-secret",
			},
			Proxy: &apicluster.RegistryProxy{
				URL: syncMirror,
			},
			TLS: &apicluster.RegistryTLS{
				CA: s.registryCA,
			},
		},
	}
}

// newCA is a throwaway self-signed certificate, PEM encoded. Nothing serves it.
func (s *ConfigSyncSuite) newCA() string {
	s.T().Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	s.Require().NoError(err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: syncMirror},
		NotAfter:     time.Now().Add(24 * time.Hour),
		IsCA:         true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, key.Public(), key)
	s.Require().NoError(err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// sync runs the whole engine-config-sync action with the given registries in the inventory.
func (s *ConfigSyncSuite) sync(registries []apicluster.Registries) phase.RunResult {
	s.T().Helper()

	result, err := s.syncWith(func(m *phase.Manager) { m.Config.Spec.Config.Registries = registries })
	s.Require().NoError(err)
	return result
}

// syncWith runs the whole engine-config-sync action after edit has changed what it is given.
func (s *ConfigSyncSuite) syncWith(edit func(*phase.Manager)) (phase.RunResult, error) {
	return s.runWith(edit, func(manager *phase.Manager) (runner, error) {
		return action.NewEngineConfigSync(action.EngineConfigSyncOptions{
			Manager:          manager,
			WorkerConcurrent: applyWorkerConcurrent,
		})
	})
}

// applyWith is syncWith for a whole apply.
func (s *ConfigSyncSuite) applyWith(edit func(*phase.Manager)) (phase.RunResult, error) {
	return s.runWith(edit, func(manager *phase.Manager) (runner, error) {
		return action.NewApply(action.ApplyOptions{
			Manager:          manager,
			ModifyHosts:      true,
			ModifyFirewall:   true,
			WorkerConcurrent: applyWorkerConcurrent,
		})
	})
}

type runner interface {
	Run(ctx context.Context) error
}

func (s *ConfigSyncSuite) runWith(edit func(*phase.Manager), build func(*phase.Manager) (runner, error)) (phase.RunResult, error) {
	s.T().Helper()

	manager, _, err := newManager(s.ctx, s.pkgPath, e2e.ClusterConfigPath, applyConcurrency, applyTimeout)
	s.Require().NoError(err)
	defer func() { s.NoError(os.RemoveAll(manager.TempDirectory)) }()
	edit(manager)
	act, err := build(manager)
	s.Require().NoError(err)

	ctx, sink := phase.WithResultSink(s.ctx)
	err = act.Run(ctx)
	return sink.Result(), err
}

// containerdStarts is when each host's containerd last started. It is empty for an engine that runs
// containerd itself.
func (s *ConfigSyncSuite) containerdStarts() map[string]string {
	s.T().Helper()

	starts := map[string]string{}
	if distroID() != distrocfg.DistroUpstream {
		return starts
	}
	s.eachHost(func(host *apicluster.Host) {
		out, err := host.SudoExecOutput("systemctl show containerd --property=ActiveEnterTimestampMonotonic")
		s.Require().NoError(err)
		starts[host.ConfiguredAddress()] = out
	})
	s.Require().NotEmpty(starts)
	return starts
}

// registriesPath is the file that holds syncRegistry's settings.
func (s *ConfigSyncSuite) registriesPath() string {
	s.T().Helper()

	switch distroID() {
	case distrocfg.DistroUpstream:
		return "/etc/containerd/certs.d/" + syncRegistry + "/hosts.toml"
	case distrocfg.DistroK0s:
		return "/etc/k0s/containerd.d/certs.d/" + syncRegistry + "/hosts.toml"
	}
	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	return filepath.Join(filepath.Dir(dis.ConfigPath()), "registries.yaml")
}

// eachHost runs f over every host in the cluster, connected.
func (s *ConfigSyncSuite) eachHost(f func(*apicluster.Host)) {
	s.T().Helper()

	manager, err := newBareManager(s.ctx, e2e.ClusterConfigPath, distroID(), applyConcurrency)
	s.Require().NoError(err)
	defer disconnectAll(manager.Config.Spec.Hosts)
	s.Require().NoError(reconnectHosts(s.ctx, manager))
	for _, host := range manager.Config.Spec.Hosts {
		f(host)
	}
}

func (s *ConfigSyncSuite) requireNodesReady() {
	s.T().Helper()

	nodes, err := nodeStatuses(s.ctx)
	s.Require().NoError(err)
	s.Require().Len(nodes, clusterNodeCount)
	for name, status := range nodes {
		// Exactly Ready: a node left cordoned reads Ready,SchedulingDisabled.
		s.Require().Equalf("Ready", status, "%s is not a healthy, schedulable node", name)
	}
}
