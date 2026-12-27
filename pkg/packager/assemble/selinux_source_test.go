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
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/fileoverride"
	"github.com/colonel-byte/cargoship/pkg/images"
	"github.com/colonel-byte/cargoship/test"
	"github.com/stretchr/testify/require"
)

// TestAssembleDistroSELinuxModuleSources holds a module source to what a file source gets:
// docs/guides/selinux.md promises every one of these, and fileGrabber's own tests only prove them for a file.
func TestAssembleDistroSELinuxModuleSources(t *testing.T) {
	const declared = "https://rpm.rancher.io/policy/engine.pp"

	for _, tt := range []struct {
		name string
		// setup returns the module entry and the options the build runs with.
		setup func(t *testing.T) (distro.SELinuxModule, AssembleOptions)
		// provenance is whether the build must record where the bytes came from.
		provenance bool
	}{
		{
			name: "a file override redirects the source",
			setup: func(t *testing.T) (distro.SELinuxModule, AssembleOptions) {
				staged := t.TempDir()
				require.NoError(t, os.MkdirAll(filepath.Join(staged, "policy"), 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(staged, "policy", "engine.pp"), []byte(grabbedPayload), 0o600))
				overrides, err := fileoverride.Parse([]string{"https://rpm.rancher.io=" + staged})
				require.NoError(t, err)
				return distro.SELinuxModule{
					Name:   "engine",
					Source: declared,
					Shasum: payloadShasum(),
				}, AssembleOptions{FileOverrides: overrides}
			},
			provenance: true,
		},
		{
			name: "a content store serves the source",
			setup: func(t *testing.T) (distro.SELinuxModule, AssembleOptions) {
				return distro.SELinuxModule{
					Name:   "engine",
					Source: declared,
					Shasum: payloadShasum(),
				}, AssembleOptions{ContentStore: haulWithFile(t, declared, "engine.pp", grabbedPayload)}
			},
			provenance: true,
		},
		{
			name: "extractPath takes a member out of a tarball",
			setup: func(t *testing.T) (distro.SELinuxModule, AssembleOptions) {
				srv := serveBytes(t, tarGz(t, tarGzEntry{
					name:    "selinux/el9/engine.pp",
					content: grabbedPayload,
				}), nil)
				return distro.SELinuxModule{
					Name:        "engine",
					Source:      srv.URL + "/engine-selinux.tar.gz",
					ExtractPath: "selinux/el9/engine.pp",
					Shasum:      payloadShasum(),
				}, AssembleOptions{}
			},
		},
		{
			name: "an oci source is fetched by its layer title, through a registry override",
			setup: func(t *testing.T) (distro.SELinuxModule, AssembleOptions) {
				declaredAddr := test.SetupInMemoryRegistry(t)
				mirrorAddr := test.SetupInMemoryRegistry(t)
				pushArtifact(t, mirrorAddr, "vendor/policy", "v1", map[string][]artifactLayer{
					"": {
						{
							title:   "engine.pp",
							content: []byte(grabbedPayload),
						},
					},
				})
				opts := AssembleOptions{
					RegistryOverrides: []images.RegistryOverride{
						{
							Source:   declaredAddr,
							Override: mirrorAddr,
						},
					},
				}
				opts.PlainHTTP = true
				return distro.SELinuxModule{
					Name:   "engine",
					Source: fmt.Sprintf("oci://%s/vendor/policy:v1", declaredAddr),
					Layer:  "engine.pp",
					Shasum: payloadShasum(),
				}, opts
			},
			provenance: true,
		},
		{
			name: "a multi-platform oci source needs no architecture",
			setup: func(t *testing.T) (distro.SELinuxModule, AssembleOptions) {
				addr := test.SetupInMemoryRegistry(t)
				bundle := func(arch string) []artifactLayer {
					return []artifactLayer{
						{
							title: "engine.linux-" + arch + ".tar.gz",
							content: tarGz(t, tarGzEntry{
								name:    "bin/engine",
								content: arch,
							}, tarGzEntry{
								name:    "selinux/el9/engine.pp",
								content: grabbedPayload,
							}),
						},
					}
				}
				// Neither is the package's amd64, because policy published for another architecture still serves it.
				pushArtifact(t, addr, "vendor/engine", "v1", map[string][]artifactLayer{
					"arm64":   bundle("arm64"),
					"riscv64": bundle("riscv64"),
				})
				opts := AssembleOptions{}
				opts.PlainHTTP = true
				return distro.SELinuxModule{
					Name:        "engine",
					Source:      fmt.Sprintf("oci://%s/vendor/engine:v1", addr),
					ExtractPath: "selinux/el9/engine.pp",
					Shasum:      payloadShasum(),
				}, opts
			},
			provenance: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TMPDIR", t.TempDir())
			isolateCacheDirectory(t)
			module, opts := tt.setup(t)
			opts.Reproducible = true

			d := distro.Distro{}
			d.Metadata.Name = "selinux-source"
			d.Metadata.Version = "1.0.0"
			d.Metadata.Architecture = "amd64"
			d.Spec.Config.OS.SELinux.Modules = []distro.SELinuxModule{module}

			l, err := AssembleDistro(context.Background(), d, t.TempDir(), opts)
			require.NoError(t, err)

			got, err := os.ReadFile(filepath.Join(l.DirPath(), config.SELinuxDir, "0", "engine.pp"))
			require.NoError(t, err)
			require.Equal(t, grabbedPayload, string(got))

			sources := l.Distro.Build.FileSources
			if !tt.provenance {
				require.Empty(t, sources)
				return
			}
			require.Len(t, sources, 1, "bytes the definition's author never saw must be recorded")
			require.Equal(t, "selinux/0/engine.pp", sources[0].Path)
			require.Equal(t, module.Source, sources[0].Declared)
		})
	}
}
