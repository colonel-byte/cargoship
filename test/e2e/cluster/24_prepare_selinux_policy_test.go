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
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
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

// selinuxCompiledSource is Type Enforcement source for the .pp case. Its base name is the module's
// own name, which checkmodule requires and which the entry has to use: semodule names a .pp from
// inside the file.
const selinuxCompiledSource = "test/e2e/cluster/testdata/cargoship_e2e_compiled.te"

// stageSELinuxModule puts content where package creation stages the module at index, in the
// extracted package the harness holds, and returns its sha256.
//
// Creation itself is the noncluster suite's; this stands in for it so the walk can exercise a
// sourced module without building a second package.
func (s *phaseWalk) stageSELinuxModule(index int, file string, content []byte) string {
	s.T().Helper()

	dir := filepath.Join(s.harness.tempDir, config.SELinuxDir, strconv.Itoa(index))
	s.Require().NoError(os.MkdirAll(dir, 0o755))
	s.Require().NoError(os.WriteFile(filepath.Join(dir, file), content, 0o600))

	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// Test_24_PrepareSelinuxPolicySource covers a module that names a source: it is uploaded under
// the extension it came with, installed, recorded with its file name and digest, left alone by a
// second apply, and removed again by the reset phase reading that record.
//
// The .pp half is built here from Type Enforcement source, and skips on a machine without
// checkmodule and semodule_package rather than carrying a compiled fixture.
func (s *ApplyPhaseSuite) Test_24_PrepareSelinuxPolicySource() {
	hosts := s.selinuxPolicyHosts()
	if len(hosts) == 0 {
		s.T().Skip("no host here runs SELinux enforcing with semodule, so no sourced module is uploaded or installed")
	}

	cil, err := os.ReadFile(selinuxModuleFixture)
	s.Require().NoError(err)

	s.Run("cil", func() {
		s.sourcedSELinuxModule(hosts, "cargoship_e2e_sourced", ".cil", cil)
	})

	s.Run("pp", func() {
		for _, tool := range []string{"checkmodule", "semodule_package"} {
			if _, err := exec.LookPath(tool); err != nil {
				s.T().Skipf("%s is not on this machine, so there is no compiled module to install", tool)
			}
		}
		const name = "cargoship_e2e_compiled"
		build := s.T().TempDir()
		mod, pp := filepath.Join(build, name+".mod"), filepath.Join(build, name+".pp")
		// Built at a module format every guest reads: this machine's checkmodule defaults to its
		// newest, which Rocky 9's semodule refuses. Measured: 24 loads on Rocky 10 only, 19 on both.
		out, err := exec.Command("checkmodule", "-M", "-m", "-c", "19", "-o", mod, selinuxCompiledSource).CombinedOutput()
		s.Require().NoError(err, string(out))
		out, err = exec.Command("semodule_package", "-o", pp, "-m", mod).CombinedOutput()
		s.Require().NoError(err, string(out))
		compiled, err := os.ReadFile(pp)
		s.Require().NoError(err)

		s.sourcedSELinuxModule(hosts, name, ".pp", compiled)

		// The same bytes under an entry named differently: semodule installs them under the
		// module's own name, so the phase has to fail rather than record a name reset cannot remove.
		const renamed = "cargoship_e2e_renamed"
		s.stageSELinuxModule(0, renamed+".pp", compiled)
		restore := s.withSELinuxPolicy(hosts, distro.SELinux{
			Modules: []distro.SELinuxModule{
				{
					Name:   renamed,
					Source: renamed + ".pp",
				},
			},
		}, renamed, name)
		defer restore()

		err = s.harness.run(s.ctx, &phase.PrepareSelinuxPolicy{})
		s.Require().ErrorContains(err, "installed under another name")
		// The module went on under its own name; the phase has to take it back off, since nothing records it.
		for _, host := range hosts {
			installed, err := host.SudoExecOutput("semodule -lfull")
			s.Require().NoError(err)
			s.Require().NotContainsf(installed, name, "%s: the module installed under another name was left on the host", host)
		}
	})
}

// sourcedSELinuxModule applies one sourced module named name, asserts what the hosts and the
// state file hold, and then has the reset phase take it off again.
func (s *phaseWalk) sourcedSELinuxModule(hosts apicluster.Hosts, name, ext string, content []byte) {
	s.T().Helper()

	file := name + ext
	digest := s.stageSELinuxModule(0, file, content)
	restore := s.withSELinuxPolicy(hosts, distro.SELinux{
		Modules: []distro.SELinuxModule{
			{
				Name:   name,
				Source: file,
			},
		},
	}, name)
	defer restore()

	p := &phase.PrepareSelinuxPolicy{}
	s.runPhase(p)
	s.Require().True(ran(p), "the phase did not run with a module and %d policy-capable hosts", len(hosts))

	onHost := phase.SELinuxPolicyDir + "/" + file
	staged := filepath.Join(s.harness.tempDir, config.SELinuxDir, "0", file)
	for _, host := range hosts {
		installed, err := host.SudoExecOutput("semodule -lfull")
		s.Require().NoError(err)
		s.Require().Containsf(installed, name, "%s: the sourced module is not installed", host)
		s.Require().Falsef(host.FileChanged(staged, onHost), "%s: %s does not hold the bytes the package carries", host, onHost)

		state, err := host.ReadFile(phase.SELinuxStateFile)
		s.Require().NoError(err)
		s.Require().Containsf(state, `"file": "`+file+`"`, "%s: the state file does not record the module's file", host)
		s.Require().Containsf(state, `"digest": "`+digest+`"`, "%s: the state file does not record the module's digest", host)
	}

	// A second apply of the same bytes has nothing to do, which is the digest comparison holding.
	again := &phase.PrepareSelinuxPolicy{}
	s.runPhase(again)
	s.Require().Falsef(again.Changed(), "a second apply of an unchanged module changed hosts: %+v", again.HostsChanged())

	remove := &phase.RemoveSelinuxPolicy{}
	s.runPhase(remove)
	s.Require().True(ran(remove), "the reset phase did not run with a state file on %d hosts", len(hosts))
	for _, host := range hosts {
		installed, err := host.SudoExecOutput("semodule -lfull")
		s.Require().NoError(err)
		s.Require().NotContainsf(installed, name, "%s: reset left the sourced module installed", host)
		s.Require().Falsef(host.FileExist(onHost), "%s: reset left %s behind", host, onHost)
		s.Require().Falsef(host.FileExist(phase.SELinuxStateFile), "%s: reset left the state file behind", host)
	}
}
