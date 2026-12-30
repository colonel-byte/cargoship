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
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/config/lang"
	"github.com/colonel-byte/cargoship/pkg/coci"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	goyaml "github.com/goccy/go-yaml"
	"github.com/spf13/cobra"
	"github.com/zarf-dev/zarf/src/api/v1beta1"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	oci "github.com/zarf-dev/zarf/src/pkg/oci/v2"
)

func newDevZarfYAMLCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "zarf-yaml [REFERENCE]",
		Args:    cobra.ExactArgs(1),
		Short:   lang.CmdDevZarfYAMLShort,
		Long:    lang.CmdDevZarfYAMLLong,
		Example: lang.CmdDevZarfYAMLExample,
		RunE:    runDevZarfYAML,
	}
	addRegistryFlags(cmd)
	return cmd
}

func runDevZarfYAML(cmd *cobra.Command, args []string) error {
	if !helpers.IsOCIURL(args[0]) {
		return errors.New("the reference must be prefixed with 'oci://'")
	}
	reference := strings.TrimPrefix(args[0], helpers.OCIURLPrefix)

	remote, err := coci.NewRemote(cmd.Context(), reference, coci.PlatformForArch(config.GetArch()),
		oci.RemoteOptions{PlainHTTP: plainHTTP, InsecureSkipTLSVerify: insecureSkipTLSVerify})
	if err != nil {
		return err
	}
	images, byDigest, err := remote.ManifestRefs(cmd.Context())
	if err != nil {
		return err
	}
	if byDigest {
		logger.From(cmd.Context()).Warn("the package has no per-architecture tags, so it is listed by digest: zarf's prune can abort on an image known only by digest, and publishing the package again writes the tags")
	}

	ref := remote.Reference()
	b, err := goyaml.Marshal(zarfPackageFor(ref.Repository(), ref.GetReference(), images))
	if err != nil {
		return fmt.Errorf("could not marshal the zarf package: %w", err)
	}
	_, err = cmd.OutOrStdout().Write(b)
	return err
}

// zarfPackageFor returns a Zarf package that lists a published distro package's manifests as
// images, which is what keeps the package through a `zarf tools registry prune`.
func zarfPackageFor(repository, tag string, images []string) v1beta1.Package {
	component := v1beta1.Component{Name: "distro"}
	for _, image := range images {
		component.Images = append(component.Images, v1beta1.Image{Name: image})
	}
	return v1beta1.Package{
		APIVersion: v1beta1.APIVersion,
		Kind:       v1beta1.ZarfPackageConfig,
		Metadata: v1beta1.PackageMetadata{
			Name:    "distro-" + path.Base(repository),
			Version: tag,
		},
		Components: []v1beta1.Component{component},
	}
}
