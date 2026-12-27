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

// This file holds the upstream path: upstream's config surface is kubeadm's real Go struct
// fields, so its keys are extracted as a nested tree from an API type rather than from a
// []cli.Flag{...} literal the way k3s and rke2 declare theirs.

package engineconfig

import (
	"fmt"
	"go/ast"
	"go/token"
	"maps"
	"os"
	"path/filepath"

	"github.com/colonel-byte/cargoship/pkg/engineconfig/extract"
	"github.com/colonel-byte/cargoship/pkg/engineconfig/gen"
)

const (
	// upstreamTypesFile holds kubeadm's v1beta4 API type declarations.
	upstreamTypesFile = "zz_types.go"
	// upstreamRootType is the struct upstream's `.spec.config.engine.config` is shaped like --
	// see the doc comment on it in types/distrocfg/upstream_kubeadm.go.
	upstreamRootType = "ClusterConfiguration"
	// upstreamKeysVar is the generated var name holding the extracted nested key tree.
	upstreamKeysVar = "ClusterConfigurationKeys"
)

// nestedDistro is a distro whose config surface is real Go struct fields rather than a flag set.
type nestedDistro struct {
	// name is the distro id, and its directory under thirdparty-src/.
	name string
	// rootFile declares rootType, the struct `.spec.config.engine.config` is shaped like.
	rootFile string
	rootType string
	// keysVar is the generated var name holding the extracted key tree.
	keysVar string
}

var nestedDistros = map[string]nestedDistro{
	"upstream": {
		name:     "upstream",
		rootFile: upstreamTypesFile,
		rootType: upstreamRootType,
		keysVar:  upstreamKeysVar,
	},
	"k0s": {
		name:     "k0s",
		rootFile: "zz_clusterconfig_types.go",
		rootType: "ClusterSpec",
		keysVar:  "ClusterSpecKeys",
	},
}

// generateNestedConfigVersion extracts a nested key tree from d's root struct. It is written as
// "server" so the caller's registration gate can treat the distro as done after one artifact;
// none of these has a separate agent target.
func generateNestedConfigVersion(d nestedDistro, version string) (map[string]bool, error) {
	srcDir := filepath.Join(ThirdpartySrcDir, d.name, version)
	pkgName := invalidPackageChars.ReplaceAllString(version, "_")
	outDir := filepath.Join(EngineConfigOut, d.name, pkgName)

	paths, err := filepath.Glob(filepath.Join(srcDir, "zz_*.go"))
	if err != nil {
		return nil, err
	}
	names := make([]string, len(paths))
	for i, path := range paths {
		names[i] = filepath.Base(path)
	}

	files, err := parseGoFiles(token.NewFileSet(), srcDir, names)
	if err != nil {
		return nil, err
	}
	root, ok := files[d.rootFile]
	if !ok {
		return nil, nil
	}
	// Files of another package are not siblings: upstream pulls kubeadm's constants too.
	maps.DeleteFunc(files, func(name string, f *ast.File) bool {
		return name == d.rootFile || f.Name.Name != root.Name.Name
	})

	node, err := extract.ExtractNestedKeys(root, d.rootType, astFileValues(files)...)
	if err != nil {
		return nil, fmt.Errorf("extracting %s: %w", d.rootType, err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	src, err := gen.GenerateNestedKeys(gen.NestedKeysOptions{
		PackageName: pkgName,
		VarName:     d.keysVar,
		Distro:      d.name,
		Version:     version,
		RootType:    d.rootType,
		Node:        node,
	})
	if err != nil {
		return nil, fmt.Errorf("generating %s: %w", d.rootType, err)
	}

	outPath := filepath.Join(outDir, "zz_"+d.name+"_config.go")
	if err := os.WriteFile(outPath, src, 0o644); err != nil {
		return nil, err
	}
	fmt.Printf("Successfully generated %s\n", outPath)

	written := map[string]bool{"server": true}
	if err := writeEngineComponents(outDir, pkgName, d.name, version, extract.Components{}); err != nil {
		return written, err
	}
	return written, nil
}
