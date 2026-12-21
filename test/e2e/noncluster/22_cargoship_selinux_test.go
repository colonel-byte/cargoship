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

package noncluster

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// selinuxDistroDir is testdata/minimal with a spec.config.os.selinux block.
const selinuxDistroDir = "test/e2e/noncluster/testdata/selinux"

// rewriteSELinuxDefinition copies the fixture and replaces old with replacement in its definition, once.
func rewriteSELinuxDefinition(t *testing.T, old, replacement string) string {
	t.Helper()

	dir := copyDistroDefinition(t, selinuxDistroDir)
	path := filepath.Join(dir, "distro.yaml")
	doc, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(doc), old, "the fixture no longer holds the text this test rewrites")
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(doc), old, replacement, 1)), 0o600))

	return dir
}

// TestCargoshipSELinuxSelector covers what package creation and validate do with modules[].selector.os.
// What a host then does with the selection needs an enforcing host, and is the cluster suite's.
func TestCargoshipSELinuxSelector(t *testing.T) {
	t.Run("builds and validates a module with one entry per release", func(t *testing.T) {
		_, stderr, err := e2e.Cargoship(t, "validate", filepath.Join(selinuxDistroDir, "distro.yaml"))
		require.NoError(t, err, stderr)
		require.Contains(t, stderr, "ok (package)")

		_, stderr, err = e2e.Cargoship(t, "create", selinuxDistroDir, "-o", t.TempDir())
		require.NoError(t, err, stderr)
	})

	t.Run("refuses two entries of one name that select the same release", func(t *testing.T) {
		dir := rewriteSELinuxDefinition(t, "major: 10", "major: 9")

		_, stderr, err := e2e.Cargoship(t, "create", dir, "-o", t.TempDir())
		require.Error(t, err)
		require.Contains(t, stderr, `two entries select os "rhel" for the same version`)
	})

	t.Run("refuses a second entry of one name that has no selector", func(t *testing.T) {
		dir := rewriteSELinuxDefinition(t, "- id: rhel\n                  major: 10", "[]")

		_, stderr, err := e2e.Cargoship(t, "create", dir, "-o", t.TempDir())
		require.Error(t, err)
		require.Contains(t, stderr, "is listed more than once, so every entry needs a selector")
	})

	t.Run("validate rejects a selector key the schema does not have", func(t *testing.T) {
		dir := rewriteSELinuxDefinition(t, "major: 10", "release: 10")

		_, stderr, err := e2e.Cargoship(t, "validate", filepath.Join(dir, "distro.yaml"))
		require.Error(t, err)
		require.Contains(t, stderr, "Additional property release is not allowed")
	})
}
