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

package distrocfg

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// ManagedDir is a directory cargoship created and owns outright, which an uninstall removes whole.
type ManagedDir struct {
	// Path is the directory on the host.
	Path string
}

// apiServerFiles are mounted into kubeadm's API server, which cargoship does not reconfigure once the cluster
// is up. The mounts require the files, so with one gone the API server does not start again.
var apiServerFiles = []string{upstreamAuditFilePath, upstreamPSSFilePath}

// StaleFiles returns the files an earlier run wrote to h that desired no longer names, sorted by
// path.
//
// What an earlier run wrote comes from the record it left on the host, never from what a directory
// holds: cargoship shares its directories with the engine, with its own firewall rules and with
// whatever an operator put there by hand. See docs/agent/choice-stale-file-record.md.
//
// A host with no readable record contributes nothing, and neither does a recorded file already gone.
// Nor do apiServerFiles, which stay until the reset that takes their directory.
func StaleFiles(h *cluster.Host, desired map[string]DesiredFile) []string {
	if !h.FileExist(DistroReleaseFile) {
		return nil
	}
	content, err := h.ReadFile(DistroReleaseFile)
	if err != nil {
		return nil
	}
	var release struct {
		ManagedFiles []string `json:"managedFiles"`
	}
	if err := json.Unmarshal([]byte(content), &release); err != nil {
		return nil
	}

	var stale []string
	for _, path := range release.ManagedFiles {
		if _, ok := desired[path]; !ok && !slices.Contains(apiServerFiles, path) && h.FileExist(path) {
			stale = append(stale, path)
		}
	}
	sort.Strings(stale)
	return stale
}

// RemoveStaleFiles deletes the files StaleFiles finds. It reports the first deletion error, so a
// file that cannot be removed is surfaced rather than left to be rediscovered on every run.
//
// Call it before writing desired, which replaces the record it reads.
func RemoveStaleFiles(h *cluster.Host, desired map[string]DesiredFile) error {
	for _, path := range StaleFiles(h, desired) {
		if err := h.DeleteFile(path); err != nil {
			return fmt.Errorf("removing stale file %s: %w", path, err)
		}
	}
	return nil
}
