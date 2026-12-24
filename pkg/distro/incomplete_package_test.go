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
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/pkg/coci"
	"github.com/colonel-byte/cargoship/pkg/packager/assemble"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/colonel-byte/cargoship/pkg/signing"
	"github.com/colonel-byte/cargoship/test"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3/content"
	"github.com/oras-project/oras-go/v3/registry/remote/properties"
	"github.com/sigstore/cosign/v3/pkg/cosign"
	"github.com/stretchr/testify/require"
	oci "github.com/zarf-dev/zarf/src/pkg/oci/v2"
	"github.com/zarf-dev/zarf/src/types"
)

// TestSignedPackageMissingAFileIsRefused removes a file from a signed package, which needs no key.
func TestSignedPackageMissingAFileIsRefused(t *testing.T) {
	ctx := context.Background()
	const password = "test"

	keys, err := cosign.GenerateKeyPair(func(bool) ([]byte, error) { return []byte(password), nil })
	require.NoError(t, err)
	src := t.TempDir()
	keyPath := filepath.Join(src, "cosign.key")
	pubPath := filepath.Join(src, "cosign.pub")
	require.NoError(t, os.WriteFile(keyPath, keys.PrivateBytes, 0o600))
	require.NoError(t, os.WriteFile(pubPath, keys.PublicBytes, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(src, "a"), []byte("a"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(src, "b"), []byte("b"), 0o600))

	d := distro.Distro{}
	d.Metadata.Name = "incomplete"
	d.Metadata.Version = "1.0.0"
	d.Metadata.Architecture = "amd64"
	d.Spec.Config.Files = v1alpha1.Files{
		{
			Source: "a",
			Target: "/opt/a",
		},
		{
			Source: "b",
			Target: "/opt/b",
		},
	}
	built, err := assemble.AssembleDistro(ctx, d, src, assemble.AssembleOptions{
		SigningKeyPath:     keyPath,
		SigningKeyPassword: password,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, built.Cleanup()) })

	verify := signing.DefaultVerifyBlobOptions()
	verify.Key = pubPath
	loadOpts := LoadOptions{
		Architecture:         "amd64",
		CachePath:            t.TempDir(),
		RemoteOptions:        types.RemoteOptions{PlainHTTP: true},
		VerifyBlobOptions:    &verify,
		VerificationStrategy: layout.VerifyAlways,
	}

	t.Run("from a registry", func(t *testing.T) {
		loaded, err := layout.LoadFromDir(ctx, built.DirPath(), layout.DistroLayoutOptions{
			VerifyBlobOptions:    &verify,
			VerificationStrategy: layout.VerifyAlways,
		})
		require.NoError(t, err)

		registry := properties.Reference{Registry: test.SetupInMemoryRegistry(t)}
		ref, err := Publish(ctx, loaded, registry, PublishOptions{
			Registry:      &registry,
			CachePath:     t.TempDir(),
			RemoteOptions: loadOpts.RemoteOptions,
		})
		require.NoError(t, err)
		whole, err := Load(ctx, "oci://"+ref.String(), loadOpts)
		require.NoError(t, err)
		require.NoError(t, whole.Cleanup())

		remote, err := coci.NewRemote(ctx, ref.String(), coci.PlatformForArch("amd64"), oci.RemoteOptions{PlainHTTP: true})
		require.NoError(t, err)
		manifest, err := remote.FetchRoot(ctx)
		require.NoError(t, err)
		var kept []ocispec.Descriptor
		for _, layer := range manifest.Layers {
			if layer.Annotations[ocispec.AnnotationTitle] != "files/1/b" {
				kept = append(kept, layer)
			}
		}
		require.Len(t, kept, len(manifest.Layers)-1)
		manifest.Layers = kept
		b, err := json.Marshal(manifest)
		require.NoError(t, err)
		desc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageManifest, b)
		require.NoError(t, remote.Repo().Manifests().PushReference(ctx, desc, bytes.NewReader(b), "incomplete"))

		_, err = Load(ctx, "oci://"+registry.Registry+"/incomplete:incomplete", loadOpts)
		require.ErrorContains(t, err, "file files/1/b from checksum missing in layout")
	})

	t.Run("from an archive", func(t *testing.T) {
		require.NoError(t, os.Remove(filepath.Join(built.DirPath(), "files", "1", "b")))
		tarball, err := built.Archive(ctx, t.TempDir(), 0)
		require.NoError(t, err)

		_, err = Load(ctx, tarball, loadOpts)
		require.ErrorContains(t, err, "file files/1/b from checksum missing in layout")
	})
}
