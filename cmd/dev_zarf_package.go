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
	"context"
	"fmt"
	"os"

	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/config/lang"
	"github.com/colonel-byte/cargoship/pkg/distro"
	"github.com/spf13/cobra"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

type devZarfPackageOptions struct {
	outputDirectory string
	packageVerifyFlags
}

func newDevZarfPackageCommand() *cobra.Command {
	o := devZarfPackageOptions{}
	cmd := &cobra.Command{
		Use:     "package [ARCHIVE]",
		Args:    cobra.ExactArgs(1),
		Short:   lang.CmdDevZarfPackageShort,
		Long:    lang.CmdDevZarfPackageLong,
		Example: lang.CmdDevZarfPackageExample,
		PreRunE: o.preRunE,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.run(cmd.Context(), args[0])
		},
	}
	cmd.Flags().StringVarP(&o.outputDirectory, "output", "o", ".", lang.CmdDevZarfPackageFlagOutput)
	addVerifyFlags(cmd, &o.packageVerifyFlags)
	addBuildFlags(cmd)
	return cmd
}

func (o *devZarfPackageOptions) run(ctx context.Context, source string) error {
	// Checked here because distro.Load would also take a reference or a URL, and this command is offline.
	info, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("unable to read the package archive: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory, not a package archive", source)
	}
	disLayout, err := distro.Load(ctx, source, distro.LoadOptions{
		VerificationStrategy: o.verify.toStrategy(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(),
	})
	if err != nil {
		return err
	}
	defer disLayout.Cleanup() //nolint:errcheck

	pkgPath, err := distro.ArchiveZarfPackage(ctx, disLayout, config.CLIArch, o.outputDirectory)
	if err != nil {
		return err
	}
	logger.From(ctx).Info("zarf package written", "path", pkgPath)
	return nil
}
