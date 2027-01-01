// Copyright 2023 k0sctl authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from k0sctl:
// https://github.com/k0sproject/k0sctl
//
// Modifications Copyright 2026 colonel-byte.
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
	"os"

	"github.com/colonel-byte/cargoship/config/lang"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/pkg/riglogger"
	"github.com/colonel-byte/cargoship/pkg/throttle"
	"github.com/spf13/cobra"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

type installPrepareOptions struct {
	InstallCommon
}

func newInstallPrepareCommand() *cobra.Command {
	o := installPrepareOptions{}
	cmd := &cobra.Command{
		Use:     "prepare [Distro Package]",
		Args:    cobra.ExactArgs(1),
		Short:   lang.CmdDistroPrepareShort,
		Long:    lang.CmdDistroPrepareLong,
		Example: lang.CmdDistroPrepareExample,
		GroupID: lang.RootGroupInstallID,
		PreRunE: o.preRunE,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			return o.run(ctx, cmd, args)
		},
	}

	cmd.Flags().IntVarP(&o.concurrency, InstallConcurrency, "c", resolvedConfig.DistroOpts.Concurrency, lang.CmdInstallFlagConcurrency)
	cmd.Flags().StringVar(&o.uploadLimit, InstallUploadLimit, resolvedConfig.DistroOpts.UploadLimit, lang.CmdInstallFlagUploadLimit)
	cmd.Flags().StringVarP(&o.config, InstallConfig, "f", "", lang.CmdInstallFlagConfig)
	cmd.Flags().BoolVar(&o.confirm, InstallConfirm, false, lang.CmdInstallFlagConfirm)
	cmd.Flags().BoolVar(&o.dryRun, InstallDryRun, false, lang.CmdInstallFlagDryRun)
	registerFlagReceiptPath(cmd, &o.receiptPath)
	cmd.Flags().StringArrayVar(&o.values, InstallValues, nil, lang.CmdInstallFlagValues)
	registerFlagStrictValues(cmd, &o.strictValues)

	addVerifyFlags(cmd, &o.packageVerifyFlags)

	markRequired(cmd, InstallConfig)

	addBuildFlags(cmd)
	addTimeoutFlag(cmd)

	return cmd
}

func (o *installPrepareOptions) run(ctx context.Context, cmd *cobra.Command, args []string) error {
	l := logger.From(ctx)
	l.Warn("prepare is deprecated and will be removed; use apply instead, which runs the same preparation")

	// Opened before anything that can fail, so a run that never reaches its phases still leaves
	// a receipt saying so. runErr is what the receipt records as the outcome, which is why every
	// return below assigns it rather than returning directly.
	var (
		manager      *phase.Manager
		distroLayout *layout.DistroLayout
		runErr       error
	)
	ctx, finishReceipt, err := startReceipt(ctx, cmd, o.InstallCommon)
	if err != nil {
		return err
	}
	defer func() { finishReceipt(manager, args[0], distroLayout, runErr) }()

	// Before the package is read, so a mistyped limit costs nothing to find.
	if _, runErr = throttle.ParseRate(o.uploadLimit); runErr != nil {
		return runErr
	}

	d, runErr := preflightInstall(args[0], o.config, o.confirm, o.dryRun)
	if runErr != nil {
		return runErr
	}

	if runErr = riglogger.RigLogger(ctx); runErr != nil {
		return runErr
	}

	manager, distroLayout, runErr = initManager(ctx, args[0], o.InstallCommon)
	if runErr != nil {
		return runErr
	}
	// deletes the temp directory at the end of the apply phases
	defer func() {
		l.Debug("removing staging dir", "temp", manager.TempDirectory)
		if err := os.RemoveAll(manager.TempDirectory); err != nil {
			l.Warn("failed to remove", "folder", manager.TempDirectory)
		}
	}()

	manager.SetTimeout(d)

	opts := action.PrepareOptions{
		Manager:       manager,
		ModifyModules: true,
	}

	runErr = action.NewPrepare(opts).Run(ctx)
	return runErr
}
