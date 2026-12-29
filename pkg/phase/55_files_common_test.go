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

package phase

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/api"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/config"
	hostos "github.com/colonel-byte/cargoship/types/os"
	"github.com/k0sproject/rig/v2/remotefs"
	"github.com/stretchr/testify/require"
)

// newDistroFile is a binary-package file for one architecture. An empty arch leaves the selector
// open, which is how a file that applies to every architecture is written.
func newDistroFile(target string, arch api.Arch) *v1alpha1.File {
	f := &v1alpha1.File{Target: target}
	f.Selector.Package = "binary"
	if arch != "" {
		f.Selector.Arch = api.Arches{arch}
	}
	return f
}

// newFileUploader builds an UploadFilesCommon over the given package files. TempDirectory is a
// scratch directory rather than a real package layout: the selection code only joins paths against
// it, and the chtimes call on a file that is not there logs rather than fails.
func newFileUploader(t *testing.T, files ...*v1alpha1.File) *UploadFilesCommon {
	t.Helper()

	p := &UploadFilesCommon{}
	p.SetManager(&Manager{TempDirectory: t.TempDir()})
	p.distroFiles = files

	return p
}

func TestProfileFilesForArchSelectsByArch(t *testing.T) {
	p := newFileUploader(t,
		newDistroFile("/usr/bin/k3s-amd64", api.ArchAMD64),
		newDistroFile("/usr/bin/k3s-arm64", api.ArchARM64),
		newDistroFile("/etc/k3s/config.yaml", ""),
	)

	got := p.profileFilesForArch(context.Background(), "binary", cluster.RoleController, api.ArchARM64)

	require.Equal(t, []string{"k3s-arm64", "config.yaml"}, fileNames(got),
		"an arm64 host takes its own binary and the file that selects no architecture")
}

// TestProfileFilesForArchCarriesOwnershipAndDirectoryMode is distroFilesFor's ownership test for the os file list.
func TestProfileFilesForArchCarriesOwnershipAndDirectoryMode(t *testing.T) {
	owned := newDistroFile("/etc/k3s/config.yaml", "")
	owned.User = "engine"
	owned.Group = "wheel"
	owned.DirPermString = "0750"
	p := newFileUploader(t, owned)

	got := p.profileFilesForArch(context.Background(), "binary", cluster.RoleController, api.ArchAMD64)

	require.Len(t, got, 1)
	require.Equal(t, "engine:wheel", got[0].Owner())
	require.Equal(t, "0750", got[0].DirPermString)
}

// TestProfileFilesForArchKeepsTheAssembledIndex is the regression test for the invariant that makes
// architecture selection subtle: a file's position in the package's file list is the name of the
// directory it was assembled into, so skipping one must not renumber the files after it.
func TestProfileFilesForArchKeepsTheAssembledIndex(t *testing.T) {
	p := newFileUploader(t,
		newDistroFile("/usr/bin/first", api.ArchAMD64),
		newDistroFile("/usr/bin/second", api.ArchAMD64),
		newDistroFile("/usr/bin/third", api.ArchARM64),
	)

	got := p.profileFilesForArch(context.Background(), "binary", cluster.RoleController, api.ArchARM64)

	require.Len(t, got, 1)
	require.Equal(t, "2", filepath.Base(filepath.Dir(got[0].LocalSource.Path)),
		"third is the third file in the package, so it was assembled into directory 2 regardless of what was skipped")
}

func TestProfileFilesForArchStillSelectsByProfile(t *testing.T) {
	worker := newDistroFile("/usr/bin/agent", api.ArchAMD64)
	worker.Selector.Profile = cluster.RoleWorker

	p := newFileUploader(t, worker, newDistroFile("/usr/bin/server", api.ArchAMD64))

	require.Equal(t, []string{"server"},
		fileNames(p.profileFilesForArch(context.Background(), "binary", cluster.RoleController, api.ArchAMD64)))
	require.Equal(t, []string{"agent", "server"},
		fileNames(p.profileFilesForArch(context.Background(), "binary", cluster.RoleWorker, api.ArchAMD64)))
}

func TestGetProfileFilesGroupsByTheArchesInTheCluster(t *testing.T) {
	p := newFileUploader(t,
		newDistroFile("/usr/bin/k3s-amd64", api.ArchAMD64),
		newDistroFile("/usr/bin/k3s-arm64", api.ArchARM64),
	)
	p.control = cluster.Hosts{newDetectedHost(t, "amd64")}
	p.workers = cluster.Hosts{newDetectedHost(t, "arm64"), newDetectedHost(t, "arm64")}

	got := p.getProfileFiles(context.Background(), "binary", cluster.RoleController)

	require.Len(t, got, 2, "each architecture in the cluster is keyed once, however many hosts run it")
	require.Equal(t, []string{"k3s-amd64"}, fileNames(got[api.ArchAMD64]))
	require.Equal(t, []string{"k3s-arm64"}, fileNames(got[api.ArchARM64]))
}

// TestGetProfileFilesSkipsAnArchNoHostRuns keeps a package that carries several architectures from
// building file sets for hosts the cluster does not have.
func TestGetProfileFilesSkipsAnArchNoHostRuns(t *testing.T) {
	p := newFileUploader(t,
		newDistroFile("/usr/bin/k3s-amd64", api.ArchAMD64),
		newDistroFile("/usr/bin/k3s-arm64", api.ArchARM64),
	)
	p.control = cluster.Hosts{newDetectedHost(t, "amd64")}

	got := p.getProfileFiles(context.Background(), "binary", cluster.RoleController)

	require.Len(t, got, 1)
	require.Contains(t, got, api.ArchAMD64)
}

func TestFilesForPicksTheHostArchitecture(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{
		api.ArchAMD64: {{Name: "k3s-amd64"}},
		api.ArchARM64: {{Name: "k3s-arm64"}},
	}

	got, err := p.filesFor(byArch, newDetectedHost(t, "arm64"))

	require.NoError(t, err)
	require.Equal(t, []string{"k3s-arm64"}, fileNames(got))
}

// TestFilesForWithoutAnArchitectureFails covers a host running an architecture cargoship cannot
// parse. Returning no files instead would upload nothing and record no engine manifest, which
// cleanStaleUploads reads as a version that dropped those files and deletes the engine binaries
// the host is running.
func TestFilesForWithoutAnArchitectureFails(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{api.ArchAMD64: {{Name: "k3s-amd64"}}}

	got, err := p.filesFor(byArch, newDetectedHost(t, "sparc64"))

	require.ErrorIs(t, err, api.ErrUnknownArch)
	require.Empty(t, got)
}

// recordingConfigurer is a configurer that records the packages it was asked to install. The
// embedded interface is nil: a test that reaches any other method is meant to panic rather than
// pass against a stub of behaviour it did not mean to exercise.
type recordingConfigurer struct {
	hostos.Configurer

	installed [][]string
}

func (c *recordingConfigurer) InstallPackage(_ context.Context, _ hostos.Host, pkgs ...string) error {
	c.installed = append(c.installed, pkgs)
	return nil
}

func newInstallHost(t *testing.T, detected string) (*cluster.Host, *recordingConfigurer) {
	t.Helper()

	cfg := &recordingConfigurer{}
	h := newDetectedHost(t, detected)
	h.Configurer = cfg

	return h, cfg
}

func TestInstallPackagesForInstallsTheHostArchitecturePackages(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{
		api.ArchAMD64: {{Name: "k3s-amd64", Target: "/tmp/k3s-amd64.rpm"}},
		api.ArchARM64: {{Name: "k3s-arm64", Target: "/tmp/k3s-arm64.rpm"}},
	}
	h, cfg := newInstallHost(t, "arm64")

	require.NoError(t, p.installPackagesFor(context.Background(), byArch, h))
	require.Equal(t, [][]string{{"/tmp/k3s-arm64.rpm"}}, cfg.installed)
}

// TestInstallPackagesForSkipsAHostWithNoPackages keeps an empty package list away from the package
// manager: dnf and apt-get called with no packages fail on their own usage, which reports nothing
// about the architecture the package turned out not to carry.
func TestInstallPackagesForSkipsAHostWithNoPackages(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{api.ArchAMD64: {{Name: "k3s-amd64", Target: "/tmp/k3s-amd64.rpm"}}}
	h, cfg := newInstallHost(t, "arm64")

	require.NoError(t, p.installPackagesFor(context.Background(), byArch, h))
	require.Empty(t, cfg.installed)
}

func TestInstallPackagesForFailsWithoutAnArchitecture(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{api.ArchAMD64: {{Name: "k3s-amd64", Target: "/tmp/k3s-amd64.rpm"}}}
	h, cfg := newInstallHost(t, "sparc64")

	require.ErrorIs(t, p.installPackagesFor(context.Background(), byArch, h), api.ErrUnknownArch)
	require.Empty(t, cfg.installed)
}

// TestBlockOtherInstallsIfUploadedLeavesAHostWithNoFilesOpen is the regression test for #278: a
// Debian host under a package with no deb selector must stay open for the BIN catch-all phase
// rather than being marked populated by an OS-specific phase that uploaded nothing to it.
func TestBlockOtherInstallsIfUploadedLeavesAHostWithNoFilesOpen(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{api.ArchAMD64: {{Name: "k3s-amd64"}}}
	h := newDetectedHost(t, "arm64")

	require.NoError(t, p.blockOtherInstallsIfUploaded(byArch)(context.Background(), h))

	require.False(t, h.Metadata.EngineUploaded, "no files for this host's architecture, so other install phases must still see it")
}

func TestBlockOtherInstallsIfUploadedMarksAHostThatGotFiles(t *testing.T) {
	p := &UploadFilesCommon{}
	byArch := map[api.Arch][]v1alpha1.File{api.ArchAMD64: {{Name: "k3s-amd64"}}}
	h := newDetectedHost(t, "amd64")

	require.NoError(t, p.blockOtherInstallsIfUploaded(byArch)(context.Background(), h))

	require.True(t, h.Metadata.EngineUploaded)
}

func fileNames(files []v1alpha1.File) []string {
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Name)
	}
	return names
}

// TestProfileFilesForArchStagesOnlyBinaries is the regression test for a file left stranded under
// its staging name. Only phase 59 renames a staged file into place, and it runs for the binary
// selector alone, so an executable selected by rpm or apt must be uploaded to its real target.
func TestProfileFilesForArchStagesOnlyBinaries(t *testing.T) {
	for _, tt := range []struct {
		name     string
		selector string
		want     string
	}{
		{
			name:     "a binary is staged for phase 59 to rename",
			selector: config.SelectorBIN,
			want:     "staged",
		},
		{
			name:     "an rpm selector has no phase that would rename it",
			selector: config.SelectorRPM,
			want:     "/usr/local/bin/etcdctl",
		},
		{
			name:     "an apt selector has no phase that would rename it",
			selector: config.SelectorAPT,
			want:     "/usr/local/bin/etcdctl",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newDistroFile("/usr/local/bin/etcdctl", api.ArchAMD64)
			f.Selector.Package = tt.selector
			f.Executable = true

			p := newFileUploader(t, f)
			got := p.profileFilesForArch(context.Background(), tt.selector, cluster.RoleController, api.ArchAMD64)
			require.Len(t, got, 1)

			if tt.want == "staged" {
				require.NotEqual(t, f.Target, got[0].Target, "a binary is uploaded under a staging name")
				require.Contains(t, got[0].Target, f.Target+".tmp.")
				require.Equal(t, f.Target, got[0].OriginalTarget)
				return
			}
			require.Equal(t, tt.want, got[0].Target, "nothing would rename this, so it goes straight to its target")
		})
	}
}

func TestProfileFilesForArchPropagatesPermissions(t *testing.T) {
	execFile := newDistroFile("/usr/local/bin/k3s", api.ArchAMD64)
	execFile.Executable = true

	explicitPerm := newDistroFile("/usr/local/bin/custom", api.ArchAMD64)
	explicitPerm.Executable = true
	explicitPerm.PermString = "0750"

	plainFile := newDistroFile("/etc/systemd/system/k3s.service", api.ArchAMD64)

	p := newFileUploader(t, execFile, explicitPerm, plainFile)
	got := p.profileFilesForArch(context.Background(), config.SelectorBIN, cluster.RoleController, api.ArchAMD64)
	require.Len(t, got, 3)

	require.True(t, got[0].Executable)
	require.Equal(t, "0755", got[0].LocalSource.PermMode)

	require.True(t, got[1].Executable)
	require.Equal(t, "0750", got[1].LocalSource.PermMode)

	require.False(t, got[2].Executable)
	require.Empty(t, got[2].LocalSource.PermMode)
}

func TestHostProfile(t *testing.T) {
	controller := &cluster.Host{Role: cluster.RoleController}
	worker := &cluster.Host{Role: cluster.RoleWorker}

	require.Equal(t, cluster.RoleController, hostProfile(controller))
	require.Equal(t, cluster.RoleWorker, hostProfile(worker))
}

func TestProfileFilesForArchEvaluatesWhen(t *testing.T) {
	fileEnabled := newDistroFile("/usr/bin/etcdctl", api.ArchAMD64)
	fileEnabled.Selector.When = ".tools.etcdctl.enabled"

	fileOther := newDistroFile("/usr/bin/debugtool", api.ArchAMD64)
	fileOther.Selector.When = ".tools.debugtool.enabled"

	p := newFileUploader(t, fileEnabled, fileOther, newDistroFile("/usr/bin/always", api.ArchAMD64))

	// A package with no values at all leaves every gated file off.
	got := p.profileFilesForArch(context.Background(), "binary", cluster.RoleController, api.ArchAMD64)
	require.Equal(t, []string{"always"}, fileNames(got))

	p.manager.Values = map[string]any{
		"tools": map[string]any{
			"etcdctl": map[string]any{
				"enabled": true,
			},
			"debugtool": map[string]any{
				"enabled": false,
			},
		},
	}
	got = p.profileFilesForArch(context.Background(), "binary", cluster.RoleController, api.ArchAMD64)
	require.Equal(t, []string{"etcdctl", "always"}, fileNames(got))
}

func TestWhenEnabled(t *testing.T) {
	values := map[string]any{
		"tools": map[string]any{
			"on":     true,
			"off":    false,
			"spelt":  "true",
			"count":  0,
			"nested": map[string]any{"on": true},
		},
	}

	for _, tt := range []struct {
		name string
		path string
		want bool
	}{
		{
			name: "no gate at all",
			path: "",
			want: true,
		},
		{
			name: "true",
			path: ".tools.on",
			want: true,
		},
		{
			name: "false",
			path: ".tools.off",
			want: false,
		},
		{
			name: "nested true",
			path: ".tools.nested.on",
			want: true,
		},
		{
			name: "a string spelling of true",
			path: ".tools.spelt",
			want: true,
		},
		{
			name: "a number is not a boolean",
			path: ".tools.count",
			want: false,
		},
		{
			name: "a path the values do not set",
			path: ".tools.typo",
			want: false,
		},
		{
			name: "a path through a scalar",
			path: ".tools.on.deeper",
			want: false,
		},
		{
			name: "a malformed path",
			path: "tools.on",
			want: false,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, whenEnabled(context.Background(), values, tt.path, "etcdctl"))
		})
	}
}

func TestWhenEnabledWithoutValues(t *testing.T) {
	require.True(t, whenEnabled(context.Background(), nil, "", "always"))
	require.False(t, whenEnabled(context.Background(), nil, ".tools.on", "gated"))
}

// manifestFS stands in for a host's filesystem during a stale-upload diff: it records what was
// removed, reports no manifest on disk, and accepts the rewrite that follows a removal.
type manifestFS struct {
	remotefs.FS

	removed []string
	// entries is what ReadDir reports, and exists which paths FileExist answers for. Both are
	// empty for a phase whose test never looks at a directory.
	entries []fs.DirEntry
	exists  map[string]bool
}

func (f *manifestFS) Remove(path string) error {
	f.removed = append(f.removed, path)
	return nil
}

func (f *manifestFS) FileExist(path string) bool { return f.exists[path] }

func (f *manifestFS) ReadDir(string) ([]fs.DirEntry, error) { return f.entries, nil }

func (f *manifestFS) WriteFile(string, []byte, os.FileMode) error { return nil }

// TestCleanStaleUploadsLeavesASiblingPhasesFilesAlone is the regression test for #942: the RPM
// phase on a k3s package, which carries no rpm selector at all, deleted the engine binary and
// both scripts the BIN phase had put on the host -- including the binary the node was running.
//
// All three install phases record into the "engine" category, so a phase with nothing to upload
// has an empty current manifest and reads every one of its sibling's entries as stale. The host
// it never claimed is not a host whose manifest it may prune.
func TestCleanStaleUploadsLeavesASiblingPhasesFilesAlone(t *testing.T) {
	fs := &manifestFS{}
	h := &cluster.Host{Hostname: "worker1"}
	h.SetFS(fs)

	p := &UploadFilesCommon{
		priorManifest: map[*cluster.Host][]ManifestEntry{
			h: {
				{
					Category: "engine",
					Path:     "/usr/local/bin/k3s",
				},
			},
		},
	}

	require.NoError(t, p.cleanStaleUploads(context.Background(), h))
	require.Empty(t, fs.removed, "the phase uploaded nothing to this host, so it owns none of its engine files")
}

// TestCleanStaleUploadsRemovesWhatThisPhaseDropped is the behaviour the guard above must not
// cost: a phase that did upload still prunes the files a previous version left behind.
func TestCleanStaleUploadsRemovesWhatThisPhaseDropped(t *testing.T) {
	fs := &manifestFS{}
	h := &cluster.Host{Hostname: "worker1"}
	h.SetFS(fs)
	h.Metadata.EngineUploaded = true
	h.Metadata.UploadedFiles = []string{"engine\t/usr/local/bin/k3s"}

	p := &UploadFilesCommon{
		priorManifest: map[*cluster.Host][]ManifestEntry{
			h: {
				{
					Category: "engine",
					Path:     "/usr/local/bin/k3s",
				},
				{
					Category: "engine",
					Path:     "/usr/local/bin/k3s-old",
				},
			},
		},
	}

	require.NoError(t, p.cleanStaleUploads(context.Background(), h))
	require.Equal(t, []string{"/usr/local/bin/k3s-old"}, fs.removed)
}
