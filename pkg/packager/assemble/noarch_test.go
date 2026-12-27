// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

	"github.com/colonel-byte/cargoship/api"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/test"
	"github.com/stretchr/testify/require"
)

// TestAssembleDistroNoarch holds noarch to its claim: one entry serves every architecture, and only when they agree.
func TestAssembleDistroNoarch(t *testing.T) {
	const other = "a different file\n"

	for _, tt := range []struct {
		name string
		// platforms is the file each platform of the source holds.
		platforms map[string]string
		targets   api.Arches
		shasum    string
		store     bool
		want      string
		wantErr   []string
	}{
		{
			name: "platforms that agree",
			platforms: map[string]string{
				"amd64": grabbedPayload,
				"arm64": grabbedPayload,
			},
			targets: api.Arches{"amd64", "arm64"},
			want:    grabbedPayload,
		},
		{
			name: "platforms that differ",
			platforms: map[string]string{
				"amd64": grabbedPayload,
				"arm64": other,
			},
			targets: api.Arches{"amd64", "arm64"},
			wantErr: []string{"differs between amd64 and arm64"},
		},
		{
			name: "platforms that differ where the shasum matches the first",
			platforms: map[string]string{
				"amd64": grabbedPayload,
				"arm64": other,
			},
			targets: api.Arches{"amd64", "arm64"},
			shasum:  payloadShasum(),
			wantErr: []string{"unable to confirm the arm64 copy", "sha mismatch"},
		},
		{
			name: "a platform the package does not target is not compared",
			platforms: map[string]string{
				"amd64":   grabbedPayload,
				"arm64":   grabbedPayload,
				"riscv64": other,
			},
			targets: api.Arches{"amd64", "arm64"},
			want:    grabbedPayload,
		},
		{
			name: "a package for one architecture takes that one's copy",
			platforms: map[string]string{
				"amd64": other,
				"arm64": grabbedPayload,
			},
			targets: api.Arches{"arm64"},
			want:    grabbedPayload,
		},
		{
			name: "a source offering none of the package's architectures",
			platforms: map[string]string{
				"amd64": grabbedPayload,
			},
			targets: api.Arches{"arm64"},
			want:    grabbedPayload,
		},
		{
			name: "a content store whose platforms differ",
			platforms: map[string]string{
				"amd64": grabbedPayload,
				"arm64": other,
			},
			targets: api.Arches{"amd64", "arm64"},
			shasum:  payloadShasum(),
			store:   true,
			wantErr: []string{"unable to confirm the arm64 copy", "sha mismatch"},
		},
		{
			name: "a content store missing an architecture still builds offline",
			platforms: map[string]string{
				"arm64": grabbedPayload,
			},
			targets: api.Arches{"amd64", "arm64"},
			shasum:  payloadShasum(),
			store:   true,
			want:    grabbedPayload,
		},
	} {
		for _, module := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/module=%v", tt.name, module), func(t *testing.T) {
				t.Setenv("TMPDIR", t.TempDir())
				isolateCacheDirectory(t)

				opts := AssembleOptions{Reproducible: true}
				opts.PlainHTTP = true
				source := "oci://registry.invalid/vendor/engine:v1"
				if tt.store {
					opts.ContentStore = haulWithMultiPlatformFile(t, source, "engine.pp", tt.platforms)
				} else {
					addr := test.SetupInMemoryRegistry(t)
					perArch := map[string][]artifactLayer{}
					for arch, content := range tt.platforms {
						perArch[arch] = []artifactLayer{
							{
								title: "engine.linux-" + arch + ".tar.gz",
								content: tarGz(t, tarGzEntry{
									name:    "bin/engine",
									content: arch,
								}, tarGzEntry{
									name:    "share/engine.pp",
									content: content,
								}),
							},
						}
					}
					pushArtifact(t, addr, "vendor/engine", "v1", perArch)
					source = fmt.Sprintf("oci://%s/vendor/engine:v1", addr)
				}
				extractPath, layer := "share/engine.pp", ""
				if tt.store {
					extractPath, layer = "", "engine.pp"
				}

				d := distro.Distro{}
				d.Metadata.Name = "noarch"
				d.Metadata.Version = "1.0.0"
				d.Metadata.Architectures = tt.targets
				dir := string(config.OSDir)
				if module {
					dir = config.SELinuxDir
					d.Spec.Config.OS.SELinux.Modules = []distro.SELinuxModule{
						{
							Name:        "engine",
							Source:      source,
							ExtractPath: extractPath,
							Layer:       layer,
							Shasum:      tt.shasum,
						},
					}
				} else {
					d.Spec.Config.OS.Files = v1alpha1.Files{
						{
							Source:      source,
							ExtractPath: extractPath,
							Layer:       layer,
							Shasum:      tt.shasum,
							Target:      "/opt/engine.pp",
							Selector:    v1alpha1.BinarySelector{Arch: api.Arches{api.ArchNone}},
						},
					}
				}

				l, err := AssembleDistro(context.Background(), d, t.TempDir(), opts)
				if len(tt.wantErr) > 0 {
					require.Error(t, err)
					for _, want := range tt.wantErr {
						require.ErrorContains(t, err, want)
					}
					return
				}
				require.NoError(t, err)

				got, err := os.ReadFile(filepath.Join(l.DirPath(), dir, "0", "engine.pp"))
				require.NoError(t, err)
				require.Equal(t, tt.want, string(got))
				if !module {
					// The packaged definition keeps the claim, so a rebuild from it checks again.
					require.Equal(t, api.Arches{api.ArchNone}, l.Distro.Spec.Config.OS.Files[0].Selector.Arch)
				}
			})
		}
	}
}
