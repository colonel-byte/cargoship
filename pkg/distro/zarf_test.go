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
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	goyaml "github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
)

// TestZarfPackageFor holds the rendered zarf.yaml to the form the mirror guide documents.
func TestZarfPackageFor(t *testing.T) {
	want, err := os.ReadFile("testdata/zarf-yaml.yaml")
	require.NoError(t, err)

	pkg := ZarfPackageFor("distros/rancher-k3s-multi", "1.36.4-k3s1", []string{
		"registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1-amd64",
		"registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1-arm64",
	})

	got, err := goyaml.Marshal(pkg)
	require.NoError(t, err)
	require.YAMLEq(t, string(want), string(got))
}

// TestLoadZarfPackageKeepsModes holds a package read out of a Zarf package to the file modes the
// ordinary archive gives. A blob records none, and an upload can copy the mode of the file it sends.
func TestLoadZarfPackageKeepsModes(t *testing.T) {
	const definition = "../../test/e2e/noncluster/testdata/minimal-executable"

	modes := func(zarf bool) map[string]fs.FileMode {
		pkgPath, err := Create(t.Context(), definition, t.TempDir(), CreateOptions{
			Reproducible: true,
			Zarf:         zarf,
		})
		require.NoError(t, err)
		disLayout, err := Load(t.Context(), pkgPath, LoadOptions{VerificationStrategy: layout.VerifyNever})
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, disLayout.Cleanup()) })

		got := map[string]fs.FileMode{}
		require.NoError(t, filepath.WalkDir(disLayout.DirPath(), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(disLayout.DirPath(), path)
			got[rel] = info.Mode()
			return err
		}))
		return got
	}

	want := modes(false)
	require.Equal(t, fs.FileMode(0o755), want["files/0/files-tool"], "the fixture has an executable to lose")
	require.Equal(t, want, modes(true))
}
