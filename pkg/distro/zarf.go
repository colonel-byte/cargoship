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
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/coci"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	"github.com/colonel-byte/cargoship/pkg/packager/assemble"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/colonel-byte/cargoship/pkg/utils"
	goyaml "github.com/goccy/go-yaml"
	"github.com/opencontainers/image-spec/specs-go"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3"
	"github.com/oras-project/oras-go/v3/content"
	orasoci "github.com/oras-project/oras-go/v3/content/oci"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	zconfig "github.com/zarf-dev/zarf/src/config"
	"github.com/zarf-dev/zarf/src/pkg/archive"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// zarfImageHost stands in for a registry in the image names of a package that was never published.
// Zarf replaces the host with its own registry's on deploy, so nothing contacts it.
const zarfImageHost = "cargoship.local"

// ZarfPackageFor returns a Zarf package that lists a distro package's manifests as images, which is
// what puts the package in a Zarf registry and keeps it through a `zarf tools registry prune`.
func ZarfPackageFor(repository, tag string, images []string) v1beta1.Package {
	component := v1beta1.Component{Name: "distro"}
	for _, image := range images {
		component.Images = append(component.Images, v1beta1.Image{Name: image})
	}
	return v1beta1.Package{
		APIVersion: v1beta1.APIVersion,
		Kind:       v1beta1.ZarfPackageConfig,
		Metadata: v1beta1.PackageMetadata{
			Name:    "distro-" + path.Base(repository),
			Version: tag,
		},
		Components: []v1beta1.Component{component},
	}
}

// ArchiveZarfPackage writes a built Zarf package holding disLayout to outputDir, using no network,
// and returns its path. Deploying it leaves in the Zarf registry the tags a publish would.
//
// arch is the architecture of the Zarf cluster, which Zarf checks on deploy. Empty takes the first
// the distro package covers.
func ArchiveZarfPackage(ctx context.Context, disLayout *layout.DistroLayout, arch, outputDir string) (_ string, err error) {
	arches := disLayout.Distro.Arches()
	if len(arches) == 0 {
		return "", errors.New("package records no architecture, cannot write a zarf package")
	}
	if arch == "" {
		arch = string(arches[0])
	}
	ref, err := coci.ReferenceFromMetadataWithOptions(zarfImageHost, disLayout.Distro, coci.ReferenceFromMetadataOptions{})
	if err != nil {
		return "", err
	}

	buildDir, err := utils.MakeTempDir(config.CommonOptions.TempDirectory)
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(buildDir))
	}()

	images, err := writeZarfImages(ctx, disLayout, ref.String(), filepath.Join(buildDir, config.ImagesDir))
	if err != nil {
		return "", err
	}

	checksums, aggregate, err := assemble.Checksums(buildDir)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(buildDir, config.Checksums), []byte(checksums), helpers.ReadWriteUser); err != nil {
		return "", err
	}

	pkg := ZarfPackageFor(disLayout.Distro.Metadata.Name, disLayout.Distro.Metadata.Version, images)
	pkg.Metadata.Architecture = arch
	signed := false
	pkg.Build = v1beta1.BuildData{
		Architecture:      arch,
		Timestamp:         disLayout.Distro.Build.Timestamp,
		Version:           "cargoship/" + zconfig.CLIVersion,
		Signed:            &signed,
		ProvenanceFiles:   []string{config.Checksums},
		AggregateChecksum: aggregate,
	}
	b, err := goyaml.Marshal(pkg)
	if err != nil {
		return "", fmt.Errorf("could not marshal the zarf package: %w", err)
	}
	definition := filepath.Join(buildDir, "zarf.yaml")
	if err := os.WriteFile(definition, b, helpers.ReadWriteUser); err != nil {
		return "", err
	}

	// The name zarf itself gives a package.
	tarball := filepath.Join(outputDir, fmt.Sprintf("zarf-package-%s-%s-%s.tar.zst", pkg.Metadata.Name, arch, pkg.Metadata.Version))
	if err := os.Remove(tarball); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	logger.From(ctx).Info("writing zarf package to disk", "path", tarball)
	members := []string{definition, filepath.Join(buildDir, config.Checksums), filepath.Join(buildDir, config.ImagesDir)}
	if err := archive.Compress(ctx, members, tarball, archive.CompressOpts{}); err != nil {
		return "", fmt.Errorf("unable to write the zarf package: %w", err)
	}
	return tarball, nil
}

// writeZarfImages writes disLayout to an OCI layout at dir under the tags PushPackage gives it: the
// index at ref, and the manifest at <ref>-<arch>. It returns those names.
func writeZarfImages(ctx context.Context, disLayout *layout.DistroLayout, ref, dir string) ([]string, error) {
	store, err := orasoci.NewWithContext(ctx, dir)
	if err != nil {
		return nil, err
	}
	manifest, err := oras.Copy(ctx, disLayout, disLayout.Digest(), store, "", oras.DefaultCopyOptions)
	if err != nil {
		return nil, fmt.Errorf("copying the package into an image layout: %w", err)
	}

	index := ocispec.Index{
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageIndex,
	}
	names := []string{ref}
	for _, arch := range disLayout.Distro.Arches() {
		platform := coci.PlatformForArch(string(arch))
		index.Manifests = append(index.Manifests, ocispec.Descriptor{
			MediaType: manifest.MediaType,
			Digest:    manifest.Digest,
			Size:      manifest.Size,
			Platform:  &platform,
		})
		name := fmt.Sprintf("%s-%s", ref, arch)
		if err := tagZarfImage(ctx, store, manifest, name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}

	b, err := json.Marshal(index)
	if err != nil {
		return nil, err
	}
	desc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageIndex, b)
	if err := store.Push(ctx, desc, bytes.NewReader(b)); err != nil {
		return nil, err
	}
	return names, tagZarfImage(ctx, store, desc, ref)
}

// tagZarfImage names desc in the store's index with both annotations zarf looks an image up by.
func tagZarfImage(ctx context.Context, store *orasoci.Store, desc ocispec.Descriptor, name string) error {
	desc.Annotations = map[string]string{
		ocispec.AnnotationRefName:       name,
		ocispec.AnnotationBaseImageName: name,
	}
	return store.Tag(ctx, desc, name)
}
