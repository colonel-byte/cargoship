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

	"github.com/colonel-byte/cargoship/test"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/pkg/archive"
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

// TestCargoshipSELinuxModuleSource covers a module that names a source: package creation carries
// the file, and both creation and validate refuse an entry holding both forms or neither.
func TestCargoshipSELinuxModuleSource(t *testing.T) {
	t.Run("carries a sourced module in the package under its index", func(t *testing.T) {
		outDir := t.TempDir()
		_, stderr, err := e2e.Cargoship(t, "create", selinuxDistroDir, "-o", outDir)
		require.NoError(t, err, stderr)

		matches, err := filepath.Glob(filepath.Join(outDir, "*.tar.zst"))
		require.NoError(t, err)
		require.Len(t, matches, 1)

		extractDir := t.TempDir()
		require.NoError(t, archive.Decompress(t.Context(), matches[0], extractDir, archive.DecompressOpts{}))

		// The module is the third entry, and the two inline ones before it stage nothing.
		want, err := os.ReadFile(filepath.Join(selinuxDistroDir, "local.cil"))
		require.NoError(t, err)
		got, err := os.ReadFile(filepath.Join(extractDir, "selinux", "2", "local.cil"))
		require.NoError(t, err)
		require.Equal(t, string(want), string(got))

		staged, err := os.ReadDir(filepath.Join(extractDir, "selinux"))
		require.NoError(t, err)
		require.Len(t, staged, 1, "an inline module staged a file")
	})

	t.Run("a published package is pulled back with its sourced module", func(t *testing.T) {
		outDir := t.TempDir()
		_, stderr, err := e2e.Cargoship(t, "create", selinuxDistroDir, "-o", outDir)
		require.NoError(t, err, stderr)
		built, err := filepath.Glob(filepath.Join(outDir, "*.tar.zst"))
		require.NoError(t, err)
		require.Len(t, built, 1)

		// Publish tags the package <repository>/<metadata.name>:<metadata.version>.
		dst := "oci://" + test.SetupInMemoryRegistry(t) + "/e2e-test"
		_, stderr, err = e2e.Cargoship(t, "publish", built[0], dst, "--plain-http", "--confirm")
		require.NoError(t, err, stderr)

		pullDir := t.TempDir()
		_, stderr, err = e2e.Cargoship(t, "pull", dst+"/e2e-selinux:0.0.1", "--plain-http", "-o", pullDir)
		require.NoError(t, err, stderr)
		pulled, err := filepath.Glob(filepath.Join(pullDir, "*.tar.zst"))
		require.NoError(t, err)
		require.Len(t, pulled, 1)

		// A pull fetches the layers it can name, so a module the layer list missed would be absent here.
		extractDir := t.TempDir()
		require.NoError(t, archive.Decompress(t.Context(), pulled[0], extractDir, archive.DecompressOpts{}))
		require.FileExists(t, filepath.Join(extractDir, "selinux", "2", "local.cil"))
	})

	for _, tt := range []struct {
		name        string
		replacement string
	}{
		{
			name:        "both cil and source",
			replacement: "source: local.cil\n            cil: (type cargoship_e2e_both_t)",
		},
		{
			name:        "neither cil nor source",
			replacement: "priority: 300",
		},
	} {
		t.Run("refuses an entry with "+tt.name, func(t *testing.T) {
			dir := rewriteSELinuxDefinition(t, "source: local.cil", tt.replacement)

			// Creation checks the schema before it reaches SELinux.Validate, so both name the schema's rule.
			const rule = "spec.config.os.selinux.modules.2: Must validate one and only one schema (oneOf)"

			_, stderr, err := e2e.Cargoship(t, "create", dir, "-o", t.TempDir())
			require.Error(t, err)
			require.Contains(t, stderr, rule)

			_, stderr, err = e2e.Cargoship(t, "validate", filepath.Join(dir, "distro.yaml"))
			require.Error(t, err)
			require.Contains(t, stderr, rule)
		})
	}

	t.Run("refuses a source that is not a module file", func(t *testing.T) {
		dir := rewriteSELinuxDefinition(t, "source: local.cil", "source: local.txt")

		_, stderr, err := e2e.Cargoship(t, "create", dir, "-o", t.TempDir())
		require.Error(t, err)
		require.Contains(t, stderr, "must name a .cil or .pp file")
	})
}
