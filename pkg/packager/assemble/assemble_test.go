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
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/colonel-byte/cargoship/api"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/fileoverride"
	"github.com/colonel-byte/cargoship/pkg/images"
	"github.com/k0sproject/dig"
	zarf "github.com/zarf-dev/zarf/src/api/v1alpha1" //nolint:staticcheck // SA1019: v1alpha1 is load-bearing here; see docs/dev/zarf-v1alpha1-surface.md
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

func TestBuildTimestampReproducible(t *testing.T) {
	got := buildTimestamp(true)
	if !got.Equal(config.Timestamp) {
		t.Fatalf("buildTimestamp(true) = %v, want %v", got, config.Timestamp)
	}
}

func TestBuildTimestampNonReproducible(t *testing.T) {
	before := time.Now()
	got := buildTimestamp(false)
	after := time.Now()

	if got.Before(before) || got.After(after) {
		t.Fatalf("buildTimestamp(false) = %v, want between %v and %v", got, before, after)
	}
	if got.Equal(config.Timestamp) {
		t.Fatalf("buildTimestamp(false) unexpectedly equals config.Timestamp")
	}
}

func TestRecordDistroMetadataReproducible(t *testing.T) {
	d := distro.Distro{}
	d.Metadata.Architecture = "amd64"
	d.Metadata.Version = "1.2.3"

	opts := AssembleOptions{
		Reproducible: true,
		RegistryOverrides: []images.RegistryOverride{
			{Source: "docker.io", Override: "registry.example.com"},
		},
		FileOverrides: []fileoverride.Override{
			{Source: "https://rpm.rancher.io", Target: "https://mirror.example.com/rpm"},
		},
	}

	got := recordDistroMetadata(d, opts, nil)

	if got.Build.Architecture != "amd64" {
		t.Errorf("Build.Architecture = %q, want %q", got.Build.Architecture, "amd64")
	}
	if got.Build.Version != "1.2.3" {
		t.Errorf("Build.Version = %q, want %q", got.Build.Version, "1.2.3")
	}
	if !got.Build.Reproducible {
		t.Errorf("Build.Reproducible = false, want true")
	}
	wantTimestamp := config.Timestamp.Format(api.BuildTimestampFormat)
	if got.Build.Timestamp != wantTimestamp {
		t.Errorf("Build.Timestamp = %q, want %q", got.Build.Timestamp, wantTimestamp)
	}
	if want := "registry.example.com"; got.Build.RegistryOverrides["docker.io"] != want {
		t.Errorf("Build.RegistryOverrides[docker.io] = %q, want %q", got.Build.RegistryOverrides["docker.io"], want)
	}
	if want := "https://mirror.example.com/rpm"; got.Build.FileOverrides["https://rpm.rancher.io"] != want {
		t.Errorf("Build.FileOverrides[https://rpm.rancher.io] = %q, want %q", got.Build.FileOverrides["https://rpm.rancher.io"], want)
	}
}

func TestRecordDistroMetadataArchitectures(t *testing.T) {
	tests := []struct {
		name         string
		metadata     distro.Metadata
		wantArches   api.Arches
		wantScalar   api.Arch
		scalarReason string
	}{
		{
			name:         "a scalar architecture is recorded in both fields",
			metadata:     distro.Metadata{Architecture: api.ArchAMD64},
			wantArches:   api.Arches{api.ArchAMD64},
			wantScalar:   api.ArchAMD64,
			scalarReason: "a single architecture package keeps the scalar older readers look for",
		},
		{
			name:         "a single entry list is recorded in both fields",
			metadata:     distro.Metadata{Architectures: api.Arches{api.ArchARM64}},
			wantArches:   api.Arches{api.ArchARM64},
			wantScalar:   api.ArchARM64,
			scalarReason: "a single architecture package keeps the scalar older readers look for",
		},
		{
			name:         "several architectures leave the scalar empty",
			metadata:     distro.Metadata{Architectures: api.Arches{api.ArchAMD64, api.ArchARM64}},
			wantArches:   api.Arches{api.ArchAMD64, api.ArchARM64},
			wantScalar:   "",
			scalarReason: "no single architecture describes what the package carries",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recordDistroMetadata(distro.Distro{Metadata: tt.metadata}, AssembleOptions{}, nil)

			if !slices.Equal(got.Build.Architectures, tt.wantArches) {
				t.Errorf("Build.Architectures = %v, want %v", got.Build.Architectures, tt.wantArches)
			}
			if got.Build.Architecture != tt.wantScalar {
				t.Errorf("Build.Architecture = %q, want %q: %s", got.Build.Architecture, tt.wantScalar, tt.scalarReason)
			}
		})
	}
}

func TestArchStrings(t *testing.T) {
	tests := []struct {
		name   string
		arches api.Arches
		want   []string
	}{
		{
			name: "no architectures",
			want: []string{},
		},
		{
			name:   "one architecture",
			arches: api.Arches{api.ArchAMD64},
			want:   []string{"amd64"},
		},
		{
			name:   "several architectures keep their order",
			arches: api.Arches{api.ArchARM64, api.ArchAMD64},
			want:   []string{"arm64", "amd64"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := archStrings(tt.arches)
			if !slices.Equal(got, tt.want) {
				t.Errorf("archStrings(%v) = %v, want %v", tt.arches, got, tt.want)
			}
		})
	}
}

func TestRecordDistroMetadataNonReproducible(t *testing.T) {
	d := distro.Distro{}
	d.Metadata.Architecture = "arm64"
	d.Metadata.Version = "4.5.6"

	before := time.Now()
	got := recordDistroMetadata(d, AssembleOptions{Reproducible: false}, nil)
	after := time.Now()

	if got.Build.Reproducible {
		t.Errorf("Build.Reproducible = true, want false")
	}
	parsed, err := time.Parse(api.BuildTimestampFormat, got.Build.Timestamp)
	if err != nil {
		t.Fatalf("Build.Timestamp %q did not parse as %s: %v", got.Build.Timestamp, api.BuildTimestampFormat, err)
	}
	if parsed.Before(before.Truncate(time.Second)) || parsed.After(after) {
		t.Errorf("Build.Timestamp %v not between %v and %v", parsed, before, after)
	}
}

// TestRecordDistroMetadataFileSources covers the distinction the two fields exist to draw:
// FileOverrides is the configuration the build was given, FileSources is what that
// configuration actually did.
func TestRecordDistroMetadataFileSources(t *testing.T) {
	d := distro.Distro{}
	d.Metadata.Architecture = "amd64"

	sources := []distro.FileSource{
		{
			Path:     "files/0/k3s",
			Declared: "https://rpm.rancher.io/k3s",
			Resolved: "/srv/staged/k3s",
			Override: "https://rpm.rancher.io",
			Shasum:   "abc123",
		},
	}
	opts := AssembleOptions{
		FileOverrides: []fileoverride.Override{
			{
				Source:   "https://rpm.rancher.io",
				Target:   "/srv/staged",
				LocalDir: "/srv/staged",
			},
			{
				Source: "https://github.com",
				Target: "https://mirror.example.com/gh",
			},
		},
	}

	got := recordDistroMetadata(d, opts, sources)

	if !reflect.DeepEqual(got.Build.FileSources, sources) {
		t.Errorf("Build.FileSources = %+v, want %+v", got.Build.FileSources, sources)
	}
	// The github.com override was configured but matched nothing, which is exactly the
	// difference between the two fields.
	if len(got.Build.FileOverrides) != 2 {
		t.Errorf("Build.FileOverrides = %+v, want both configured overrides", got.Build.FileOverrides)
	}
}

// TestRecordDistroMetadataNoOverridesRecordsNoSources pins the compatibility promise: a build
// that used no overrides writes no fileSources key, so its distro.yaml is unchanged.
func TestRecordDistroMetadataNoOverridesRecordsNoSources(t *testing.T) {
	d := distro.Distro{}
	d.Metadata.Architecture = "amd64"

	got := recordDistroMetadata(d, AssembleOptions{}, nil)

	if got.Build.FileSources != nil {
		t.Errorf("Build.FileSources = %+v, want nil", got.Build.FileSources)
	}
	if got.Build.FileOverrides != nil {
		t.Errorf("Build.FileOverrides = %+v, want nil", got.Build.FileOverrides)
	}
}

// TestReproducibleAssemblyIsDeterministic runs the same reproducibility guarantee
// AssembleDistro relies on at the unit level: two calls to recordDistroMetadata with
// Reproducible: true, for otherwise-identical input, must agree on every recorded
// field -- there's nothing time- or machine-dependent left once Reproducible is set.
func TestReproducibleAssemblyIsDeterministic(t *testing.T) {
	d := distro.Distro{}
	d.Metadata.Architecture = "amd64"
	d.Metadata.Version = "1.0.0"
	opts := AssembleOptions{Reproducible: true}
	// The per-file records are a slice, so their order is part of the output a reproducible
	// build has to reproduce. They are appended in staging order, which is definition order.
	sources := []distro.FileSource{
		{
			Path:     "files/0/k3s",
			Declared: "https://rpm.rancher.io/k3s",
			Resolved: "https://mirror.example.com/k3s",
			Override: "https://rpm.rancher.io",
			Shasum:   "abc123",
		},
		{
			Path:     "os/1/k3s-selinux.rpm",
			Declared: "https://rpm.rancher.io/k3s-selinux.rpm",
			Resolved: "https://mirror.example.com/k3s-selinux.rpm",
			Override: "https://rpm.rancher.io",
			Shasum:   "def456",
		},
	}

	first := recordDistroMetadata(d, opts, sources)
	time.Sleep(10 * time.Millisecond)
	second := recordDistroMetadata(d, opts, sources)

	if !reflect.DeepEqual(first.Build, second.Build) {
		t.Fatalf("recordDistroMetadata not deterministic under Reproducible: true:\nfirst:  %+v\nsecond: %+v", first.Build, second.Build)
	}
}

// engineConfigLogContext gives logUnknownEngineConfig a logger whose output can be read
// back, since logging is the whole of what it does.
func engineConfigLogContext() (context.Context, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	l := slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return logger.WithContext(context.Background(), l), buf
}

func engineConfigDistro(version string, cfg dig.Mapping) distro.Distro {
	d := distro.Distro{}
	d.Spec.Type = "rke2"
	d.Spec.Version = version
	d.Spec.Config.Engine = dig.Mapping{config.EngineConfig: cfg}
	return d
}

func TestLogUnknownEngineConfigLogsOnlyUnknownKeys(t *testing.T) {
	ctx, buf := engineConfigLogContext()

	// cluster-cidr is a server-only key, so it also covers the check reading both roles.
	logUnknownEngineConfig(ctx, engineConfigDistro("1.36.4-rke2r1", dig.Mapping{
		"cluster-cidr":  []string{"10.42.0.0/16"},
		"server":        "https://localhost:9345",
		"totally-typod": "value",
	}))

	out := buf.String()
	if !strings.Contains(out, "key=totally-typod") {
		t.Fatalf("logUnknownEngineConfig did not log the unknown key: %s", out)
	}
	if strings.Contains(out, "key=cluster-cidr") || strings.Contains(out, "key=server") {
		t.Fatalf("logUnknownEngineConfig logged a known key: %s", out)
	}
	if strings.Contains(out, "level=WARN") {
		t.Fatalf("logUnknownEngineConfig logged above debug: %s", out)
	}
}

func TestLogUnknownEngineConfigUnknownVersionLogsNoKeys(t *testing.T) {
	ctx, buf := engineConfigLogContext()

	logUnknownEngineConfig(ctx, engineConfigDistro("1.99.0-rke2r1", dig.Mapping{
		"totally-typod": "value",
	}))

	if out := buf.String(); strings.Contains(out, "key=totally-typod") {
		t.Fatalf("logUnknownEngineConfig flagged a key for a version it has no schema for: %s", out)
	}
}

func TestLogUnknownEngineConfigLogsOnlyUnknownAddons(t *testing.T) {
	ctx, buf := engineConfigLogContext()

	// rke2-ingress-nginx is only valid through the CNI/ingress chart union, not rke2's own
	// DisableItems -- the same thing example/rke2-*/distro.yaml disables.
	logUnknownEngineConfig(ctx, engineConfigDistro("1.36.4-rke2r1", dig.Mapping{
		"disable": []any{"rke2-ingress-nginx", "not-a-component"},
	}))

	out := buf.String()
	if !strings.Contains(out, "component=not-a-component") {
		t.Fatalf("logUnknownEngineConfig did not log the unknown component: %s", out)
	}
	if strings.Contains(out, "component=rke2-ingress-nginx") {
		t.Fatalf("logUnknownEngineConfig logged a component rke2 does package: %s", out)
	}
	if strings.Contains(out, "level=WARN") {
		t.Fatalf("logUnknownEngineConfig logged above debug: %s", out)
	}
}

func TestLogUnknownEngineConfigEmptyConfigLogsNothing(t *testing.T) {
	ctx, buf := engineConfigLogContext()

	logUnknownEngineConfig(ctx, distro.Distro{})

	if out := buf.String(); out != "" {
		t.Fatalf("logUnknownEngineConfig logged for a distro with no engine config: %s", out)
	}
}

// TestAssembleDistroStagesSourcedSELinuxModules pins where a sourced module lands, and that an inline one stages nothing.
func TestAssembleDistroStagesSourcedSELinuxModules(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	distroPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(distroPath, "rke2.pp"), []byte("policy"), 0o600); err != nil {
		t.Fatal(err)
	}

	d := distro.Distro{}
	d.Metadata.Name = "selinux-source"
	d.Metadata.Version = "1.0.0"
	d.Metadata.Architecture = "amd64"
	d.Spec.Config.OS.SELinux.Modules = []distro.SELinuxModule{
		{
			Name: "inline",
			CIL:  "(block inline)",
		},
		{
			Name:   "engine",
			Source: "rke2.pp",
		},
	}

	l, err := AssembleDistro(context.Background(), d, distroPath, AssembleOptions{Reproducible: true})
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(l.DirPath(), config.SELinuxDir, "1", "engine.pp"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "policy" {
		t.Fatalf("staged module holds %q", got)
	}
	if _, err := os.Stat(filepath.Join(l.DirPath(), config.SELinuxDir, "0")); !os.IsNotExist(err) {
		t.Fatalf("an inline module staged something: %v", err)
	}
}

// TestAssembleDistroChecksumsOnlyWhatShips holds checksums.txt to the files the archive really carries.
func TestAssembleDistroChecksumsOnlyWhatShips(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	isolateCacheDirectory(t)
	distroPath := t.TempDir()
	tarball := tarGz(t, tarGzEntry{name: "bin/tool", content: "tool"})
	if err := os.WriteFile(filepath.Join(distroPath, "tool.tar.gz"), tarball, 0o600); err != nil {
		t.Fatal(err)
	}

	d := distro.Distro{}
	d.Metadata.Name = "extract-path"
	d.Metadata.Version = "1.0.0"
	d.Metadata.Architecture = "amd64"
	d.Spec.Config.Files = v1alpha1.Files{
		{
			Source:      "tool.tar.gz",
			ExtractPath: "bin/tool",
			Target:      "/opt/tool",
		},
	}
	// Stands in for a blob an image pull staged and did not collect.
	d.Spec.Actions.OnCreate.After = []zarf.ZarfComponentAction{
		{
			Cmd: `for d in "$TMPDIR"/*/files; do mkdir -p "$d/../images/ingest" && echo staged > "$d/../images/ingest/blob"; done`,
		},
	}

	l, err := AssembleDistro(context.Background(), d, distroPath, AssembleOptions{Reproducible: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Archive(context.Background(), t.TempDir(), 0); err != nil {
		t.Fatal(err)
	}

	checksums, err := os.ReadFile(filepath.Join(l.DirPath(), config.Checksums))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(checksums), " files/0/tool\n") {
		t.Fatalf("checksums.txt does not list the extracted file:\n%s", checksums)
	}
	for line := range strings.Lines(string(checksums)) {
		_, rel, _ := strings.Cut(strings.TrimSpace(line), " ")
		if _, err := os.Stat(filepath.Join(l.DirPath(), rel)); err != nil {
			t.Errorf("checksums.txt lists a file the package does not hold: %v", err)
		}
	}
}
