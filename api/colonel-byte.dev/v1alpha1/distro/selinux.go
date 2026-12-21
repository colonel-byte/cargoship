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

package distro

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Validate rejects module entries that share a name and could both match one host.
func (s SELinux) Validate() error {
	for i, m := range s.Modules {
		for _, o := range m.Selector.OS {
			if o.ID == "" || o.Major < 0 {
				return fmt.Errorf("selinux module %q: a selector os entry needs an id and a major that is not negative", m.Name)
			}
		}
		for _, other := range s.Modules[:i] {
			if other.Name != m.Name {
				continue
			}
			if len(m.Selector.OS) == 0 || len(other.Selector.OS) == 0 {
				return fmt.Errorf("selinux module %q is listed more than once, so every entry needs a selector", m.Name)
			}
			for _, a := range m.Selector.OS {
				for _, b := range other.Selector.OS {
					if a.ID == b.ID && (a.Major == b.Major || a.Major == 0 || b.Major == 0) {
						return fmt.Errorf("selinux module %q: two entries select os %q for the same version", m.Name, a.ID)
					}
				}
			}
		}
	}

	return nil
}

// ModulesFor returns the modules a host takes, and the names of those no entry matched.
// An entry matching the host's ID beats one matching a word of its ID_LIKE, earlier words first.
func (s SELinux) ModulesFor(id string, idLike []string, version string) (modules []SELinuxModule, unmatched []string) {
	ids := append([]string{id}, idLike...)
	major, _ := strconv.Atoi(strings.SplitN(version, ".", 2)[0]) //nolint:errcheck

	// rank is how specifically m matches the host, lower is better, -1 for no match.
	rank := func(m SELinuxModule) int {
		if len(m.Selector.OS) == 0 {
			return len(ids)
		}
		best := -1
		for _, o := range m.Selector.OS {
			if o.Major != 0 && o.Major != major {
				continue
			}
			if r := slices.Index(ids, o.ID); r >= 0 && (best < 0 || r < best) {
				best = r
			}
		}
		return best
	}

	picked := map[string]int{}
	var names []string
	for i, m := range s.Modules {
		if !slices.Contains(names, m.Name) {
			names = append(names, m.Name)
		}
		r := rank(m)
		if r < 0 {
			continue
		}
		if j, ok := picked[m.Name]; !ok || r < rank(s.Modules[j]) {
			picked[m.Name] = i
		}
	}

	for i, m := range s.Modules {
		if j, ok := picked[m.Name]; ok && j == i {
			modules = append(modules, m)
		}
	}
	for _, name := range names {
		if _, ok := picked[name]; !ok {
			unmatched = append(unmatched, name)
		}
	}

	return modules, unmatched
}

// Validate rejects a create list cargoship cannot act on.
func (fc SELinuxFileContext) Validate() error {
	if len(fc.Create) == 0 {
		return nil
	}

	// The semanage letters are accepted because the apply path passes them through.
	switch strings.ToLower(fc.FileType) {
	case "", "all", "dir", "a", "d":
	default:
		return fmt.Errorf("selinux file context %q: create needs fileType all or dir, not %q", fc.Path, fc.FileType)
	}

	for _, dir := range fc.Create {
		if dir == "/" || !path.IsAbs(dir) || path.Clean(dir) != dir {
			return fmt.Errorf("selinux file context %q: create entry %q must be a clean absolute path other than /", fc.Path, dir)
		}
	}

	return nil
}

// CreateMismatches returns the create directories the mapping would leave unlabeled.
func (fc SELinuxFileContext) CreateMismatches() []string {
	// SELinux compiles the path as PCRE2 and Go as RE2, so an expression Go rejects is not judged.
	re, err := regexp.Compile("^(?:" + fc.Path + ")$")
	if err != nil {
		return nil
	}

	var mismatches []string
	for _, dir := range fc.Create {
		// shortcut: a child named x stands in for "holds what the mapping labels", so /data/[0-9]+ warns; probe more names if that bites.
		if re.MatchString(dir) || re.MatchString(dir+"/x") {
			continue
		}
		mismatches = append(mismatches, dir)
	}

	return mismatches
}
