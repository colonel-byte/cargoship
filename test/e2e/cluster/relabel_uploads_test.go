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
)

// uploadsLabeled covers relabelUploads in phase/04_node_restart.go: once a host's install has run,
// nothing its upload manifest names may carry a type other than the one the host's policy holds.
//
// It asks restorecon what it would change rather than comparing types, so the policy on the host
// is the oracle and the test needs no table of expected labels. It is a subtest so that a fleet
// with no enforcing host reports a skip of its own instead of passing inside the phase's test.
func (s *phaseWalk) uploadsLabeled(hosts apicluster.Hosts) {
	s.T().Helper()

	s.Run("UploadsLabeled", func() {
		var checked int
		for _, host := range hosts {
			if !selinuxEnabled(host) || !host.FS().CommandExist("semodule") {
				continue
			}
			paths := s.manifestOn(host)
			s.Require().NotEmptyf(paths, "%s: upload manifest is empty", host)

			quoted := make([]string, 0, len(paths))
			for _, path := range paths {
				quoted = append(quoted, "'"+path+"'")
			}
			// -n changes nothing and -v names what would change, so any output is a mislabeled upload.
			out, err := host.Sudo().ExecOutput("restorecon -n -v -i -R " + strings.Join(quoted, " "))
			s.Require().NoErrorf(err, "%s: restorecon could not check the uploads", host)
			s.Require().Emptyf(strings.TrimSpace(out), "%s: uploads were left with the wrong SELinux type", host)
			checked++
		}
		if checked == 0 {
			s.T().Skip("no host in this fleet runs SELinux in enforcing mode, so no label was checked")
		}
	})
}
