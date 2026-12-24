// Copyright 2021 zarf authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from zarf:
// https://github.com/zarf-dev/zarf
//
// Modifications Copyright 2026 colonel-byte.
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

package coci

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/coci/layers"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	"github.com/colonel-byte/cargoship/pkg/images"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3/content"
	"github.com/oras-project/oras-go/v3/content/file"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	"github.com/zarf-dev/zarf/src/pkg/oci/spec"
	oci "github.com/zarf-dev/zarf/src/pkg/oci/v2"
	"github.com/zarf-dev/zarf/src/pkg/transform"
	"github.com/zarf-dev/zarf/src/pkg/utils"
)

var (
	// PackageAlwaysPull is a list of paths that will always be pulled from the remote repository.
	PackageAlwaysPull = []string{
		config.DistroYAML,
		config.Checksums,
		config.Bundle,
	}
)

// PullDistro pulls the package from the remote repository and saves it to the given path.
func (r *Remote) PullDistro(ctx context.Context, destinationDir string, concurrency int, layersToPull ...ocispec.Descriptor) (_ []ocispec.Descriptor, err error) {
	start := time.Now()
	// layersToPull is an explicit requirement for pulling package layers
	if len(layersToPull) == 0 {
		return nil, fmt.Errorf("no layers to pull")
	}

	if concurrency == 0 {
		concurrency = DefaultConcurrency
	}

	layerSize := spec.SumDescsSize(layersToPull)
	logger.From(ctx).Info("pulling package", "name", r.Reference().String(), "size", utils.ByteFormat(float64(layerSize), 2))

	dst, err := file.New(destinationDir)
	if err != nil {
		return nil, err
	}
	defer func(dst *file.Store) {
		err2 := dst.Close()
		err = errors.Join(err, err2)
	}(dst)

	copyOpts := r.GetDefaultCopyOpts().CopyGraphOptions
	copyOpts.Concurrency = concurrency

	// CopyLayers checks every layer against the root it was assembled from, even if the tag has moved.
	root, _, err := r.FetchRootSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	report := oci.DefaultReport(logger.From(ctx), "package pull in progress", r.Reference().String())
	if _, err = r.CopyLayers(ctx, root, layersToPull, dst, copyOpts, report); err != nil {
		return nil, err
	}
	if err := copyDuplicateLayers(destinationDir, layersToPull); err != nil {
		return nil, err
	}
	logger.From(ctx).Info("finished pulling package layers", "duration", time.Since(start).Round(time.Millisecond*100))
	return layersToPull, nil
}

// copyDuplicateLayers writes the files CopyLayers leaves out: it copies each digest once, under the
// first title it was given, so every other file holding the same bytes is copied from that one.
func copyDuplicateLayers(dir string, pulled []ocispec.Descriptor) error {
	written := map[digest.Digest]string{}
	for _, desc := range pulled {
		title := desc.Annotations[ocispec.AnnotationTitle]
		if title == "" {
			continue
		}
		// The title comes from the registry and becomes a path on this machine.
		if !layout.IsContainedPath(title) {
			return fmt.Errorf("layer %s declares the title %q, which does not stay inside the package", desc.Digest, title)
		}
		source, ok := written[desc.Digest]
		if !ok {
			written[desc.Digest] = title
			continue
		}
		if source == title {
			continue
		}
		if err := helpers.CreatePathAndCopy(filepath.Join(dir, source), filepath.Join(dir, title)); err != nil {
			return fmt.Errorf("copying %s to %s, which holds the same bytes: %w", source, title, err)
		}
	}
	return nil
}

// removeDuplicateLayers drops empty descriptors and repeats of the same file. Unlike
// spec.RemoveDuplicateDescriptors it keeps two files that hold the same bytes under different titles.
func removeDuplicateLayers(descs []ocispec.Descriptor) []ocispec.Descriptor {
	type file struct {
		digest digest.Digest
		title  string
	}
	seen := make(map[file]bool, len(descs))
	result := make([]ocispec.Descriptor, 0, len(descs))
	for _, desc := range descs {
		key := file{desc.Digest, desc.Annotations[ocispec.AnnotationTitle]}
		if spec.IsEmptyDescriptor(desc) || seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, desc)
	}
	return result
}

// AssembleLayers returns the OCI layer descriptors for the requested components.
// The include parameter specifies which layer types to return.
// All layers are included if include is empty and Metadata layers are always included
func AssembleLayers(ctx context.Context, root *ocispec.Manifest, fetcher content.Fetcher, include ...layers.LayerType) ([]ocispec.Descriptor, error) {
	if len(include) == 0 {
		include = layers.GetAllLayerTypes() //nolint:ineffassign,staticcheck
	}

	// Metadata layers are always included
	layers := make([]ocispec.Descriptor, 0)
	for _, path := range PackageAlwaysPull {
		desc := spec.LocateLayer(root, path)
		if !spec.IsEmptyDescriptor(desc) {
			layers = append(layers, desc)
		}
	}

	dis, err := FetchDistroYAML(ctx, root, fetcher)
	if err != nil {
		return nil, err
	}

	// AllImages, not imageConfig.images: a chart manifest's images are in the package
	// too, and LayersFromImages fails on a declared image whose blobs it cannot find.
	if images := dis.Spec.Config.AllImages(); len(images) > 0 {
		imageLayers, err := LayersFromImages(ctx, root, fetcher, images)
		if err != nil {
			return nil, err
		}
		layers = append(layers, imageLayers...)
	}

	if len(dis.Spec.Config.Files) > 0 {
		fileLayers, err := LayersFromFiles(ctx, root, dis.Spec.Config.Files, config.FilesDir)
		if err != nil {
			return nil, err
		}
		layers = append(layers, fileLayers...)
	}

	// A chart tarball is staged like a file and is a layer like one, so a published package
	// carries it and a pull brings it back. It is never uploaded to a host -- see
	// distro.ChartFiles -- but it still has to travel inside the package.
	if len(dis.Spec.Config.Charts) > 0 {
		chartLayers, err := LayersFromFiles(ctx, root, distro.ChartFiles(dis.Spec.Config.Charts), config.ChartsDir)
		if err != nil {
			return nil, err
		}
		layers = append(layers, chartLayers...)
	}

	if len(dis.Spec.Config.OS.Files) > 0 {
		fileLayers, err := LayersFromFiles(ctx, root, dis.Spec.Config.OS.Files, config.OSDir)
		if err != nil {
			return nil, err
		}
		layers = append(layers, fileLayers...)
	}

	if modules := dis.Spec.Config.OS.SELinux.Modules; len(modules) > 0 {
		moduleLayers, err := LayersFromFiles(ctx, root, distro.SELinuxModuleFiles(modules), config.SELinuxDir)
		if err != nil {
			return nil, err
		}
		layers = append(layers, moduleLayers...)
	}

	// Create rewrote Spec.Values to the paths it packaged the files under, so they are
	// located verbatim rather than rebuilt from an index the way Config.Files are.
	for _, path := range append([]string{dis.Spec.Values.Schema}, dis.Spec.Values.Files...) {
		if path == "" {
			continue
		}
		desc := spec.LocateLayer(root, path)
		if !spec.IsEmptyDescriptor(desc) {
			layers = append(layers, desc)
		}
	}

	return removeDuplicateLayers(layers), nil
}

// AssembleLayers returns the OCI layer descriptors for the requested components.
// The include parameter specifies which layer types to return.
// All layers are included if include is empty and Metadata layers are always included
func (r *Remote) AssembleLayers(ctx context.Context, include ...layers.LayerType) ([]ocispec.Descriptor, error) {
	root, err := r.FetchRoot(ctx)
	if err != nil {
		return nil, err
	}
	return AssembleLayers(ctx, root, r, include...)
}

// LayersFromFiles returns the file oci blob layers referenced by annotation.
func LayersFromFiles(ctx context.Context, root *ocispec.Manifest, files v1alpha1.Files, folder string) ([]ocispec.Descriptor, error) {
	layers := make([]ocispec.Descriptor, 0)

	for i, f := range files {
		path := filepath.Join(folder, strconv.Itoa(i), filepath.Base(f.Target))
		desc := spec.LocateLayer(root, path)
		if !spec.IsEmptyDescriptor(desc) {
			logger.From(ctx).Debug("found a file", "desc", desc.Digest.Encoded()[:12], "path", path)
			layers = append(layers, desc)
		}
	}

	// Remove duplicate descriptors in case of shared base layers
	return removeDuplicateLayers(layers), nil
}

// LayersFromImages returns the image blob layers referenced by imageList, selecting
// from root. fetcher reads image manifests/indexes to walk multi-arch children.
func LayersFromImages(ctx context.Context, root *ocispec.Manifest, fetcher content.Fetcher, imageList []string) ([]ocispec.Descriptor, error) {
	index, err := oci.FetchJSONFile[*ocispec.Index](ctx, fetcher, root, config.IndexPath)
	if err != nil {
		return nil, err
	}

	layers := make([]ocispec.Descriptor, 0)
	layers = append(layers, spec.LocateLayer(root, config.IndexPath), spec.LocateLayer(root, config.OCILayoutPath))

	for _, image := range imageList {
		// use docker's transform lib to parse the image ref
		// this properly mirrors the logic within create
		refInfo, err := transform.ParseImageRef(image)
		if err != nil {
			return nil, fmt.Errorf("failed to parse image ref %q: %w", image, err)
		}

		entry := helpers.Find(index.Manifests, func(layer ocispec.Descriptor) bool {
			return layer.Annotations[ocispec.AnnotationBaseImageName] == refInfo.Reference || (layer.Annotations[ocispec.AnnotationBaseImageName] == refInfo.Path+refInfo.TagOrDigest && refInfo.Host == "docker.io")
		})

		if entry.Digest == "" {
			return nil, fmt.Errorf("image %q not found in package index", refInfo.Reference)
		}

		layers = append(layers, spec.LocateLayer(root, filepath.Join(config.ImagesBlobsDir, entry.Digest.Encoded())))

		switch {
		case images.IsIndex(entry.MediaType):
			childLayers, err := layersFromIndexChildren(ctx, root, fetcher, entry)
			if err != nil {
				return nil, err
			}
			layers = append(layers, childLayers...)
		case images.IsManifest(entry.MediaType):
			manifestLayers, err := layersFromManifestChildren(ctx, root, fetcher, entry)
			if err != nil {
				return nil, err
			}
			layers = append(layers, manifestLayers...)
		default:
			return nil, fmt.Errorf("unexpected media type %q for image %s", entry.MediaType, entry.Digest)
		}
	}
	// Remove duplicate descriptors in case of shared base layers
	return removeDuplicateLayers(layers), nil
}

func layersFromManifestChildren(ctx context.Context, root *ocispec.Manifest, fetcher content.Fetcher, manifestDesc ocispec.Descriptor) ([]ocispec.Descriptor, error) {
	manifest, err := oci.FetchJSONFile[*ocispec.Manifest](ctx, fetcher, root, filepath.Join(config.ImagesBlobsDir, manifestDesc.Digest.Encoded()))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manifest %s: %w", manifestDesc.Digest, err)
	}
	layers := make([]ocispec.Descriptor, 0, len(manifest.Layers)+1)
	if manifest.Config.Digest != "" {
		layers = append(layers, spec.LocateLayer(root, filepath.Join(config.ImagesBlobsDir, manifest.Config.Digest.Encoded())))
	}
	for _, layer := range manifest.Layers {
		layers = append(layers, spec.LocateLayer(root, filepath.Join(config.ImagesBlobsDir, layer.Digest.Encoded())))
	}
	return layers, nil
}

func layersFromIndexChildren(ctx context.Context, root *ocispec.Manifest, fetcher content.Fetcher, indexDesc ocispec.Descriptor) ([]ocispec.Descriptor, error) {
	idx, err := oci.FetchJSONFile[*ocispec.Index](ctx, fetcher, root, filepath.Join(config.ImagesBlobsDir, indexDesc.Digest.Encoded()))
	if err != nil {
		return nil, fmt.Errorf("failed to fetch child index %s: %w", indexDesc.Digest, err)
	}
	layers := make([]ocispec.Descriptor, 0, len(idx.Manifests))
	for _, child := range idx.Manifests {
		layers = append(layers, spec.LocateLayer(root, filepath.Join(config.ImagesBlobsDir, child.Digest.Encoded())))
		switch {
		case images.IsIndex(child.MediaType):
			nestedLayers, err := layersFromIndexChildren(ctx, root, fetcher, child)
			if err != nil {
				return nil, err
			}
			layers = append(layers, nestedLayers...)
		case images.IsManifest(child.MediaType):
			manifestLayers, err := layersFromManifestChildren(ctx, root, fetcher, child)
			if err != nil {
				return nil, err
			}
			layers = append(layers, manifestLayers...)
		default:
			return nil, fmt.Errorf("unexpected media type %q for index child %s", child.MediaType, child.Digest)
		}
	}
	return layers, nil
}
