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

package layout

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/config"
	godigest "github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/require"
)

// zarfDir writes an unpacked Zarf package whose one image is a distro package with these layers.
// Each layer's content is its title, and a layer with no digest is given its content's.
func zarfDir(t *testing.T, layers []ocispec.Descriptor) string {
	t.Helper()

	dir := t.TempDir()
	blobs := filepath.Join(dir, config.ImagesBlobsDir)
	require.NoError(t, os.MkdirAll(blobs, 0o755))
	writeBlob := func(content []byte) godigest.Digest {
		digest := godigest.FromBytes(content)
		require.NoError(t, os.WriteFile(filepath.Join(blobs, digest.Encoded()), content, 0o600))
		return digest
	}

	for i, layer := range layers {
		if layer.Digest == "" {
			layers[i].Digest = writeBlob([]byte(layer.Annotations[ocispec.AnnotationTitle]))
		}
	}
	manifest, err := json.Marshal(ocispec.Manifest{
		Config: ocispec.Descriptor{MediaType: CargoshipConfigMediaType},
		Layers: layers,
	})
	require.NoError(t, err)
	index, err := json.Marshal(ocispec.Index{
		Manifests: []ocispec.Descriptor{
			{
				MediaType: ocispec.MediaTypeImageManifest,
				Digest:    writeBlob(manifest),
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, config.IndexPath), index, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "zarf.yaml"), nil, 0o600))
	return dir
}

func titled(title string) ocispec.Descriptor {
	return ocispec.Descriptor{Annotations: map[string]string{ocispec.AnnotationTitle: title}}
}

func TestUnwrapZarf(t *testing.T) {
	t.Run("lays each layer out at its title and removes the zarf package", func(t *testing.T) {
		// The last two hold the same bytes, so they share one blob.
		same := titled("files/0/same")
		same.Digest = godigest.FromString("images/same")
		dir := zarfDir(t, []ocispec.Descriptor{
			titled("distro.yaml"),
			titled("files/0/engine"),
			titled("images/same"),
			same,
		})

		got, err := unwrapZarf(dir)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, os.RemoveAll(got)) })
		require.NoDirExists(t, dir)
		for path, want := range map[string]string{
			"distro.yaml":    "distro.yaml",
			"files/0/engine": "files/0/engine",
			"images/same":    "images/same",
			"files/0/same":   "images/same",
		} {
			content, err := os.ReadFile(filepath.Join(got, path))
			require.NoError(t, err)
			require.Equal(t, want, string(content))
		}
	})

	t.Run("leaves a distro package alone", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, config.DistroYAML), nil, 0o600))
		// A distro package may itself carry a file by this name.
		require.NoError(t, os.WriteFile(filepath.Join(dir, "zarf.yaml"), nil, 0o600))

		got, err := unwrapZarf(dir)
		require.NoError(t, err)
		require.Equal(t, dir, got)
	})

	t.Run("leaves a directory that is neither alone", func(t *testing.T) {
		dir := t.TempDir()
		got, err := unwrapZarf(dir)
		require.NoError(t, err)
		require.Equal(t, dir, got)
	})

	escaping := titled("files/0/engine")
	escaping.Digest = "sha256:../../../../etc/passwd"
	refused := []struct {
		name   string
		layers []ocispec.Descriptor
		want   string
	}{
		{
			name:   "a title that leaves the package",
			layers: []ocispec.Descriptor{titled("../outside")},
			want:   "does not stay inside the package",
		},
		{
			name:   "an absolute title",
			layers: []ocispec.Descriptor{titled("/etc/cargoship-outside")},
			want:   "does not stay inside the package",
		},
		{
			name:   "a layer with no title",
			layers: []ocispec.Descriptor{titled("")},
			want:   "does not stay inside the package",
		},
		{
			name:   "a digest that is a path",
			layers: []ocispec.Descriptor{escaping},
			want:   "invalid digest",
		},
	}
	for _, tt := range refused {
		t.Run("refuses "+tt.name, func(t *testing.T) {
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)

			_, err := unwrapZarf(zarfDir(t, tt.layers))
			require.ErrorContains(t, err, tt.want)

			left, err := os.ReadDir(tmp)
			require.NoError(t, err)
			require.Empty(t, left, "a refused package leaves nothing unpacked")
		})
	}
}
