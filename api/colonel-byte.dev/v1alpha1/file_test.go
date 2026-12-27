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

package v1alpha1

import (
	"testing"

	"github.com/colonel-byte/cargoship/api"
	"github.com/stretchr/testify/require"
)

func TestBinarySelectorMatchesArch(t *testing.T) {
	tests := []struct {
		name     string
		selector BinarySelector
		arch     api.Arch
		want     bool
	}{
		{
			name:     "empty list matches every architecture",
			selector: BinarySelector{},
			arch:     "arm64",
			want:     true,
		},
		{
			name:     "listed architecture matches",
			selector: BinarySelector{Arch: api.Arches{"amd64", "arm64"}},
			arch:     "arm64",
			want:     true,
		},
		{
			name:     "unlisted architecture does not match",
			selector: BinarySelector{Arch: api.Arches{"amd64"}},
			arch:     "arm64",
			want:     false,
		},
		{
			name:     "noarch matches every architecture",
			selector: BinarySelector{Arch: api.Arches{api.ArchNone}},
			arch:     "riscv64",
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.selector.MatchesArch(tt.arch); got != tt.want {
				t.Errorf("MatchesArch(%q) = %v, want %v", tt.arch, got, tt.want)
			}
		})
	}
}

func TestValidateSymlink(t *testing.T) {
	tests := []struct {
		name    string
		link    string
		wantErr bool
	}{
		{
			name: "absolute path",
			link: "/etc/systemd/system/multi-user.target.wants/k3s.service",
		},
		{
			name:    "relative path",
			link:    "bin/kubectl",
			wantErr: true,
		},
		{
			name:    "unclean path",
			link:    "/usr/local/bin/../bin/kubectl",
			wantErr: true,
		},
		{
			name:    "root",
			link:    "/",
			wantErr: true,
		},
		{
			name:    "the target itself",
			link:    "/etc/systemd/system/k3s.service",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSymlink(tt.link, "/etc/systemd/system/k3s.service")
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
