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
	"strings"
)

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
