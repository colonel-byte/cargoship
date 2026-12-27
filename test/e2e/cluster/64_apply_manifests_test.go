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
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

// applyManifests covers phase/64_apply_manifests.go, in the place apply runs it: once there is a
// control plane and before the workers join, which is why its method number is 61a.
//
// For kubeadm this is what installs the CNI, so every node stays NotReady without it.
func (s *phaseWalk) applyManifests() {
	s.T().Helper()

	var paths []string
	if a, ok := s.harness.distro.(distrocfg.ManifestApplier); ok {
		paths = a.ManifestPaths(*s.harness.manager.Distro)
		s.Require().NotEmpty(paths, "the package declares no manifest, so its cluster has no CNI")
	}

	p := &phase.ApplyManifests{Distro: s.harness.distro}
	s.runPhase(p)
	s.Require().Equal(len(paths) > 0, ran(p), "the phase did not run exactly when the package declares manifests")

	leader := s.harness.controllers().First()
	for _, path := range paths {
		out, err := leader.SudoExecOutput(s.harness.distro.KubectlCmdf(leader, s.harness.distro.DataDirPath(), "get -f %s -o name", path))
		s.Require().NoErrorf(err, "not everything in %s is in the cluster", path)
		s.Require().NotEmpty(out)
	}
}

// Test_61a_ApplyManifests installs what the package declares on the new control plane.
func (s *ApplyPhaseSuite) Test_61a_ApplyManifests() {
	s.requireEngine()
	s.applyManifests()
}

// Test_61a_ApplyManifests applies the same manifests over themselves.
func (s *JoinPhaseSuite) Test_61a_ApplyManifests() {
	s.applyManifests()
}

// Test_61a_ApplyManifests applies the newer package's manifests.
func (s *UpgradePhaseSuite) Test_61a_ApplyManifests() {
	s.applyManifests()
}
