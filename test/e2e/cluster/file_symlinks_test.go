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
	"slices"
	"strings"
)

// symlinksCreated covers linkFile in phase/01_generic_phase_file.go: a symlink a file entry
// declares, on a host whose manifest records it, points at that entry's target.
//
// The manifest decides which hosts are asked, so the test does not re-derive the selectors. It
// reads the link rather than following it, because a link to a staged executable dangles until
// the install moves the file. It is a subtest so that a walk whose hosts took no entry with a
// symlink - an rpm install of a package that declares them for binary only - reports a skip.
func (s *phaseWalk) symlinksCreated() {
	s.T().Helper()

	s.Run("SymlinksCreated", func() {
		var checked int
		for _, host := range s.harness.hosts() {
			recorded := s.manifestOn(host)
			for _, f := range s.harness.manager.Distro.Spec.Config.OS.Files {
				for _, link := range f.Symlinks {
					if !slices.Contains(recorded, link) {
						continue
					}
					out, err := host.Sudo().ExecOutput("readlink '" + link + "'")
					s.Require().NoErrorf(err, "%s: the manifest records %s but it is not a symlink", host, link)
					s.Require().Equalf(f.Target, strings.TrimSpace(out), "%s: %s points at the wrong file", host, link)
					checked++
				}
			}
		}
		if checked == 0 {
			s.T().Skip("no host in this walk took a file entry that declares a symlink")
		}
	})
}
