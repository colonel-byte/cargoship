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

package examples

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/pkg/helmvalues"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// TestUpstreamValuesMatchTheirSchema is TestValuesTemplatesMatchTheirSchemas for the upstream
// flavors, which are rendered from their own data and so are not in exampleDistros.
func TestUpstreamValuesMatchTheirSchema(t *testing.T) {
	cargoshipSchema, err := cargoshipValuesSchema()
	require.NoError(t, err)
	data := map[string]any{"CNI": map[string]any{"Name": "canal"}, "CargoshipSchema": cargoshipSchema}

	var schema helmvalues.Schema
	values := map[string]any{}
	for _, path := range upstreamValues {
		rendered := renderValuesTemplate(t, filepath.Join(repoRoot, path), data)
		if strings.HasSuffix(path, ".json.tmpl") {
			s, err := helmvalues.ParseSchema(filepath.Base(path), []byte(rendered))
			require.NoError(t, err, "schema %s does not parse", path)
			schema = s
			continue
		}
		require.NoError(t, yaml.Unmarshal([]byte(rendered), &values), "values %s do not parse", path)
	}
	require.NoError(t, schema.Validate(values), "rendered values do not satisfy the rendered schema")

	// The block is open at every level, so a key from a newer cargoship - or a misspelt one - builds.
	for _, open := range []map[string]any{
		{"cargoship": map[string]any{"foo": true}},
		{"cargoship": map[string]any{"etcd": map[string]any{"defrag": true}}},
		{"cargoship": map[string]any{"ectd": map[string]any{"snapshot": map[string]any{"enabled": true}}}},
		{"cargoship": map[string]any{"etcd": map[string]any{"snapshto": map[string]any{"enabled": true}}}},
		snapshotValues(map[string]any{"compress": true}),
		snapshotValues(map[string]any{"enabeld": true}),
	} {
		require.NoError(t, schema.Validate(open), "the schema refused %v", open)
	}
	// Only the cargoship subtree opens: the package's own root stays closed.
	require.Error(t, schema.Validate(map[string]any{"cargoshp": map[string]any{}}), "the schema accepted an unknown root key")
	require.Error(t, schema.Validate(snapshotValues(map[string]any{"retention": 0})), "the schema accepted a retention of zero")

	// Cargoship checks these again itself; the schema is what tells an operator before an install.
	for _, dir := range []string{"relative/path", "/var/lib/$(id)", `/var/lib/a"b`, "/var/lib/a b"} {
		err := schema.Validate(snapshotValues(map[string]any{"dir": dir}))
		require.Error(t, err, "the schema accepted %q", dir)
	}
	// The pattern checks the shape of a cron expression, so an editor flags these while they are typed.
	for _, schedule := range []string{"0 */12 * * *", "30 3 * * 1-5", "0 8-18/2 * * *", "0 1,13 * * *", "@daily", "@weekly"} {
		err := schema.Validate(snapshotValues(map[string]any{"schedule": schedule}))
		require.NoError(t, err, "the schema refused %q", schedule)
	}
	for _, schedule := range []string{"@every 5m", "@reboot", "0 0 1 JAN *", "0 0 */12 * * *", "0 0 * *", "daily", "0 0 * * *\nUnit=other.service", "0 0 * * $(id)"} {
		err := schema.Validate(snapshotValues(map[string]any{"schedule": schedule}))
		require.Error(t, err, "the schema accepted %q", schedule)
	}
}

func TestUpstreamEtcdRelease(t *testing.T) {
	tests := []struct {
		name     string
		imageTag string
		want     string
	}{
		{
			name:     "first build of a release",
			imageTag: "3.6.6-0",
			want:     "v3.6.6",
		},
		{
			name:     "tag with no build suffix",
			imageTag: "3.7.0",
			want:     "v3.7.0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, upstreamEtcdRelease(tt.imageTag))
		})
	}
}

// snapshotValues nests settings where the package's values hold them.
func snapshotValues(settings map[string]any) map[string]any {
	return map[string]any{
		"cargoship": map[string]any{
			"etcd": map[string]any{"snapshot": settings},
		},
	}
}
