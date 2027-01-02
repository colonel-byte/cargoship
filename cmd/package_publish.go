// Copyright 2021 zarf authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from zarf:
// https://github.com/zarf-dev/zarf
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
	"errors"
	"fmt"
	"strings"

	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/config/lang"
	"github.com/colonel-byte/cargoship/pkg/distro"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	"github.com/colonel-byte/cargoship/pkg/lint"
	"github.com/colonel-byte/cargoship/pkg/signing"
	"github.com/oras-project/oras-go/v3/registry/remote/properties"
	"github.com/spf13/cobra"
	zlang "github.com/zarf-dev/zarf/src/config/lang"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

type packagePublishOptions struct {
	retries int
	// registryOverrides  []string
	ociConcurrency     int
	signingKeyPath     string
	signingKeyPassword string
	confirm            bool
	tag                string
	record             bool
	archTags           bool
	packageVerifyFlags
}

func newPackagePublishCommand() *cobra.Command {
	o := packagePublishOptions{}
	cmd := &cobra.Command{
		Use:     "publish [Package] [REPOSITORY]",
		Args:    cobra.ExactArgs(2),
		Short:   lang.CmdDistroPublishShort,
		Long:    lang.CmdDistroPublishLong,
		Example: lang.CmdDistroPublishExample,
		GroupID: lang.RootGroupPackageID,
		PreRunE: o.preRunE,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			return o.run(ctx, cmd, args)
		},
	}

	cmd.Flags().BoolVar(&o.confirm, "confirm", false, lang.CmdPackagePublishFlagConfirm)
	cmd.Flags().IntVar(&o.retries, "retries", resolvedConfig.DistroOpts.Retry, lang.CmdPackageFlagRetries)
	cmd.Flags().StringVar(&o.signingKeyPath, "signing-key", resolvedConfig.DistroOpts.PublishOpts.SigningKey, lang.CmdPackagePublishFlagSigningKey)
	cmd.Flags().StringVar(&o.signingKeyPassword, "signing-key-pass", resolvedConfig.DistroOpts.PublishOpts.SigningKeyPassword, lang.CmdPackagePublishFlagSigningKeyPassword)
	cmd.Flags().StringVar(&o.tag, PackageTag, "", zlang.CmdPackagePublishFlagTag)
	cmd.Flags().BoolVar(&o.record, "record", false, lang.CmdPackagePublishFlagRecord)
	cmd.Flags().BoolVar(&o.archTags, "arch-tags", resolvedConfig.DistroOpts.PublishOpts.ArchTags, lang.CmdPackagePublishFlagArchTags)
	addVerifyFlags(cmd, &o.packageVerifyFlags)

	if err := registerFlagOCIConcurrency(cmd, &o.ociConcurrency); err != nil {
		logger.From(cmd.Context()).Debug("error when trying add shell completion", "error", err)
	}

	addBuildFlags(cmd)
	addRegistryFlags(cmd)

	return cmd
}

func (o *packagePublishOptions) run(ctx context.Context, _ *cobra.Command, args []string) error {
	l := logger.From(ctx)
	distroSource := args[0]

	if !helpers.IsOCIURL(args[1]) {
		return errors.New("registry must be prefixed with 'oci://'")
	}

	// Destination Repository
	parts := strings.Split(strings.TrimPrefix(args[1], helpers.OCIURLPrefix), "/")
	dstRef := properties.Reference{
		Registry:   parts[0],
		Repository: strings.Join(parts[1:], "/"),
	}
	err := dstRef.ValidateRegistry()
	if err != nil {
		return err
	}

	cachePath, err := getCachePath(ctx)
	if err != nil {
		return err
	}

	loadOpts := distro.LoadOptions{
		CachePath:            cachePath,
		Architecture:         config.CLIArch,
		VerificationStrategy: o.verify.toStrategy(),
		VerifyBlobOptions:    o.buildVerifyBlobOptions(),
	}

	distroLayout, err := distro.Load(ctx, distroSource, loadOpts)
	if err != nil {
		return err
	}
	defer func() {
		if cleanupErr := distroLayout.Cleanup(); cleanupErr != nil {
			l.Warn("failed to cleanup package layout", "error", cleanupErr)
		}
	}()

	// Overwrite=true because Publish always (re-)signs on publish; without it, a
	// package that already carries a signature bundle (e.g. re-publishing after a
	// fix) would fail with "file already exists" instead of replacing it.
	signOpts := signing.DefaultSignBlobOptions()
	signOpts.Key = o.signingKeyPath
	signOpts.Password = o.signingKeyPassword
	signOpts.Overwrite = true

	opt := distro.PublishOptions{
		CachePath:       cachePath,
		IsInteractive:   !o.confirm,
		OCIConcurrency:  o.ociConcurrency,
		RemoteOptions:   defaultRemoteOptions(),
		Registry:        &dstRef,
		SignBlobOptions: signOpts,
		Tag:             o.tag,
		Record:          o.record,
		SkipArchTags:    !o.archTags,
	}

	disPath, err := distro.Publish(ctx, distroLayout, dstRef, opt)
	if lintErr, ok := errors.AsType[*lint.LintError](err); ok {
		PrintFindings(ctx, lintErr)
	}
	if err != nil {
		return fmt.Errorf("failed to publish distro package: %w", err)
	}
	l.Debug("distro package published", "path", disPath)

	return nil
}
