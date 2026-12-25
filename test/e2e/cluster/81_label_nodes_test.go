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

	"github.com/colonel-byte/cargoship/pkg/phase"
)

// nodeRoleLabel is the label prefix phase/81_label_nodes.go adds each host's profile under.
const nodeRoleLabel = "node-role.kubernetes.io/"

// labelNodes covers phase/81_label_nodes.go. It reads each host's profile from the
// inventory and marks the matching Kubernetes node with it, so the assertion asks
// the cluster, over SSH as the phase does: every host that declares a profile has a node carrying that label set to
// "true". The generated inventory gives each host a profile matching its role, so this is
// the controller/worker split as the cluster sees it.
//
// Both walks assert the same thing here, so the body is shared: see phaseWalk.
func (s *phaseWalk) labelNodes() {
	s.T().Helper()

	p := &phase.LabelNodes{
		Distro:  s.harness.distro,
		Enabled: s.harness.opts.UpdateKubeConfig && s.harness.opts.LabelNodes,
	}
	s.runPhase(p)
	s.Require().Equal(s.harness.opts.UpdateKubeConfig && s.harness.opts.LabelNodes, ran(p),
		"phase did not follow its enabled flag")

	if !ran(p) {
		return
	}

	leader := s.harness.controllers()[0]
	for _, host := range s.harness.hosts() {
		if host.Profile == "" {
			continue
		}
		name := strings.ToLower(host.Metadata.Hostname)
		out, err := leader.SudoExecOutput(s.harness.distro.KubectlCmdf(leader, s.harness.distro.DataDirPath(),
			"get node %s --show-labels --no-headers", name))
		s.Require().NoErrorf(err, "%s: no node registered as %q", host, name)
		s.Require().Containsf(out, nodeRoleLabel+host.Profile+"=true", "%s: node is not labelled", host)
	}
}

// Test_81_LabelNodes marks each node with the profile the inventory gave its host.
func (s *ApplyPhaseSuite) Test_81_LabelNodes() {
	s.requireEngine()
	s.labelNodes()
}

// Test_81_LabelNodes re-applies the labels, which is also a check that every node is still
// registered with the API server after being drained and restarted.
func (s *UpgradePhaseSuite) Test_81_LabelNodes() {
	s.labelNodes()
}

// Test_81_LabelNodes labels the node that just joined, which is also the first assertion that
// the API server has registered it at all.
func (s *JoinPhaseSuite) Test_81_LabelNodes() {
	s.labelNodes()
}
