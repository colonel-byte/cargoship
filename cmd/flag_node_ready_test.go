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

package cmd

import (
	"testing"
	"time"

	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/stretchr/testify/require"
)

func TestNodeReadyFlagsParse(t *testing.T) {
	got, err := nodeReadyFlags{interval: "5s", passes: 2}.parse()
	require.NoError(t, err)
	require.Equal(t, phase.NodeReady{Interval: 5 * time.Second, Passes: 2}, got)

	for name, bad := range map[string]nodeReadyFlags{
		"no unit":       {interval: "5", passes: 2},
		"zero interval": {interval: "0s", passes: 2},
		"zero passes":   {interval: "5s", passes: 0},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := bad.parse()
			require.ErrorContains(t, err, "--node-ready-")
		})
	}
}
