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
	"errors"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

func TestEnableModules(t *testing.T) {
	const path = "/etc/modules-load.d/br_netfilter.conf"

	cases := map[string]struct {
		fsys       *fileFS
		wantAdded  bool
		wantFailed bool
	}{
		"added": {
			fsys:      &fileFS{},
			wantAdded: true,
		},
		"already there": {
			fsys: &fileFS{files: map[string]string{path: "br_netfilter"}},
		},
		"a write that fails stops the run rather than rebooting for nothing": {
			fsys:       &fileFS{writeErr: errors.New("read-only file system")},
			wantFailed: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := &cluster.Host{}
			h.SetFS(tc.fsys)
			p := &PrepareKernelModules{modules: []string{"br_netfilter"}}

			err := p.enableModules(context.Background(), h)
			require.Equal(t, tc.wantFailed, err != nil, "%v", err)
			require.Equal(t, tc.wantAdded, h.Metadata.ModulesAdded)
		})
	}
}
