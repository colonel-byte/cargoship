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

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

// TestNodeOf holds a host to its own node when the engine config gave that node another name.
func TestNodeOf(t *testing.T) {
	nodes := make([]kubectlNode, 2)
	nodes[0].Metadata.Name = "kc0"
	nodes[0].Status.Addresses = []kubectlNodeAddress{{Address: "10.84.10.20"}}
	nodes[1].Metadata.Name = "renamed"
	nodes[1].Status.Addresses = []kubectlNodeAddress{{Address: "10.84.10.21"}}

	for _, tc := range []struct {
		name string
		host *cluster.Host
		want *kubectlNode
	}{
		{
			name: "by hostname, whatever its case",
			host: &cluster.Host{
				Hostname: "KC0",
			},
			want: &nodes[0],
		},
		{
			name: "by address when the node was renamed",
			host: &cluster.Host{
				Hostname:       "kw0",
				PrivateAddress: "10.84.10.21",
			},
			want: &nodes[1],
		},
		{
			name: "not joined",
			host: &cluster.Host{
				Hostname: "kw1",
			},
			want: nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Same(t, tc.want, nodeOf(tc.host, nodes))
		})
	}
}
