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
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/pkg/packager/assemble"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/colonel-byte/cargoship/test"
	"github.com/oras-project/oras-go/v3"
	orasoci "github.com/oras-project/oras-go/v3/content/oci"
	"github.com/oras-project/oras-go/v3/registry/remote/properties"
	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/types"
)

// duplicateContentPackage builds a package whose files/0/a and files/1/b hold the same bytes.
func duplicateContentPackage(t *testing.T) *layout.DistroLayout {
	t.Helper()
	ctx := context.Background()

	src := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(src, "same"), []byte("same"), 0o600))

	d := distro.Distro{}
	d.Metadata.Name = "duplicate-content"
	d.Metadata.Version = "1.0.0"
	d.Metadata.Architecture = "amd64"
	d.Spec.Config.Files = v1alpha1.Files{
		{
			Source: "same",
			Target: "/opt/a",
		},
		{
			Source: "same",
			Target: "/opt/b",
		},
	}
	built, err := assemble.AssembleDistro(ctx, d, src, assemble.AssembleOptions{Reproducible: true})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, built.Cleanup()) })

	// Loaded back, because a package is pushable only once its manifest has been computed.
	loaded, err := layout.LoadFromDir(ctx, built.DirPath(), layout.DistroLayoutOptions{VerificationStrategy: layout.VerifyNever})
	require.NoError(t, err)
	return loaded
}

func requireBothDuplicates(t *testing.T, l *layout.DistroLayout) {
	t.Helper()
	for _, rel := range []string{"files/0/a", "files/1/b"} {
		b, err := os.ReadFile(filepath.Join(l.DirPath(), rel))
		require.NoError(t, err)
		require.Equal(t, "same", string(b))
	}
}

func TestPullKeepsFilesWithTheSameContent(t *testing.T) {
	ctx := context.Background()
	registry := properties.Reference{Registry: test.SetupInMemoryRegistry(t)}
	remote := types.RemoteOptions{PlainHTTP: true}

	ref, err := Publish(ctx, duplicateContentPackage(t), registry, PublishOptions{
		Registry:      &registry,
		CachePath:     t.TempDir(),
		RemoteOptions: remote,
	})
	require.NoError(t, err)

	pulled, err := Load(ctx, "oci://"+ref.String(), LoadOptions{
		Architecture:         "amd64",
		CachePath:            t.TempDir(),
		RemoteOptions:        remote,
		VerificationStrategy: layout.VerifyNever,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pulled.Cleanup()) })
	requireBothDuplicates(t, pulled)

	// The tag that names the manifest directly is as good a source as the index.
	byArch, err := Load(ctx, "oci://"+ref.String()+"-amd64", LoadOptions{
		Architecture:         "amd64",
		CachePath:            t.TempDir(),
		RemoteOptions:        remote,
		VerificationStrategy: layout.VerifyNever,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, byArch.Cleanup()) })
	require.Equal(t, pulled.Digest(), byArch.Digest())
}

// TestPublishSkipArchTags covers the opt-out: the index is published and no per-architecture tag is.
func TestPublishSkipArchTags(t *testing.T) {
	ctx := context.Background()
	registry := properties.Reference{Registry: test.SetupInMemoryRegistry(t)}
	remote := types.RemoteOptions{PlainHTTP: true}

	ref, err := Publish(ctx, duplicateContentPackage(t), registry, PublishOptions{
		Registry:      &registry,
		CachePath:     t.TempDir(),
		RemoteOptions: remote,
		SkipArchTags:  true,
	})
	require.NoError(t, err)

	load := func(reference string) error {
		loaded, err := Load(ctx, "oci://"+reference, LoadOptions{
			Architecture:         "amd64",
			CachePath:            t.TempDir(),
			RemoteOptions:        remote,
			VerificationStrategy: layout.VerifyNever,
		})
		if err == nil {
			require.NoError(t, loaded.Cleanup())
		}
		return err
	}
	require.NoError(t, load(ref.String()))
	require.Error(t, load(ref.String()+"-amd64"))
}

func TestImportKeepsFilesWithTheSameContent(t *testing.T) {
	ctx := context.Background()
	built := duplicateContentPackage(t)

	ociDir := t.TempDir()
	store, err := orasoci.New(ociDir)
	require.NoError(t, err)
	_, err = oras.Copy(ctx, built, built.Digest(), store, "1.0.0", oras.DefaultCopyOptions)
	require.NoError(t, err)

	imported, err := ImportLayout(ctx, ociDir, ImportOptions{
		Architecture:         "amd64",
		VerificationStrategy: layout.VerifyNever,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, imported.Cleanup()) })
	requireBothDuplicates(t, imported)
}
