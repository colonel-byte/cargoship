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
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/test"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

// embeddedRegistryEnvVar builds the walks' package with the engine's embedded registry mirror on and
// uploads its images to the controllers only, so every worker has to get them through the mirror.
const embeddedRegistryEnvVar = "CARGOSHIP_E2E_EMBEDDED_REGISTRY"

// embeddedRegistry reports whether the run was asked for that.
func embeddedRegistry() bool {
	on, err := strconv.ParseBool(os.Getenv(embeddedRegistryEnvVar))
	return err == nil && on
}

// definitionFor copies the definition at src for this run to build. The copy gets what the run asked
// for and no shipped example enables: the embedded registry, and embedded etcd for k3s on a fleet of controllers.
func definitionFor(src, dst string) (string, error) {
	definition, err := test.ContainerSafeDefinition(src, dst)
	if err != nil {
		return "", err
	}
	if controllersOnly() && distroID() == distrocfg.DistroK3S {
		if err := setClusterInit(definition); err != nil {
			return "", err
		}
	}
	if !embeddedRegistry() {
		return definition, nil
	}
	manifest := filepath.Join(definition, "distro.yaml")
	content, err := os.ReadFile(manifest) //nolint:gosec // the copy made above
	if err != nil {
		return "", err
	}
	off, on := []byte("embedded-registry: false"), []byte("embedded-registry: true")
	if !bytes.Contains(content, off) {
		return "", fmt.Errorf("%s=1 has nothing to turn on: %s sets no %q", embeddedRegistryEnvVar, src, off)
	}
	return definition, os.WriteFile(manifest, bytes.ReplaceAll(content, off, on), 0o600)
}

// setClusterInit has the k3s package in dir use embedded etcd, which more than one controller needs.
func setClusterInit(dir string) error {
	manifest := filepath.Join(dir, "distro.yaml")
	content, err := os.ReadFile(manifest) //nolint:gosec // the copy definitionFor made
	if err != nil {
		return err
	}
	anchor := []byte("        cluster-domain:")
	if bytes.Count(content, anchor) != 1 {
		return fmt.Errorf("%s has no single %q to set cluster-init beside", manifest, anchor)
	}
	set := append([]byte("        cluster-init: true\n"), anchor...)
	return os.WriteFile(manifest, bytes.Replace(content, anchor, set, 1), 0o600)
}

// blockedRegistries are the names the example packages' images are pulled from.
var blockedRegistries = []string{ //nolint:gochecknoglobals
	"docker.io", "index.docker.io", "registry-1.docker.io", "auth.docker.io", "quay.io", "ghcr.io", "registry.k8s.io",
}

// blockRegistries points those names at the host itself, on every host in the inventory. The hosts a
// suite creates can reach the internet, and an engine that quietly fell back to the upstream registry
// would pass here and fail on the air-gapped fleet the mirror is for.
func blockRegistries(inv apicluster.Cluster) error {
	if !embeddedRegistry() {
		return nil
	}
	entry := "127.0.0.1 " + strings.Join(blockedRegistries, " ")
	for _, host := range inv.Spec.Hosts {
		ctx := context.Background()
		if err := host.Connect(ctx); err != nil {
			return fmt.Errorf("%s: %w", host, err)
		}
		err := host.SudoExec(fmt.Sprintf("grep -qxF '%[1]s' %[2]s || echo '%[1]s' >> %[2]s", entry, hostsFilePath))
		host.Disconnect()
		if err != nil {
			return fmt.Errorf("%s: blocking the upstream registries: %w", host, err)
		}
	}
	return nil
}

// requireNoImages asserts a worker was handed no image tarball. requireNoOrphanImages has already
// held the directory to the manifest, so the manifest is the whole answer.
func (s *phaseWalk) requireNoImages(host *apicluster.Host, entries []string) {
	s.T().Helper()

	dir := s.harness.manager.Distro.Spec.Config.ImagesConfig.Path
	s.Require().NotEmpty(dir)
	for _, path := range entries {
		s.Require().Falsef(strings.HasPrefix(path, dir+"/"), "%s: a worker was uploaded %s", host, path)
	}
}

// Test_ZZ1a_WorkersPullThroughTheMirror waits for every pod on every worker to run. The workers hold no
// tarball and cannot reach an upstream registry, so an image there came from a controller.
func (s *ApplyPhaseSuite) Test_ZZ1a_WorkersPullThroughTheMirror() {
	s.pullsThroughTheMirror()
}

// Test_ZZ1a_WorkersPullThroughTheMirror asks the same of the node that joined last.
func (s *JoinPhaseSuite) Test_ZZ1a_WorkersPullThroughTheMirror() {
	s.pullsThroughTheMirror()
}

func (s *phaseWalk) pullsThroughTheMirror() {
	s.T().Helper()
	if !embeddedRegistry() {
		s.T().Skipf("%s is not set: every host has the image tarballs", embeddedRegistryEnvVar)
	}
	s.requireEngine()

	// Test_99_Disconnect has already closed the walk's connections.
	for _, host := range s.harness.engineHosts() {
		s.Require().NoErrorf(host.Connect(s.ctx), "%s is not reachable", host)
		defer host.Disconnect()
		content, err := host.ReadFile(hostsFilePath)
		s.Require().NoError(err)
		s.Require().Containsf(content, "registry-1.docker.io", "%s: the upstream registries are not blocked", host)
	}

	dis, err := action.DistroModule(distroID())
	s.Require().NoError(err)
	leader := s.harness.controllers().First()
	cmd := dis.KubectlCmdf(leader, dis.DataDirPath(),
		"get pods -A --no-headers -o custom-columns=NODE:.spec.nodeName,NAME:.metadata.name,PHASE:.status.phase")

	var out string
	s.Require().Eventuallyf(func() bool {
		if out, err = leader.SudoExecOutput(cmd); err != nil {
			return false
		}
		running := podsRunning(out)
		for _, worker := range s.harness.engineWorkers() {
			if !running[strings.ToLower(worker.Metadata.Hostname)] {
				return false
			}
		}
		return true
	}, 10*time.Minute, 10*time.Second, "a worker has pods that do not run")
	s.T().Logf("pods:\n%s", out)
}

// podsRunning reads `NODE NAME PHASE` lines and reports, per node with a pod, whether all of them run.
func podsRunning(out string) map[string]bool {
	running := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		ok, seen := running[fields[0]]
		running[fields[0]] = (ok || !seen) && (fields[2] == "Running" || fields[2] == "Succeeded")
	}
	return running
}

func TestPodsRunning(t *testing.T) {
	t.Parallel()
	require.Equal(t, map[string]bool{
		"kw0":    true,
		"uw0":    false,
		"<none>": false,
	}, podsRunning("kw0 a Running\nuw0 b Pending\nkw0 c Succeeded\nuw0 d Running\n<none> e Pending\n"))
	require.Empty(t, podsRunning(""))
}

// TestDefinitionForTurnsTheMirrorOn covers the shipped definition the container fleet installs.
func TestDefinitionForTurnsTheMirrorOn(t *testing.T) {
	t.Setenv(embeddedRegistryEnvVar, "1")

	definition, err := definitionFor(exampleDefinitions[lxcDefinition].path, t.TempDir())
	require.NoError(t, err)
	content, err := os.ReadFile(filepath.Join(definition, "distro.yaml"))
	require.NoError(t, err)
	require.Contains(t, string(content), "embedded-registry: true")
}
