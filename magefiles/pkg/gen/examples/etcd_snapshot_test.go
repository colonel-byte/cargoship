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
	data := map[string]any{"CNI": map[string]any{"Name": "canal"}}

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

	// Cargoship checks these again itself; the schema is what tells an operator before an install.
	for _, dir := range []string{"relative/path", "/var/lib/$(id)", `/var/lib/a"b`, "/var/lib/a b"} {
		err := schema.Validate(map[string]any{"etcdSnapshot": map[string]any{"dir": dir}})
		require.Error(t, err, "the schema accepted %q", dir)
	}
	err := schema.Validate(map[string]any{"etcdSnapshot": map[string]any{"schedule": "daily\nUnit=other.service"}})
	require.Error(t, err, "the schema accepted a schedule of two lines")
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
