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
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/colonel-byte/cargoship/pkg/packager/load"
	"github.com/colonel-byte/cargoship/test"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

// fromReleaseEnvVar names a published release, or "latest", whose binary installs the cluster in
// place of this checkout. Every walk after the install then meets what that release left behind.
const fromReleaseEnvVar = "CARGOSHIP_E2E_FROM_RELEASE"

// ReleaseSuite installs the cluster with a released binary, registry included, and then takes the
// config sync steps from this checkout: the second sync and the registry's removal both have to
// work from the files and the record the release wrote.
type ReleaseSuite struct {
	ConfigSyncSuite
}

func (s *ReleaseSuite) SetupSuite() {
	if testing.Short() {
		s.T().Skip("installing with a release needs a cluster")
	}
	requireCluster(s.T())
	s.ConfigSyncSuite.SetupSuite()
}

// Test_1_AddRegistry replaces the config sync's own step: here the registry arrives with the install.
func (s *ReleaseSuite) Test_1_AddRegistry() {
	t := s.T()
	dir := filepath.Join(s.pkgDir, "release")
	s.Require().NoError(os.Mkdir(dir, 0o700))

	bin, err := test.DownloadRelease(s.ctx, os.Getenv(fromReleaseEnvVar), runtime.GOOS, runtime.GOARCH, dir)
	s.Require().NoError(err)
	release := test.CargoE2ETest{CargoBinPath: bin}

	// An older release refuses a config file with a key it does not know, so it gets an empty one.
	conf := filepath.Join(dir, "cargoship-config.yaml")
	s.Require().NoError(os.WriteFile(conf, []byte("{}\n"), 0o600))
	t.Setenv("CARGOSHIP_CONFIG", conf)
	_, _, err = release.Cargoship(t, "version")
	s.Require().NoError(err)

	cache, err := cachePath()
	s.Require().NoError(err)
	definition, err := definitionFor(examplePackage(), dir)
	s.Require().NoError(err)
	_, _, err = release.Cargoship(t, "create", definition, "--output", dir, "--cache-dir", cache, "--confirm")
	s.Require().NoError(err)
	packages, err := filepath.Glob(filepath.Join(dir, "*.tar.zst"))
	s.Require().NoError(err)
	s.Require().Len(packages, 1)
	// The node's record names the package's build, so only this same package can find it in step.
	s.pkgPath = packages[0]

	inventory, err := load.ClusterDefinition(s.ctx, e2e.ClusterConfigPath, load.ClusterOptions{})
	s.Require().NoError(err)
	inventory.Spec.Config.Registries = s.registry()
	// Releases up to v0.49.4 cannot open these on firewalld; the join walk opens them with this checkout.
	for _, host := range inventory.Spec.Hosts {
		host.Host.Ports = nil
	}
	inventoryPath := filepath.Join(dir, "cluster.yaml")
	s.Require().NoError(writeClusterInventory(inventory, inventoryPath))

	_, _, err = release.Cargoship(t, "apply", s.pkgPath, "--firewall", "--config", inventoryPath, "--cache-dir", cache, "--confirm")
	s.Require().NoError(err)

	// Releases up to v0.49.4 finish an install without waiting for the nodes to become Ready.
	s.Require().Eventually(func() bool {
		nodes, err := nodeStatuses(s.ctx)
		if err != nil || len(nodes) != clusterNodeCount {
			return false
		}
		for _, status := range nodes {
			if status != "Ready" {
				return false
			}
		}
		return true
	}, 10*time.Minute, 10*time.Second, "the nodes the release installed never became Ready")

	s.requireRegistry()
}

// Test_2_SyncIsIdempotent takes over from the release first. On k3s, releases up to v0.49.4 never write the
// drop-in that enforces the audit and pod security settings, so a controller may gain that and nothing else.
func (s *ReleaseSuite) Test_2_SyncIsIdempotent() {
	if distroID() == distrocfg.DistroK3S {
		dropIn := "/etc/rancher/k3s/config.yaml.d/cargoship-api-policy.yaml"
		result := s.sync(s.registry())
		for _, p := range slices.Concat(result.Ran, result.Skipped) {
			for _, host := range p.Hosts {
				for _, detail := range host.Details {
					s.Require().Containsf([]string{dropIn, distrocfg.DistroReleaseFile}, detail.Path,
						"%s: taking over the release's cluster changed more than the k3s policy", host.Host)
				}
			}
		}
	}
	s.ConfigSyncSuite.Test_2_SyncIsIdempotent()
	s.requireNodesReady()
}
