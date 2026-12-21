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
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSELinuxFileContextValidate pins what create refuses outright rather than warns about.
func TestSELinuxFileContextValidate(t *testing.T) {
	tests := []struct {
		name    string
		fc      SELinuxFileContext
		wantErr bool
	}{
		{
			name: "no create list",
			fc: SELinuxFileContext{
				Path:     "/etc/kubernetes/admin.conf",
				FileType: "file",
			},
		},
		{
			name: "default file type",
			fc: SELinuxFileContext{
				Path:   "/var/lib/local-path(/.*)?",
				Create: []string{"/var/lib/local-path"},
			},
		},
		{
			name: "dir file type",
			fc: SELinuxFileContext{
				Path:     "/var/lib/rancher/k3s/data/[^/]*/bin",
				FileType: "dir",
				Create:   []string{"/var/lib/rancher/k3s/data/current/bin"},
			},
		},
		{
			name: "semanage letter for dir",
			fc: SELinuxFileContext{
				Path:     "/var/lib/local-path(/.*)?",
				FileType: "d",
				Create:   []string{"/var/lib/local-path"},
			},
		},
		{
			name: "non-directory file type",
			fc: SELinuxFileContext{
				Path:     "/run/k3s/k3s.sock",
				FileType: "socket",
				Create:   []string{"/run/k3s"},
			},
			wantErr: true,
		},
		{
			name: "relative path",
			fc: SELinuxFileContext{
				Path:   "/var/lib/local-path(/.*)?",
				Create: []string{"var/lib/local-path"},
			},
			wantErr: true,
		},
		{
			name: "root",
			fc: SELinuxFileContext{
				Path:   "/(.*)?",
				Create: []string{"/"},
			},
			wantErr: true,
		},
		{
			name: "unclean path",
			fc: SELinuxFileContext{
				Path:   "/var/lib/local-path(/.*)?",
				Create: []string{"/var/lib/../lib/local-path"},
			},
			wantErr: true,
		},
		{
			name: "empty entry",
			fc: SELinuxFileContext{
				Path:   "/var/lib/local-path(/.*)?",
				Create: []string{""},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fc.Validate()
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

// TestSELinuxFileContextCreateMismatches pins the warning: quiet for a directory the mapping labels or fills.
func TestSELinuxFileContextCreateMismatches(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		create []string
		want   []string
	}{
		{
			name:   "directory matches the expression",
			path:   "/var/lib/local-path(/.*)?",
			create: []string{"/var/lib/local-path"},
			want:   nil,
		},
		{
			name:   "directory behind a wildcard segment",
			path:   "/var/lib/rancher/k3s/data/[^/]*/bin",
			create: []string{"/var/lib/rancher/k3s/data/current/bin"},
			want:   nil,
		},
		{
			name:   "children-only expression",
			path:   "/opt/cni/bin/.*",
			create: []string{"/opt/cni/bin"},
			want:   nil,
		},
		{
			name:   "escaped dot",
			path:   `/etc/cron\.daily(/.*)?`,
			create: []string{"/etc/cron.daily"},
			want:   nil,
		},
		{
			name:   "children-only expression behind an escaped dot",
			path:   `/etc/cron\.d/.*`,
			create: []string{"/etc/cron.d"},
			want:   nil,
		},
		{
			name:   "children-only expression behind a wildcard segment",
			path:   "/var/lib/rancher/k3s/data/[^/]*/bin/.*",
			create: []string{"/var/lib/rancher/k3s/data/current/bin"},
			want:   nil,
		},
		{
			name:   "children-only expression behind an alternation",
			path:   "/var/lib/(foo|bar)/data/.*",
			create: []string{"/var/lib/foo/data"},
			want:   nil,
		},
		{
			name:   "children-only expression behind an escaped plus",
			path:   `/opt/lost\+found/.*`,
			create: []string{"/opt/lost+found"},
			want:   nil,
		},
		{
			name:   "distant ancestor",
			path:   "/var/lib/local-path(/.*)?",
			create: []string{"/var"},
			want:   []string{"/var"},
		},
		{
			name:   "expression cut mid-segment",
			path:   "/var/lib/ran*her",
			create: []string{"/var/lib/ran"},
			want:   []string{"/var/lib/ran"},
		},
		{
			name:   "typo in the directory",
			path:   "/var/lib/local-path(/.*)?",
			create: []string{"/var/lib/localpath"},
			want:   []string{"/var/lib/localpath"},
		},
		{
			name:   "below the prefix without matching",
			path:   "/var/lib/foo/[0-9]+",
			create: []string{"/var/lib/foo/abc"},
			want:   []string{"/var/lib/foo/abc"},
		},
		{
			name:   "sibling sharing a name prefix",
			path:   "/var/lib/local-path(/.*)?",
			create: []string{"/var/lib/local"},
			want:   []string{"/var/lib/local"},
		},
		{
			name:   "expression Go cannot compile is not judged",
			path:   "/var/lib/(?!foo)bar",
			create: []string{"/somewhere/else"},
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fc := SELinuxFileContext{
				Path:   tt.path,
				Create: tt.create,
			}
			require.Equal(t, tt.want, fc.CreateMismatches())
		})
	}
}

// TestSELinuxModulesFor pins the selection order: ID, then ID_LIKE in order, then no selector.
func TestSELinuxModulesFor(t *testing.T) {
	el := func(cil string, os ...SELinuxOS) SELinuxModule {
		return SELinuxModule{
			Name:     "engine",
			CIL:      cil,
			Selector: SELinuxSelector{OS: os},
		}
	}
	cfg := SELinux{
		Modules: []SELinuxModule{
			el("el9", SELinuxOS{ID: "rhel", Major: 9}),
			el("el10", SELinuxOS{ID: "rhel", Major: 10}),
			el("rocky", SELinuxOS{ID: "rocky"}),
			el("suse", SELinuxOS{ID: "suse"}, SELinuxOS{ID: "sle-micro"}),
			{
				Name: "everywhere",
				CIL:  "all",
			},
		},
	}

	tests := []struct {
		name          string
		id            string
		idLike        []string
		version       string
		want          []string
		wantUnmatched []string
	}{
		{
			name:    "id and major",
			id:      "rhel",
			version: "9.4",
			want:    []string{"el9", "all"},
		},
		{
			name:    "id wins over id_like",
			id:      "rocky",
			idLike:  []string{"rhel", "centos", "fedora"},
			version: "9.4",
			want:    []string{"rocky", "all"},
		},
		{
			name:    "id_like with a bare major",
			id:      "almalinux",
			idLike:  []string{"rhel", "centos", "fedora"},
			version: "10",
			want:    []string{"el10", "all"},
		},
		{
			name:    "second os entry of one selector",
			id:      "sle-micro",
			idLike:  []string{"suse"},
			version: "6.0",
			want:    []string{"suse", "all"},
		},
		{
			name:          "major nothing was built for",
			id:            "rhel",
			version:       "8.10",
			want:          []string{"all"},
			wantUnmatched: []string{"engine"},
		},
		{
			name:          "unknown host",
			want:          []string{"all"},
			wantUnmatched: []string{"engine"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modules, unmatched := cfg.ModulesFor(tt.id, tt.idLike, tt.version)

			var got []string
			for _, m := range modules {
				got = append(got, m.CIL)
			}
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.wantUnmatched, unmatched)
		})
	}
}

// TestSELinuxValidate pins which same-name entries are refused at package creation.
func TestSELinuxValidate(t *testing.T) {
	entry := func(os ...SELinuxOS) SELinuxModule {
		return SELinuxModule{
			Name:     "engine",
			CIL:      "(block engine)",
			Selector: SELinuxSelector{OS: os},
		}
	}

	tests := []struct {
		name    string
		modules []SELinuxModule
		wantErr bool
	}{
		{
			name:    "one entry without a selector",
			modules: []SELinuxModule{entry()},
		},
		{
			name: "different majors",
			modules: []SELinuxModule{
				entry(SELinuxOS{ID: "rhel", Major: 9}),
				entry(SELinuxOS{ID: "rhel", Major: 10}),
			},
		},
		{
			name: "specific id beside its family",
			modules: []SELinuxModule{
				entry(SELinuxOS{ID: "rhel"}),
				entry(SELinuxOS{ID: "rocky"}),
			},
		},
		{
			name: "same major twice",
			modules: []SELinuxModule{
				entry(SELinuxOS{ID: "rhel", Major: 9}),
				entry(SELinuxOS{ID: "rhel", Major: 9}),
			},
			wantErr: true,
		},
		{
			name: "every version beside one version",
			modules: []SELinuxModule{
				entry(SELinuxOS{ID: "rhel"}),
				entry(SELinuxOS{ID: "rhel", Major: 9}),
			},
			wantErr: true,
		},
		{
			name: "duplicate without a selector",
			modules: []SELinuxModule{
				entry(SELinuxOS{ID: "rhel"}),
				entry(),
			},
			wantErr: true,
		},
		{
			name:    "os entry without an id",
			modules: []SELinuxModule{entry(SELinuxOS{Major: 9})},
			wantErr: true,
		},
		{
			name: "sourced module",
			modules: []SELinuxModule{
				{
					Name:        "engine",
					Source:      "https://example.com/engine-selinux.tar.gz",
					ExtractPath: "selinux/el9/engine.pp",
				},
			},
		},
		{
			name: "neither cil nor source",
			modules: []SELinuxModule{
				{
					Name: "engine",
				},
			},
			wantErr: true,
		},
		{
			name: "both cil and source",
			modules: []SELinuxModule{
				{
					Name:   "engine",
					CIL:    "(block engine)",
					Source: "engine.cil",
				},
			},
			wantErr: true,
		},
		{
			name: "shasum without a source",
			modules: []SELinuxModule{
				{
					Name:   "engine",
					CIL:    "(block engine)",
					Shasum: "0123",
				},
			},
			wantErr: true,
		},
		{
			name: "source that is not a module file",
			modules: []SELinuxModule{
				{
					Name:   "engine",
					Source: "https://example.com/engine-selinux.tar.gz",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SELinux{Modules: tt.modules}.Validate()
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

// TestSELinuxModuleFileName pins which field names the file, and that it keeps the extension semodule reads.
func TestSELinuxModuleFileName(t *testing.T) {
	tests := []struct {
		name    string
		module  SELinuxModule
		want    string
		wantErr bool
	}{
		{
			name: "inline cil",
			module: SELinuxModule{
				Name: "engine",
				CIL:  "(block engine)",
			},
			want: "engine.cil",
		},
		{
			name: "source names the file",
			module: SELinuxModule{
				Name:   "engine",
				Source: "policy/rke2.pp",
			},
			want: "engine.pp",
		},
		{
			name: "extractPath wins over the archive",
			module: SELinuxModule{
				Name:        "engine",
				Source:      "https://example.com/engine-selinux.tar.gz",
				ExtractPath: "selinux/el9/engine.cil",
			},
			want: "engine.cil",
		},
		{
			name: "layer names the file of an oci source",
			module: SELinuxModule{
				Name:   "engine",
				Source: "oci://registry.example.com/engine-selinux:v1.2.3",
				Layer:  "el9.pp",
			},
			want: "engine.pp",
		},
		{
			name: "oci source without a layer",
			module: SELinuxModule{
				Name:   "engine",
				Source: "oci://registry.example.com/engine-selinux:v1.2.3",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.module.FileName()
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

// TestSELinuxModuleFilesKeepsTheIndex pins that an inline module still takes a slot, so an index names one module everywhere.
func TestSELinuxModuleFilesKeepsTheIndex(t *testing.T) {
	files := SELinuxModuleFiles([]SELinuxModule{
		{
			Name: "inline",
			CIL:  "(block inline)",
		},
		{
			Name:        "engine",
			Source:      "https://example.com/engine-selinux.tar.gz",
			ExtractPath: "selinux/el9/engine.pp",
			Shasum:      "0123",
		},
	})

	require.Len(t, files, 2)
	require.Empty(t, files[0].Source)
	require.Equal(t, "/engine.pp", files[1].Target)
	require.Equal(t, "selinux/el9/engine.pp", files[1].ExtractPath)
	require.Equal(t, "0123", files[1].Shasum)
}
