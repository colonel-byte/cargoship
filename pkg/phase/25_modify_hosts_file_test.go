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

func TestRenderHostsFile(t *testing.T) {
	const content = "127.0.0.1 localhost\n10.0.0.50 registry.example.org # added by hand\n"
	nodes := map[string][]string{
		"10.0.0.1": {"kc0"},
		"10.0.0.2": {"kw0"},
		"10.0.0.3": {"kw1"},
	}

	full, err := renderHostsFile(content, nodes)
	require.NoError(t, err)
	require.Contains(t, full, "kw1")

	again, err := renderHostsFile(full, nodes)
	require.NoError(t, err)
	require.Equal(t, full, again, "a file that is already correct must render back unchanged")

	delete(nodes, "10.0.0.3")
	shrunk, err := renderHostsFile(full, nodes)
	require.NoError(t, err)
	require.NotContains(t, shrunk, "10.0.0.3", "a host that left the config is still named")
	require.NotContains(t, shrunk, "kw1")
	for _, kept := range []string{"localhost", "registry.example.org", "added by hand", "kc0", "kw0"} {
		require.Contains(t, shrunk, kept)
	}
}
