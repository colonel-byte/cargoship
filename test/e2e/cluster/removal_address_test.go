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

package cluster

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// Named from the repository root, where TestMain chdirs to.
const hostsAfterRemovalFixture = "test/e2e/cluster/testdata/hosts-after-removal"

// TestWholeAddress pins the pattern the removal walk looks for a removed host's address with. An
// empty address used to build one that matched every file, which failed the walk on containers.
func TestWholeAddress(t *testing.T) {
	t.Parallel()

	hosts, err := os.ReadFile(hostsAfterRemovalFixture)
	require.NoError(t, err)

	tests := []struct {
		name    string
		address string
		content string
		want    bool
		wantErr bool
	}{
		{
			name:    "an empty address is refused",
			address: "",
			wantErr: true,
		},
		{
			name:    "a name is refused",
			address: "not-an-ip",
			wantErr: true,
		},
		{
			name:    "the address at the start of a line",
			address: "10.0.0.7",
			content: "10.0.0.7 kw0",
			want:    true,
		},
		{
			name:    "a longer last octet",
			address: "10.0.0.7",
			content: "10.0.0.79 kw0",
			want:    false,
		},
		{
			name:    "a longer first octet",
			address: "10.0.0.7",
			content: "110.0.0.7 kw0",
			want:    false,
		},
		{
			name:    "the address at the end of the content",
			address: "10.0.0.7",
			content: "allow from 10.0.0.7",
			want:    true,
		},
		{
			name:    "the address in a firewall rule with a prefix length",
			address: "10.0.0.7",
			content: "saddr 10.0.0.7/32",
			want:    true,
		},
		{
			name:    "a hosts file that no longer names the address",
			address: "172.17.0.7",
			content: string(hosts),
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pattern, err := wholeAddress(tt.address)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, pattern.MatchString(tt.content))
		})
	}
}
