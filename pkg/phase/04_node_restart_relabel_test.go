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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRelabelTargets(t *testing.T) {
	tests := []struct {
		name        string
		createdDirs []string
		uploaded    []string
		want        []string
	}{
		{
			name: "nothing placed",
			want: nil,
		},
		{
			name: "uploads are relabeled at their final path",
			uploaded: []string{
				"engine\t/usr/local/bin/rke2",
				"file\t/etc/systemd/system/rke2-server.service",
			},
			want: []string{
				"/etc/systemd/system/rke2-server.service",
				"/usr/local/bin/rke2",
			},
		},
		{
			name: "a path recorded twice and a directory created twice appear once",
			createdDirs: []string{
				"/var/lib/rancher",
				"/var/lib/rancher",
			},
			uploaded: []string{
				"image\t/var/lib/rancher/rke2/agent/images/core.tar.zst",
				"image\t/var/lib/rancher/rke2/agent/images/core.tar.zst",
			},
			want: []string{
				"/var/lib/rancher",
				"/var/lib/rancher/rke2/agent/images/core.tar.zst",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, relabelTargets(tt.createdDirs, tt.uploaded))
		})
	}
}

// TestRestoreconUploadsCommand holds the two flags that matter: never -F, and every path quoted.
func TestRestoreconUploadsCommand(t *testing.T) {
	got := restoreconUploadsCommand([]string{"/usr/local/bin/rke2", "/opt/it's here"})

	require.Equal(t, `restorecon -i -R '/usr/local/bin/rke2' '/opt/it'\''s here'`, got)
	require.NotContains(t, got, "-F")
}

// TestSymlinkCommand holds the guard: a path that is not a symlink is refused, never replaced.
func TestSymlinkCommand(t *testing.T) {
	got := symlinkCommand("/usr/local/bin/kubectl", "/usr/local/bin/rke2")

	require.Equal(t, `if [ -e '/usr/local/bin/kubectl' ] && [ ! -L '/usr/local/bin/kubectl' ]; then echo '/usr/local/bin/kubectl' exists and is not a symlink >&2; exit 1; fi; ln -sfn '/usr/local/bin/rke2' '/usr/local/bin/kubectl'`, got)
}
