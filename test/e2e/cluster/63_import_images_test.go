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
	"strings"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

// importImages covers phase/63_import_images.go, in the place apply runs it: after the uploads and
// before the engine config, which is why its method number is 59a and not its file's.
//
// A host that has not joined yet has no runtime to import into, so its images go in when it is
// bootstrapped. The phase claims the others, which on an upgrade is all of them.
func (s *phaseWalk) importImages(wantRun bool) {
	s.T().Helper()

	p := &phase.ImportImages{Distro: s.harness.distro}
	s.runPhase(p)
	_, imports := s.harness.distro.(distrocfg.ImageImporter)
	s.Require().Equal(imports && wantRun, ran(p), "the phase did not run exactly when there is a runtime to import into")
}

// requireImagesImported asserts every image the package carries is in the runtime of every host. A
// worker is the one that proves it: nothing on it runs kube-apiserver, so only an import puts that
// image there, where the ones it does run could have been pulled.
func (s *phaseWalk) requireImagesImported(hosts apicluster.Hosts) {
	s.T().Helper()

	if _, imports := s.harness.distro.(distrocfg.ImageImporter); !imports {
		return
	}
	images := s.harness.manager.Distro.Spec.Config.EnabledImages()
	s.Require().NotEmpty(images)
	for _, host := range hosts {
		out, err := host.SudoExecOutput("ctr -n k8s.io images ls -q")
		s.Require().NoErrorf(err, "%s: could not list the images", host)
		s.Require().Subsetf(strings.Fields(out), images, "%s: images the package carries were not imported", host)
	}
}

// Test_59a_ImportImages has nothing to import into yet: see importImages.
func (s *ApplyPhaseSuite) Test_59a_ImportImages() {
	s.requireEngine()
	s.importImages(false)
}

// Test_59a_ImportImages leaves the joining machine to Test_62 and claims the others.
func (s *JoinPhaseSuite) Test_59a_ImportImages() {
	s.importImages(true)
}

// Test_59a_ImportImages has the newer images on every host before the upgrade drains the first one.
func (s *UpgradePhaseSuite) Test_59a_ImportImages() {
	s.importImages(true)
	s.requireImagesImported(s.harness.engineHosts())
}
