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
