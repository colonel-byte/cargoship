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
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	hostos "github.com/colonel-byte/cargoship/types/os"
	"github.com/stretchr/testify/require"
)

// sysctlConfigurer counts the applies and fails them on request.
type sysctlConfigurer struct {
	hostos.Configurer

	applied int
	err     error
}

func (c *sysctlConfigurer) ApplySysctl(_ hostos.Host, _ string) error {
	c.applied++
	return c.err
}

func TestPrepareHostSysctl(t *testing.T) {
	const rendered = "# sysctl generated from cargoship\nvm.max_map_count = 262144\n"

	cases := map[string]struct {
		files       map[string]string
		applyErr    error
		wantApplied int
		wantChanged bool
		wantFile    bool
	}{
		"missing file is written and applied": {
			files:       map[string]string{},
			wantApplied: 1,
			wantChanged: true,
			wantFile:    true,
		},
		"unchanged file is not applied again": {
			files:       map[string]string{sysctlConfPath: rendered},
			wantApplied: 0,
			wantChanged: false,
			wantFile:    true,
		},
		"out of sync file is rewritten and applied": {
			files:       map[string]string{sysctlConfPath: "vm.max_map_count = 1\n"},
			wantApplied: 1,
			wantChanged: true,
			wantFile:    true,
		},
		"legacy file is removed": {
			files:       map[string]string{legacySysctlConfPath: rendered},
			wantApplied: 1,
			wantChanged: true,
			wantFile:    true,
		},
		"failed apply removes the file so the next run retries": {
			files:       map[string]string{},
			applyErr:    errors.New("sysctl: cannot stat /proc/sys/net/bridge/bridge-nf-call-iptables"),
			wantApplied: 1,
			wantChanged: true,
			wantFile:    false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := &distro.Distro{}
			d.Spec.Config.OS.Sysctl = map[string]string{"vm.max_map_count": "262144"}
			p := &PrepareHosts{d: d}
			p.SetManager(&Manager{Distro: d})

			fsys := &fileFS{files: tc.files}
			cfg := &sysctlConfigurer{err: tc.applyErr}
			h := &cluster.Host{Configurer: cfg}
			h.SetFS(fsys)

			err := p.prepareHost(context.Background(), h)
			if tc.applyErr != nil {
				require.ErrorIs(t, err, tc.applyErr)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tc.wantApplied, cfg.applied)
			require.Equal(t, tc.wantChanged, p.Changed())
			require.Equal(t, tc.wantFile, fsys.FileExist(sysctlConfPath))
			require.False(t, fsys.FileExist(legacySysctlConfPath))
			if tc.wantFile {
				require.Equal(t, rendered, fsys.files[sysctlConfPath])
			}
		})
	}
}
