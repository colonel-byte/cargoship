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

package layout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/internal/cfg"
	"github.com/colonel-byte/cargoship/pkg/helmvalues"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	pkgschema "github.com/colonel-byte/cargoship/pkg/schema"
	"github.com/colonel-byte/cargoship/pkg/signing"
	"github.com/colonel-byte/cargoship/pkg/utils"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	goyaml "github.com/goccy/go-yaml"
	"github.com/k0sproject/dig"
	godigest "github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/zarf-dev/zarf/src/pkg/archive"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// Digest returns the OCI manifest digest for this package layout.
func (d *DistroLayout) Digest() string {
	return d.digest
}

// LoadFromTar unpacks the given archive (any compress/format) and loads it.
func LoadFromTar(ctx context.Context, tarPath string, opts DistroLayoutOptions) (_ *DistroLayout, err error) {
	dirPath, err := utils.MakeTempDir(config.CommonOptions.TempDirectory)
	if err != nil {
		return nil, err
	}
	// A layout that is returned is the caller's to clean up; one that is refused is nobody's.
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(dirPath))
		}
	}()
	// Decompress the archive
	err = archive.Decompress(ctx, tarPath, dirPath, archive.DecompressOpts{})
	if err != nil {
		return nil, err
	}

	distroDir, err := unwrapZarf(dirPath)
	if err != nil {
		return nil, err
	}

	// 3) Delegate to the existing LoadFromDir
	disLayout, err := LoadFromDir(ctx, distroDir, opts)
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(distroDir))
	}
	disLayout.fromZarf = distroDir != dirPath
	if disLayout.fromZarf {
		// A blob carries no mode, and an upload can copy a file's. Archive sets the same modes.
		// The directory itself stays private, as MakeTempDir made it.
		if err := errors.Join(disLayout.normalizePermissions(), os.Chmod(distroDir, helpers.ReadWriteExecuteUser)); err != nil {
			return nil, errors.Join(err, os.RemoveAll(distroDir))
		}
	}
	return disLayout, nil
}

// FromZarf reports whether the archive this was loaded from was a Zarf package holding the distro
// package, so a copy of that archive is not a distro package archive.
func (d *DistroLayout) FromZarf() bool {
	return d.fromZarf
}

// unwrapZarf turns an unpacked Zarf package that holds a distro package as an image, which is what
// ArchiveZarfPackage writes, back into that distro package. Any other directory is returned as is.
//
// Nothing here is trusted: LoadFromDir checks every file this lays out against distro.yaml.
func unwrapZarf(zarfDir string) (_ string, err error) {
	if _, err := os.Stat(filepath.Join(zarfDir, config.DistroYAML)); err == nil {
		return zarfDir, nil
	}
	if _, err := os.Stat(filepath.Join(zarfDir, "zarf.yaml")); err != nil {
		return zarfDir, nil
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(zarfDir))
	}()

	// A digest names a file here, so one that is not a digest is refused before it is a path.
	blob := func(desc ocispec.Descriptor) (string, error) {
		if err := desc.Digest.Validate(); err != nil {
			return "", fmt.Errorf("zarf package names an invalid digest %q: %w", desc.Digest, err)
		}
		return filepath.Join(zarfDir, config.ImagesBlobsDir, desc.Digest.Encoded()), nil
	}
	readJSON := func(path string, into any) error {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, into)
	}

	var index ocispec.Index
	if err := readJSON(filepath.Join(zarfDir, config.IndexPath), &index); err != nil {
		return "", fmt.Errorf("reading the zarf package's image index: %w", err)
	}
	for _, desc := range index.Manifests {
		if desc.MediaType != ocispec.MediaTypeImageManifest {
			continue
		}
		manifestPath, err := blob(desc)
		if err != nil {
			return "", err
		}
		var manifest ocispec.Manifest
		if err := readJSON(manifestPath, &manifest); err != nil {
			return "", fmt.Errorf("reading an image manifest from the zarf package: %w", err)
		}
		if manifest.Config.MediaType != CargoshipConfigMediaType {
			continue
		}

		distroDir, err := utils.MakeTempDir(config.CommonOptions.TempDirectory)
		if err != nil {
			return "", err
		}
		// Each blob is moved, not copied, so unwrapping needs no second copy of the package on disk.
		moved := map[godigest.Digest]string{}
		for _, layer := range manifest.Layers {
			title := layer.Annotations[ocispec.AnnotationTitle]
			if !IsContainedPath(title) {
				return "", errors.Join(fmt.Errorf("layer %s declares the title %q, which does not stay inside the package", layer.Digest, title), os.RemoveAll(distroDir))
			}
			target := filepath.Join(distroDir, filepath.FromSlash(title))
			source, repeat := moved[layer.Digest]
			if repeat {
				// Two files holding the same bytes share one blob.
				err = helpers.CreatePathAndCopy(source, target)
			} else if source, err = blob(layer); err == nil {
				if err = helpers.CreateParentDirectory(target); err == nil {
					err = os.Rename(source, target)
				}
				moved[layer.Digest] = target
			}
			if err != nil {
				return "", errors.Join(fmt.Errorf("laying out %s from the zarf package: %w", title, err), os.RemoveAll(distroDir))
			}
		}
		return distroDir, nil
	}
	return "", errors.New("the zarf package does not hold a cargoship package")
}

// LoadFromDir loads and validates a package from the given directory path.
func LoadFromDir(ctx context.Context, dirPath string, opts DistroLayoutOptions) (*DistroLayout, error) {
	b, err := os.ReadFile(filepath.Join(dirPath, config.DistroYAML))
	if err != nil {
		return nil, err
	}
	dis, err := cfg.ParseMultiDoc(ctx, b)
	if err != nil {
		return nil, err
	}
	disLayout := &DistroLayout{
		dirPath: dirPath,
		Distro:  dis,
	}
	err = validateDistroIntegrity(disLayout, opts.Partial)
	if err != nil {
		return nil, err
	}

	if err := disLayout.computeManifest(ctx); err != nil {
		return nil, fmt.Errorf("computing OCI manifest: %w", err)
	}

	if opts.VerificationStrategy != VerifyNever {
		verifyOptions := signing.DefaultVerifyBlobOptions()
		if opts.VerifyBlobOptions != nil {
			verifyOptions = *opts.VerifyBlobOptions
		}
		err = disLayout.VerifyPackageSignature(ctx, verifyOptions)
		if err != nil {
			// VerifyIfPossible tolerates only "nothing to verify against".
			// Tampered signatures and unsigned-with-material are always fatal.
			if opts.VerificationStrategy == VerifyIfPossible && errors.Is(err, ErrNoVerificationMaterial) {
				logger.From(ctx).Warn("package signature not verified; continuing", "reason", err.Error())
				return disLayout, nil
			}
			return nil, fmt.Errorf("signature verification failed: %w", err)
		}
	}

	return disLayout, nil
}

// Files returns a map of all the files in the package.
func (d *DistroLayout) Files() (map[string]string, error) {
	files := map[string]string{}
	err := filepath.Walk(d.dirPath, func(path string, info fs.FileInfo, _ error) error {
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(d.dirPath, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		files[path] = name
		return err
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// scratchFile matches the build scratch that cargoship v0.49.3 and older could list in checksums.txt
// and then delete. Nothing reads these paths, so a package is whole without them.
var scratchFile = regexp.MustCompile(`^([0-9]+|` + config.ImagesDir + `/` + IngestDir + `)/`)

func validateDistroIntegrity(disLayout *DistroLayout, partial bool) error {
	_, err := os.Stat(filepath.Join(disLayout.dirPath, config.DistroYAML))
	if err != nil {
		return err
	}
	_, err = os.Stat(filepath.Join(disLayout.dirPath, config.Checksums))
	if err != nil {
		return err
	}
	err = helpers.SHAsMatch(filepath.Join(disLayout.dirPath, config.Checksums), disLayout.Distro.Metadata.AggregateChecksum)
	if err != nil {
		return err
	}

	packageFiles, err := disLayout.Files()
	if err != nil {
		return err
	}
	// distro.yaml is the root of trust and is always excluded from checksums.
	delete(packageFiles, filepath.Join(disLayout.dirPath, config.DistroYAML))
	// Hardcoded exclusions for backward compatibility with packages that predate
	// the ProvenanceFiles field. These can be removed once all supported
	// package versions include ProvenanceFiles.
	delete(packageFiles, filepath.Join(disLayout.dirPath, config.Checksums))
	delete(packageFiles, filepath.Join(disLayout.dirPath, config.Bundle))
	// Remove provenance files declared in the signed distro.yaml.
	// This enables forward compatibility - new files added by future CLI versions
	// are excluded from the strict check without requiring code changes.
	if disLayout.IsSigned() {
		for _, f := range disLayout.Distro.Build.ProvenanceFiles {
			delete(packageFiles, filepath.Join(disLayout.dirPath, f))
		}
	}

	b, err := os.ReadFile(filepath.Join(disLayout.dirPath, config.Checksums))
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	for _, line := range lines {
		// If the line is empty (i.e. there is no checksum) simply skip it, this can result from a package with no images/components.
		if line == "" {
			continue
		}

		split := strings.Split(line, " ")
		if len(split) != 2 {
			return fmt.Errorf("invalid checksum line: %s", line)
		}
		sha := split[0]
		rel := split[1]
		if sha == "" || rel == "" {
			return fmt.Errorf("invalid checksum line: %s", line)
		}

		path := filepath.Join(disLayout.dirPath, rel)
		_, ok := packageFiles[path]
		if !ok && (partial || scratchFile.MatchString(rel)) {
			continue
		}
		if !ok {
			return fmt.Errorf("file %s from checksum missing in layout", rel)
		}
		err = helpers.SHAsMatch(path, sha)
		if err != nil {
			return err
		}
		delete(packageFiles, path)
	}

	if len(packageFiles) > 0 {
		filePaths := slices.Collect(maps.Keys(packageFiles))
		return fmt.Errorf("package contains additional files not present in the checksum %s", strings.Join(filePaths, ", "))
	}

	return validateDistroPaths(disLayout.Distro)
}

// validateDistroPaths checks that package config fields used as filesystem
// path components do not contain path traversal sequences or separators.
func validateDistroPaths(dis distro.Distro) error {
	if !IsCleanPath(dis.Metadata.Name) {
		return fmt.Errorf("package metadata name %q would result in an invalid path", dis.Metadata.Name)
	}
	if !IsCleanPath(dis.Metadata.Version) {
		return fmt.Errorf("package metadata version %q would result in an invalid path", dis.Metadata.Version)
	}
	// Values paths in a built package name files inside the package. Anything
	// else - an absolute path, a traversal, a URL left over from the source
	// distro.yaml - would make installing the package read, or fetch, something
	// outside it.
	for _, f := range dis.Spec.Values.Files {
		if !IsContainedPath(f) {
			return fmt.Errorf("values file %q is not contained in the package", f)
		}
	}
	if dis.Spec.Values.Schema != "" && !IsContainedPath(dis.Spec.Values.Schema) {
		return fmt.Errorf("values schema %q is not contained in the package", dis.Spec.Values.Schema)
	}
	return nil
}

// IsCleanPath returns true if s is safe to embed in a file path:
// it must not be ".." and must not contain path separators.
func IsCleanPath(s string) bool {
	return s != ".." && !strings.ContainsAny(s, `/\`)
}

// IsContainedPath returns true if s is a relative path that stays inside the
// directory it is resolved against. Unlike IsCleanPath it allows separators,
// since the paths it guards name files in nested package directories.
func IsContainedPath(s string) bool {
	if s == "" || helpers.IsURL(s) || filepath.IsAbs(s) || path.IsAbs(s) {
		return false
	}
	// A Windows volume ("C:values") is absolute on Windows only, so reject it
	// everywhere rather than let a package validate on one OS and not another.
	if strings.ContainsRune(s, ':') {
		return false
	}
	clean := path.Clean(filepath.ToSlash(s))
	return clean != ".." && !strings.HasPrefix(clean, "../")
}

// LoadValues merges the values files a package ships with, in order, then the
// given overrides, and checks the result against the package's values schema,
// then against cargoship's own schema for the cargoship key.
//
// The file paths are taken from the package's own distro.yaml, so they are
// resolved against dirPath and validated by validateDistroPaths before they get
// here. Overrides come from outside the package - a cluster inventory, say - so
// they are merged before the schema check, not after: an override that breaks
// the schema has to fail as loudly as a bad values file would.
func LoadValues(ctx context.Context, dirPath string, vals distro.Values, overrides ...map[string]any) (_ map[string]any, err error) {
	// LoadFiles would make its own temp directory under $TMPDIR, which a library consumer with a
	// read-only root filesystem cannot write to. Creating it here puts the downloaded values files
	// under the configured base, and keeps the removal LoadFiles skips for a caller-owned dir.
	tmpDir, err := utils.MakeTempDir(config.CommonOptions.TempDirectory)
	if err != nil {
		return nil, fmt.Errorf("unable to create a temp dir for values files: %w", err)
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(tmpDir))
	}()

	merged, err := helmvalues.LoadFiles(ctx, dirPath, tmpDir, vals.Files)
	if err != nil {
		return nil, fmt.Errorf("unable to read values files: %w", err)
	}
	for _, o := range overrides {
		merged = helmvalues.MergeValues(merged, o)
	}
	if vals.Schema != "" {
		schema, err := helmvalues.LoadSchema(filepath.Join(dirPath, filepath.FromSlash(vals.Schema)))
		if err != nil {
			return nil, fmt.Errorf("unable to read values schema: %w", err)
		}
		if err := schema.Validate(merged); err != nil {
			return nil, fmt.Errorf("values do not satisfy the schema: %w", err)
		}
	}
	// Cargoship's own schema for the key it reads, checked whether or not the package has a schema.
	if err := pkgschema.ValidateValues(merged); err != nil {
		return nil, fmt.Errorf("values under .%s do not satisfy cargoship's own schema for them: %w", distrocfg.CargoshipValuesKey, err)
	}
	return merged, nil
}

// ApplyValues projects the resolved values onto the package's engine
// configuration: it renders the templates the configuration contains, then
// follows the mappings the package declares.
//
// The engine configuration is what the package ships; templates and mappings
// decide which parts of it a cluster is allowed to move. A mapping moves one
// leaf and is the right tool when that is all a knob does; a template can also
// decide whether a block is written at all. Doing both here, once, keeps every
// phase reading a single already-resolved engine configuration, and puts the
// result ahead of the install-time check that drops engine config keys the
// distro version does not recognize.
//
// Rendering happens before the mappings, not after, so that the text being
// executed is the text the package author wrote. A value that arrives from a
// cluster inventory and happens to contain "{{" is written through as the
// characters it is.
func (d *DistroLayout) ApplyValues(values map[string]any, cluster ClusterFacts) error {
	if d.Distro.Spec.Config.Engine == nil {
		d.Distro.Spec.Config.Engine = dig.Mapping{}
	}

	rendered, err := helmvalues.EvaluateValuesTemplates(d.Distro.Spec.Config.Engine, templateData(values, cluster))
	if err != nil {
		return fmt.Errorf("unable to render the engine configuration: %w", err)
	}
	engine, ok := rendered.(dig.Mapping)
	if !ok {
		return fmt.Errorf("rendering the engine configuration produced a %T, expected a mapping", rendered)
	}
	d.Distro.Spec.Config.Engine = engine

	for _, m := range d.Distro.Spec.Values.Mappings {
		if _, err := helmvalues.ApplyMapping(d.Distro.Spec.Config.Engine, values, m.Source, m.Target); err != nil {
			return fmt.Errorf("unable to apply values mapping: %w", err)
		}
	}
	// Rendering and mappings both write plain maps, so every branch they walked
	// through is now a map[string]any rather than the dig.Mapping the package
	// decoded into. Dup puts those branches back, because dig's DigMapping
	// replaces a value that is not a Mapping with an empty one instead of
	// reading it -- the engine manifest section would come back empty for a
	// caller that reached it without duplicating the configuration first.
	d.Distro.Spec.Config.Engine = d.Distro.Spec.Config.Engine.Dup()

	// A chart's values are templated for the same reason an engine manifest entry's are, and
	// are rendered here rather than in the loop above because `.spec.config.charts` is a typed
	// list: EvaluateValuesTemplates walks mappings, slices and strings, not struct fields.
	// Nothing else about a chart entry renders -- its source and checksum were spent when the
	// package was built, so a template in one would name bytes that are not in the package.
	for i := range d.Distro.Spec.Config.Charts {
		chart := &d.Distro.Spec.Config.Charts[i]
		if chart.Values == nil {
			continue
		}
		rendered, err := helmvalues.EvaluateValuesTemplates(chart.Values, templateData(values, cluster))
		if err != nil {
			return fmt.Errorf("unable to render the values of chart %s: %w", chart.Name, err)
		}
		chart.Values = rendered
	}

	return nil
}

// RenderFiles renders, in place in the extracted package, the contents of every file the
// package marked as a template.
//
// Doing it here rather than inside an upload phase keeps it to a single pass. The package
// is extracted and its checksums verified by the time a caller has a DistroLayout, and both
// the generic upload phase and the per-profile one read these same staged paths afterwards.
// Writing the result back over the staged file also keeps each file at the index it was
// packaged under, which is the directory name those phases rebuild the path from.
//
// Templating is opt-in per file because most of what a package ships is a tarball or an
// RPM, and a template pass over one of those would either corrupt it or fail on a brace
// that happens to appear in the middle of a binary.
func (d *DistroLayout) RenderFiles(ctx context.Context, values map[string]any, cluster ClusterFacts) error {
	render := func(dir string, files v1alpha1.Files) error {
		for i, f := range files {
			if f == nil || !f.IsTemplate() {
				continue
			}
			staged := filepath.Join(d.dirPath, dir, strconv.Itoa(i), filepath.Base(f.Target))
			raw, err := os.ReadFile(staged)
			if err != nil {
				return fmt.Errorf("unable to read %s for templating: %w", f.Target, err)
			}
			out, err := helmvalues.RenderTemplate(string(raw), templateData(values, cluster))
			if err != nil {
				return fmt.Errorf("unable to render %s: %w", f.Target, err)
			}
			if out == string(raw) {
				continue
			}
			info, err := os.Stat(staged)
			if err != nil {
				return fmt.Errorf("unable to stat %s: %w", f.Target, err)
			}
			if err := os.WriteFile(staged, []byte(out), info.Mode().Perm()); err != nil {
				return fmt.Errorf("unable to write the rendered %s: %w", f.Target, err)
			}
			logger.From(ctx).Debug("rendered package file", "target", f.Target, "staged", staged)
		}
		return nil
	}

	if err := render(config.FilesDir, d.Distro.Spec.Config.Files); err != nil {
		return err
	}
	return render(config.OSDir, d.Distro.Spec.Config.OS.Files)
}

// ClusterFacts is what a package's templates may read about the cluster being installed,
// under the .Cluster root. It is deliberately a handful of named fields rather than the
// inventory itself: every field here is a name a package author writes into a manifest and
// cannot be renamed afterwards without breaking their package, so each one is a decision.
//
// A control-plane VIP is why it exists. kube-vip advertises an address that cargoship
// already knows - the inventory's spec.config.loadbalancer, which is what joining
// controllers point `server:` at and what goes into the API server's tls-san - and a
// package that had to be told it again in its own values would be one address written
// twice, with nothing reconciling the two. The failure that invites is quiet: a cluster
// bootstraps on controller one and the join fails on controller two.
type ClusterFacts struct {
	// LoadBalancer is the inventory's spec.config.loadbalancer: the address clients and
	// joining nodes use to reach the control plane.
	LoadBalancer string
}

// templateRoot is the .Cluster root as a map, holding only the facts the inventory set.
//
// A map rather than the struct, because an unset fact has to be a missing key: that is
// what RenderTemplate rejects by name, so a manifest interpolating a VIP the inventory
// never set gets an error naming the file instead of shipping a blank address. The
// alternative - a struct with a zero string - renders empty and installs.
//
// `{{ if .Cluster.LoadBalancer }}` and `{{ with }}` still read a fact that is absent, so a
// template can keep a cluster fact optional; see the noValue comment in pkg/helmvalues.
func (f ClusterFacts) templateRoot() map[string]any {
	root := map[string]any{}
	if f.LoadBalancer != "" {
		root["LoadBalancer"] = f.LoadBalancer
	}
	return root
}

// LoadCharts reads each chart's tarball out of the extracted package into Chart.Content, which
// is what the HelmChart resource carries.
//
// It is read once here rather than per host, because the bytes are the same for every
// controller and a chart is the one thing cargoship delivers through the API server instead of
// over SSH -- so there is no upload phase to hang it off. A gated-off chart is skipped: its
// resource is never written, so its bytes are never wanted, and reading them would be the only
// reason the package's size mattered to a cluster that asked for none of it.
func (d *DistroLayout) LoadCharts(ctx context.Context) error {
	for i := range d.Distro.Spec.Config.Charts {
		chart := &d.Distro.Spec.Config.Charts[i]
		if !chart.Deliver {
			continue
		}
		staged := filepath.Join(d.dirPath, config.ChartsDir, strconv.Itoa(i), chart.TarballName())
		content, err := os.ReadFile(staged)
		if err != nil {
			return fmt.Errorf("unable to read the tarball of chart %s: %w", chart.Name, err)
		}
		chart.Content = content
		logger.From(ctx).Debug("read chart from package", "chart", chart.Name, "staged", staged, "bytes", len(content))
	}
	return nil
}

// templateData is what a package's templates are evaluated against. Values are
// namespaced under .Values, the spelling ZEP-0021 and Helm charts both use, and
// what cargoship knows about the cluster under .Cluster.
func templateData(values map[string]any, cluster ClusterFacts) map[string]any {
	return map[string]any{"Values": values, "Cluster": cluster.templateRoot()}
}

// Values returns the merged, schema-checked values the package was built with,
// with any overrides applied on top.
func (d *DistroLayout) Values(ctx context.Context, overrides ...map[string]any) (map[string]any, error) {
	return LoadValues(ctx, d.dirPath, d.Distro.Spec.Values, overrides...)
}

// normalizePermissions canonicalizes file and directory permissions in the
// package layout so archives produced from different sources (build vs pull)
// use consistent modes. A registry layer carries no mode, so what is executable
// in a pulled package comes from the definition.
func (d *DistroLayout) normalizePermissions() error {
	executable := map[string]bool{}
	for dir, files := range map[string]v1alpha1.Files{
		config.FilesDir: d.Distro.Spec.Config.Files,
		config.OSDir:    d.Distro.Spec.Config.OS.Files,
	} {
		for i, f := range files {
			if f != nil && f.Executable {
				executable[filepath.Join(d.dirPath, dir, strconv.Itoa(i), filepath.Base(f.Target))] = true
			}
		}
	}

	return filepath.WalkDir(d.dirPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip symlinks; not currently used in packages, but avoid mutating targets.
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil
		}

		// Directories and executable files are normalized to 0755 (rwxr-xr-x);
		// every other regular file is normalized to 0644 (rw-r--r--).
		mode := os.FileMode(helpers.ReadAllWriteUser)
		if entry.IsDir() {
			mode = helpers.ReadExecuteAllWriteUser
		} else {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if executable[path] || info.Mode().Perm()&0111 != 0 {
				mode = helpers.ReadExecuteAllWriteUser
			}
		}
		return os.Chmod(path, mode)
	})
}

// IsSigned returns true if the package is signed.
// It first checks the package metadata (Build.Signed), then falls back to
// checking for the presence of a signature file for backward compatibility.
func (d *DistroLayout) IsSigned() bool {
	// Check metadata first (authoritative source)
	if d.Distro.Build.Signed != nil {
		return *d.Distro.Build.Signed
	}

	return false
}

// SignOptions carries the signing configuration. zarf v0.87.0 dropped
// signing.SignBlobOptions.Keyless and its ShouldSign method, so cargoship owns the
// signing gate.
type SignOptions struct {
	signing.SignBlobOptions
}

// ShouldSign returns true if a signing key is configured. A cosign keypair is the
// only signing method; KeyRef is included for backward compatibility and is synced
// to Key in signing.CosignSignBlobWithOptions.
func (opts SignOptions) ShouldSign() bool {
	return opts.Key != "" || opts.KeyRef != "" //nolint:staticcheck // KeyRef is deprecated upstream but still honored here
}

// SignPackage signs the zarf package using cosign with the provided options.
// If the options do not indicate signing should be performed (no key material configured),
// this is a no-op and returns nil.
func (d *DistroLayout) SignPackage(ctx context.Context, opts SignOptions) (err error) {
	// This function updates in-memory state (Signed, ProvenanceFiles, VersionRequirements),
	// writes a signed zarf.yaml to a temp file, then renames the temp files into place.
	// A defer rolls back in-memory state on any error; disk state is restored best-effort
	// if a rename partially succeeds before a later rename fails.

	l := logger.From(ctx)

	// Check if signing should be performed based on the options
	// this is a no-op as there may be many different ways to sign
	// input validation should be performed in the calling function
	if !opts.ShouldSign() {
		l.Info("skipping package signing (no signing key material configured)")
		return nil
	}
	// Validate package layout state
	if d.dirPath == "" {
		return errors.New("invalid package layout: dirPath is empty")
	}
	if info, err := os.Stat(d.dirPath); err != nil {
		return fmt.Errorf("invalid package layout directory: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("invalid package layout: %s is not a directory", d.dirPath)
	}

	// Verify distro.yaml exists before signing
	distroYAMLPath := filepath.Join(d.dirPath, config.DistroYAML)
	if _, err := os.Stat(distroYAMLPath); err != nil {
		return fmt.Errorf("cannot access %s for signing: %w", config.DistroYAML, err)
	}

	// Save the original signed state in case we need to rollback
	var originalSigned *bool
	if d.Distro.Build.Signed != nil {
		val := *d.Distro.Build.Signed
		originalSigned = &val
	}

	// Create temporary directory for signing
	tmpDir, err := utils.MakeTempDir(config.CommonOptions.TempDirectory)
	if err != nil {
		return fmt.Errorf("failed to create temp directory for signing: %w", err)
	}
	defer func() {
		err = errors.Join(err, os.RemoveAll(tmpDir))
	}()

	tmpDistroYAMLPath := filepath.Join(tmpDir, config.DistroYAML)
	tmpBundlePath := filepath.Join(tmpDir, config.Bundle)

	// Update in-memory state
	signed := true
	d.Distro.Build.Signed = &signed

	originalProvenanceFiles := slices.Clone(d.Distro.Build.ProvenanceFiles)

	// Consolidated in-memory rollback - fires on any error exit via named return.
	defer func() {
		if err != nil {
			d.Distro.Build.Signed = originalSigned
			d.Distro.Build.ProvenanceFiles = originalProvenanceFiles
		}
	}()

	// Marshal package with signed:true
	b, err := goyaml.Marshal(d.Distro)
	if err != nil {
		return fmt.Errorf("failed to marshal package for signing: %w", err)
	}

	// Write to temporary file
	if err = os.WriteFile(tmpDistroYAMLPath, b, helpers.ReadWriteUser); err != nil {
		return fmt.Errorf("failed to write temp %s: %w", config.DistroYAML, err)
	}

	signOpts := opts

	actualBundlePath := filepath.Join(d.dirPath, config.Bundle)
	signOpts.BundlePath = actualBundlePath

	if err = signOpts.CheckOverwrite(ctx); err != nil {
		return err
	}

	signOpts.BundlePath = tmpBundlePath

	// Perform the signing operation on the temp file
	l.Debug("signing package", "source", tmpDistroYAMLPath, "bundle", tmpBundlePath)
	if _, err = signing.CosignSignBlobWithOptions(ctx, tmpDistroYAMLPath, signOpts.SignBlobOptions); err != nil {
		return fmt.Errorf("failed to sign package: %w", err)
	}

	// Read original distro.yaml bytes for disk rollback if a subsequent rename fails.
	originalDistroYAMLBytes, err := os.ReadFile(distroYAMLPath)
	if err != nil {
		return fmt.Errorf("failed to read %s before rename: %w", config.DistroYAML, err)
	}

	// Atomically replace the actual files. On partial failure, restore disk state.
	if err = os.Rename(tmpDistroYAMLPath, distroYAMLPath); err != nil {
		return fmt.Errorf("failed to update %s after signing: %w", config.DistroYAML, err)
	}

	if err = os.Rename(tmpBundlePath, actualBundlePath); err != nil {
		if writeErr := os.WriteFile(distroYAMLPath, originalDistroYAMLBytes, helpers.ReadWriteUser); writeErr != nil {
			l.Warn("failed to restore original distro.yaml after bundle rename failure", "error", writeErr)
		}
		return fmt.Errorf("failed to move bundle after signing: %w", err)
	}

	if info, bundleErr := signing.ReadBundleInfo(actualBundlePath); bundleErr == nil {
		if info.Identity != "" {
			l.Info("keyless signed package", "identity", info.Identity, "issuer", info.Issuer)
		}
	} else {
		l.Debug("could not read bundle info after signing", "error", bundleErr)
	}

	if err := d.computeManifest(ctx); err != nil {
		return fmt.Errorf("recomputing OCI manifest after signing: %w", err)
	}

	l.Info("package signed successfully")
	return nil
}

// VerifyPackageSignature verifies the package signature
func (d *DistroLayout) VerifyPackageSignature(ctx context.Context, opts signing.VerifyBlobOptions) error {
	l := logger.From(ctx)
	l.Debug("verifying package signature")

	// Validate package layout state
	if d.dirPath == "" {
		return errors.New("invalid package layout: dirPath is empty")
	}
	if info, err := os.Stat(d.dirPath); err != nil {
		return fmt.Errorf("invalid package layout directory: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("invalid package layout: %s is not a directory", d.dirPath)
	}

	// Sync the deprecated KeyRef alias before computing hasKey so callers using
	// only KeyRef are not rejected for missing material. CosignVerifyBlobWithOptions
	// emits the deprecation warning when invoked.
	if opts.Key == "" && opts.KeyRef != "" { //nolint:staticcheck // intentional read of deprecated alias for migration sync
		opts.Key = opts.KeyRef //nolint:staticcheck // intentional read of deprecated alias for migration sync
	}

	hasKey := opts.Key != ""

	// Handle the case where the package is not signed
	if !d.IsSigned() {
		if hasKey {
			// Providing a key implies expecting a signature - always fatal.
			return errors.New("a public key was provided but the package is not signed")
		}
		return fmt.Errorf("package is not signed - verification cannot be performed: %w", ErrNoVerificationMaterial)
	}

	// Check for bundle format signature (preferred). Parse it once for both method
	// detection (fast-fail below) and the verify path.
	bundlePath := filepath.Join(d.dirPath, config.Bundle)
	bundleInfo, bundleErr := signing.ReadBundleInfo(bundlePath)
	hasBundleInfo := bundleErr == nil

	// Fail fast with a method-specific message rather than letting the key verifier
	// report a mismatch it cannot explain.
	if hasBundleInfo && bundleInfo.Method == signing.SigningMethodKeyless {
		return fmt.Errorf(
			"package was signed with the keyless (Fulcio) method, which cargoship can no longer verify - re-sign it with a cosign keypair, or see https://github.com/colonel-byte/cargoship/issues/848: %w",
			ErrNoVerificationMaterial,
		)
	}

	if !hasKey {
		return fmt.Errorf("package is signed but no public key was provided (--key): %w", ErrNoVerificationMaterial)
	}

	if !hasBundleInfo {
		if !errors.Is(bundleErr, os.ErrNotExist) {
			return fmt.Errorf("error checking bundle signature: %w", bundleErr)
		}
		return fmt.Errorf("package is signed but carries no %s bundle to verify against: %w", config.Bundle, ErrNoVerificationMaterial)
	}

	opts.BundlePath = bundlePath
	DistroYAMLPath := filepath.Join(d.dirPath, config.DistroYAML)
	return signing.CosignVerifyBlobWithOptions(ctx, DistroYAMLPath, opts)
}
