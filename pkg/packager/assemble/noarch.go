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

package assemble

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/colonel-byte/cargoship/api"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/pkg/coci"
	"github.com/colonel-byte/cargoship/pkg/contentstore"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	"github.com/colonel-byte/cargoship/pkg/images"
)

// platformCopies maps a noarch entry to one copy per architecture its source offers: the first is staged, the rest compared.
type platformCopies map[*v1alpha1.File][]*v1alpha1.File

// newPlatformCopies expands the noarch entries of lists. Only an oci:// source can hold more than one platform.
func newPlatformCopies(ctx context.Context, targets api.Arches, store ContentStore, ociOpts ociOptions, lists ...[]*v1alpha1.File) (platformCopies, error) {
	copies := platformCopies{}
	for _, list := range lists {
		for _, file := range list {
			if file == nil || fileArch(*file) != string(api.ArchNone) || !helpers.IsOCIURL(file.Source) {
				continue
			}
			arches, err := noarchPlatforms(ctx, *file, targets, store, ociOpts)
			if err != nil {
				return nil, fmt.Errorf("unable to read the platforms of %s: %w", file, err)
			}
			for _, arch := range arches {
				c := *file
				c.Selector.Arch = api.Arches{arch}
				copies[file] = append(copies[file], &c)
			}
		}
	}
	return copies, nil
}

// noarchPlatforms lists the targets file's source has a platform for. None means nothing to compare, so the entry stays noarch.
func noarchPlatforms(ctx context.Context, file v1alpha1.File, targets api.Arches, store ContentStore, ociOpts ociOptions) (api.Arches, error) {
	req := contentstore.FileRequest{Source: file.Source, Arch: string(api.ArchNone), Layer: file.Layer}
	held := false
	if store != nil {
		var err error
		if _, held, err = store.File(req); err != nil {
			return nil, err
		}
	}

	var arches api.Arches
	if held {
		// Only what the store holds is compared, so a partial store still builds offline.
		for _, arch := range targets {
			req.Arch = string(arch)
			_, ok, err := store.File(req)
			if err != nil {
				return nil, err
			}
			if ok {
				arches = append(arches, arch)
			}
		}
	} else {
		source := file.Source
		if rewritten, _, ok := images.ApplyOverride(strings.TrimPrefix(source, helpers.OCIURLPrefix), ociOpts.RegistryOverrides); ok {
			source = helpers.OCIURLPrefix + rewritten
		}
		platforms, err := coci.FileArches(ctx, source, ociOpts.FileOptions)
		if err != nil {
			return nil, err
		}
		for _, arch := range targets {
			if slices.ContainsFunc(platforms, func(p coci.ArtifactPlatform) bool { return p.Arch == string(arch) }) {
				arches = append(arches, arch)
			}
		}
	}
	if len(arches) == 0 {
		return api.Arches{api.ArchNone}, nil
	}
	return arches, nil
}

// planned returns list with each noarch entry replaced by its copies, which is what the extractor has to plan for.
func (p platformCopies) planned(list []*v1alpha1.File) []*v1alpha1.File {
	var out []*v1alpha1.File
	for _, file := range list {
		if copies, ok := p[file]; ok {
			out = append(out, copies...)
			continue
		}
		out = append(out, file)
	}
	return out
}

// staged returns the entry to stage for file.
func (p platformCopies) staged(file *v1alpha1.File) v1alpha1.File {
	if copies, ok := p[file]; ok {
		return *copies[0]
	}
	return *file
}

// compare refuses a noarch entry whose platforms do not all hold the file staged at buildPath.
// grab stages one entry under the directory it is given, the way the build staged the first.
func (p platformCopies) compare(file *v1alpha1.File, resourceType, buildPath string, idx int, grab func(dir string, file v1alpha1.File) error) (err error) {
	copies := p[file]
	if len(copies) < 2 {
		return nil
	}
	rel := filepath.Join(resourceType, strconv.Itoa(idx), filepath.Base(file.Target))
	want, err := helpers.GetSHA256OfFile(filepath.Join(buildPath, rel))
	if err != nil {
		return err
	}
	// Outside buildPath, which is walked for the package checksums.
	scratch, err := os.MkdirTemp("", "cargoship-noarch-")
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(scratch))
	}()

	first := fileArch(*copies[0])
	for _, other := range copies[1:] {
		arch := fileArch(*other)
		dir := filepath.Join(scratch, arch)
		if err := grab(dir, *other); err != nil {
			return fmt.Errorf("unable to confirm the %s copy is the same as the %s one: %w", arch, first, err)
		}
		got, err := helpers.GetSHA256OfFile(filepath.Join(dir, rel))
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("%s differs between %s and %s, so it cannot be treated as %s", file.Source, first, arch, api.ArchNone)
		}
	}
	return nil
}
