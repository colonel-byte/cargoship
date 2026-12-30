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

	goyaml "github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
)

// TestZarfPackageFor holds the rendered zarf.yaml to the form the mirror guide documents.
func TestZarfPackageFor(t *testing.T) {
	pkg := zarfPackageFor("distros/rancher-k3s-multi", "1.36.4-k3s1", []string{
		"registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1-amd64",
		"registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1-arm64",
	})

	b, err := goyaml.Marshal(pkg)
	require.NoError(t, err)
	require.YAMLEq(t, `
kind: ZarfPackageConfig
metadata:
  name: distro-rancher-k3s-multi
  version: 1.36.4-k3s1
components:
  - name: distro
    required: true
    images:
      - registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1-amd64
      - registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1-arm64
`, string(b))
}
