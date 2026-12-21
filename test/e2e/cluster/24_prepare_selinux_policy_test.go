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

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/pkg/phase"
)

// selinuxModuleFixture is a module that links against any base policy. The path is relative to the repo root.
const selinuxModuleFixture = "test/e2e/cluster/testdata/selinux-module.cil"

// selinuxPolicyHosts are the hosts the phase can act on, by the same two checks it makes.
func (s *phaseWalk) selinuxPolicyHosts() apicluster.Hosts {
	return s.harness.hosts().Filter(func(h *apicluster.Host) bool {
		return selinuxEnabled(h) && h.FS().CommandExist("semodule")
	})
}

// withSELinuxPolicy swaps the package's policy for cfg, and returns the function that puts the
// package's own back and takes the named test modules off the hosts again.
//
// The cleanup uninstalls by hand because nothing in the phase removes a module a package stops
// declaring, and re-runs the phase so the state file describes the package rather than the test.
func (s *phaseWalk) withSELinuxPolicy(hosts apicluster.Hosts, cfg distro.SELinux, modules ...string) func() {
	s.T().Helper()

	policy := &s.harness.manager.Distro.Spec.Config.OS.SELinux
	original := *policy
	*policy = cfg

	return func() {
		*policy = original
		for _, host := range hosts {
			for _, name := range modules {
				// Tolerant: a module the test never got as far as installing is not there to remove.
				_ = host.SudoExec("semodule -X 400 -r " + name) //nolint:errcheck
				for _, ext := range []string{".cil", ".pp"} {
					_ = host.SudoExec("rm -f " + phase.SELinuxPolicyDir + "/" + name + ext) //nolint:errcheck
				}
			}
			if original.IsZero() {
				_ = host.DeleteFile(phase.SELinuxStateFile) //nolint:errcheck
			}
		}
		if !original.IsZero() {
			s.runPhase(&phase.PrepareSelinuxPolicy{})
		}
	}
}

// selinuxHostIDs are the os-release IDs the hosts report, each once, as selector entries.
func selinuxHostIDs(hosts apicluster.Hosts) []distro.SELinuxOS {
	var entries []distro.SELinuxOS
	seen := map[string]bool{}
	for _, host := range hosts {
		id := host.Metadata.OSID
		if id == "" && host.OSRelease != nil {
			id = host.OSRelease.ID
		}
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		entries = append(entries, distro.SELinuxOS{ID: id})
	}
	return entries
}

// prepareSelinuxPolicy covers phase/24_prepare_selinux_policy.go. The gate has two halves, and
// which half is the deciding one varies by environment: a container with no SELinux of its own
// fails the host half no matter what the package carries, and a package with no selinux block
// fails the policy half even on an enforcing host. The assertion is that the phase agrees with
// both, and that a run leaves the state file the reset phase reads.
//
// Both walks that run this phase assert the same thing, so the body is shared: see phaseWalk.
func (s *phaseWalk) prepareSelinuxPolicy() {
	s.T().Helper()

	var capable int
	for _, host := range s.harness.hosts() {
		if selinuxEnabled(host) && host.FS().CommandExist("semodule") {
			capable++
		}
	}
	carriesPolicy := !s.harness.manager.Distro.Spec.Config.OS.SELinux.IsZero()

	p := &phase.PrepareSelinuxPolicy{}
	s.runPhase(p)
	s.Require().Equalf(capable > 0 && carriesPolicy, ran(p),
		"phase ran=%v with %d policy-capable hosts and policy=%v", ran(p), capable, carriesPolicy)

	if !ran(p) {
		return
	}

	for _, host := range s.harness.hosts() {
		if !selinuxEnabled(host) || !host.FS().CommandExist("semodule") {
			continue
		}
		s.Require().Truef(host.FileExist(phase.SELinuxStateFile),
			"%s: no selinux state file at %s", host, phase.SELinuxStateFile)
	}
}

func (s *ApplyPhaseSuite) Test_24_PrepareSelinuxPolicy() {
	s.prepareSelinuxPolicy()
}

// Test_24_PrepareSelinuxPolicy re-checks the SELinux policy gate with the new node in the cluster.
func (s *JoinPhaseSuite) Test_24_PrepareSelinuxPolicy() {
	s.prepareSelinuxPolicy()
}

// Test_24_PrepareSelinuxPolicySelector covers modules[].selector.os against real hosts: an entry
// naming the fleet's own operating system is installed and recorded, and an entry naming one no
// host runs is skipped with a warning rather than failing the phase.
//
// It skips on a fleet with no policy-capable host. The phase does not run there at all, so both
// halves would hold without a module ever being selected.
func (s *ApplyPhaseSuite) Test_24_PrepareSelinuxPolicySelector() {
	hosts := s.selinuxPolicyHosts()
	if len(hosts) == 0 {
		s.T().Skip("no host here runs SELinux enforcing with semodule, so no module is selected, installed or skipped")
	}

	cil, err := os.ReadFile(selinuxModuleFixture)
	s.Require().NoError(err)

	const selected, unselected = "cargoship_e2e_selected", "cargoship_e2e_unselected"
	restore := s.withSELinuxPolicy(hosts, distro.SELinux{
		Modules: []distro.SELinuxModule{
			{
				Name:     selected,
				CIL:      string(cil),
				Selector: distro.SELinuxSelector{OS: selinuxHostIDs(hosts)},
			},
			{
				Name: unselected,
				CIL:  string(cil),
				Selector: distro.SELinuxSelector{
					OS: []distro.SELinuxOS{
						{
							ID: "cargoship-e2e-no-such-os",
						},
					},
				},
			},
		},
	}, selected, unselected)
	defer restore()

	p := &phase.PrepareSelinuxPolicy{}
	s.runPhase(p)
	s.Require().True(ran(p), "the phase did not run with a module and %d policy-capable hosts", len(hosts))

	warned := map[string]bool{}
	for _, w := range p.Warnings() {
		s.Require().Containsf(w.Reason, unselected, "unexpected warning: %+v", w)
		warned[w.Host] = true
	}

	for _, host := range hosts {
		installed, err := host.SudoExecOutput("semodule -lfull")
		s.Require().NoError(err)
		s.Require().Containsf(installed, selected, "%s: the module selecting its operating system is not installed", host)
		s.Require().NotContainsf(installed, unselected, "%s: a module selecting another operating system was installed", host)

		state, err := host.ReadFile(phase.SELinuxStateFile)
		s.Require().NoError(err)
		s.Require().Containsf(state, selected, "%s: the state file does not record the installed module", host)
		s.Require().NotContainsf(state, unselected, "%s: the state file records a module that was skipped", host)

		s.Require().Truef(warned[host.ConfiguredAddress()], "%s: no warning for the module no entry matched", host)
	}
	s.Require().Lenf(warned, len(hosts), "warnings for hosts the phase does not act on: %v", warned)
}
