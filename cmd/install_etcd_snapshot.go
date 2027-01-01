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
	"io"
	"strings"

	"github.com/colonel-byte/cargoship/config/lang"
	"github.com/colonel-byte/cargoship/pkg/action"
	"github.com/colonel-byte/cargoship/pkg/packager/load"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/pkg/riglogger"
	"github.com/spf13/cobra"
)

type installEtcdSnapshotOptions struct {
	InstallCommon
	distro string
	name   string
	list   bool
	// The three below are restore's alone.
	host     string
	snapshot string
	confirm  bool
}

func newInstallEtcdSnapshotCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "etcd-snapshot",
		Aliases: []string{"etcd"},
		Short:   lang.CmdDistroEtcdSnapshotShort,
		Long:    lang.CmdDistroEtcdSnapshotLong,
		Example: lang.CmdDistroEtcdSnapshotExample,
		GroupID: lang.RootGroupInstallID,
	}

	cmd.AddCommand(newInstallEtcdSnapshotSaveCommand())
	cmd.AddCommand(newInstallEtcdSnapshotLsCommand())
	cmd.AddCommand(newInstallEtcdSnapshotRestoreCommand())

	return cmd
}

func newInstallEtcdSnapshotSaveCommand() *cobra.Command {
	o := installEtcdSnapshotOptions{}
	cmd := &cobra.Command{
		Use:     "save",
		Args:    cobra.ExactArgs(0),
		Short:   lang.CmdDistroEtcdSnapshotSaveShort,
		Long:    lang.CmdDistroEtcdSnapshotSaveLong,
		Example: lang.CmdDistroEtcdSnapshotSaveExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	o.registerFlags(cmd)
	// --name is a decision about one snapshot, so it is a flag only and has no config-file key.
	cmd.Flags().StringVar(&o.name, InstallSnapshotName, action.DefaultSnapshotName, lang.CmdInstallFlagEtcdSnapshotName)

	return cmd
}

func newInstallEtcdSnapshotLsCommand() *cobra.Command {
	o := installEtcdSnapshotOptions{list: true}
	cmd := &cobra.Command{
		Use:     "ls",
		Args:    cobra.ExactArgs(0),
		Short:   lang.CmdDistroEtcdSnapshotLsShort,
		Long:    lang.CmdDistroEtcdSnapshotLsLong,
		Example: lang.CmdDistroEtcdSnapshotLsExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	o.registerFlags(cmd)

	return cmd
}

func newInstallEtcdSnapshotRestoreCommand() *cobra.Command {
	o := installEtcdSnapshotOptions{}
	cmd := &cobra.Command{
		Use:     "restore",
		Args:    cobra.ExactArgs(0),
		Short:   lang.CmdDistroEtcdSnapshotRestoreShort,
		Long:    lang.CmdDistroEtcdSnapshotRestoreLong,
		Example: lang.CmdDistroEtcdSnapshotRestoreExample,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runRestore(cmd.Context(), cmd.OutOrStdout())
		},
	}

	o.registerFlags(cmd)
	// Which snapshot, where, and whether to go ahead are decisions about one restore, so none has a config-file key.
	cmd.Flags().StringVar(&o.host, InstallSnapshotHost, "", lang.CmdInstallFlagEtcdSnapshotHost)
	cmd.Flags().StringVar(&o.snapshot, InstallSnapshotPath, "", lang.CmdInstallFlagEtcdSnapshotPath)
	cmd.Flags().BoolVar(&o.confirm, InstallConfirm, false, lang.CmdInstallFlagEtcdSnapshotConfirm)
	markRequired(cmd, InstallSnapshotHost)
	markRequired(cmd, InstallSnapshotPath)

	return cmd
}

// registerFlags adds the flags save and ls share, the two kube-config also takes to find a cluster.
func (o *installEtcdSnapshotOptions) registerFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.config, InstallConfig, "", lang.CmdInstallFlagConfig)
	cmd.Flags().StringVarP(&o.distro, InstallDistro, "D", resolvedConfig.DistroOpts.Type, lang.CmdInstallFlagEtcdSnapshotDistro)
}

func (o *installEtcdSnapshotOptions) run(ctx context.Context, out io.Writer) error {
	if err := checkClusterConfig(o.config); err != nil {
		return err
	}

	// Built before anything is loaded, so a bad --name or an unsupported engine connects to nothing.
	snapshot, err := action.NewEtcdSnapshot(action.EtcdSnapshotOptions{
		Manager: &phase.Manager{
			DistroID: o.distro,
		},
		List: o.list,
		Name: o.name,
	})
	if err != nil {
		return err
	}

	if err := riglogger.RigLogger(ctx); err != nil {
		return err
	}

	clusterDef, err := load.ClusterDefinition(ctx, o.config, load.ClusterOptions{})
	if err != nil {
		return err
	}
	// Only a controller runs etcd, so no worker is connected to.
	clusterDef.Spec.Hosts = clusterDef.Spec.Hosts.Controllers()
	snapshot.Manager.Config = &clusterDef

	runErr := snapshot.Run(ctx)
	// Printed after a failed run too: a listing keeps the nodes that answered.
	printSnapshotResults(out, snapshot.Results())
	return runErr
}

// printSnapshotResults writes one block per node: its name, then what its engine printed.
func printSnapshotResults(out io.Writer, results []phase.SnapshotResult) {
	for _, result := range results {
		fmt.Fprintf(out, "==> %s <==\n%s\n\n", result.Host, strings.TrimRight(result.Output, "\n"))
	}
}

func (o *installEtcdSnapshotOptions) runRestore(ctx context.Context, out io.Writer) error {
	if err := checkClusterConfig(o.config); err != nil {
		return err
	}

	// Built before the confirmation is asked for, so a bad path or an unsupported engine is what gets reported.
	restore, err := action.NewEtcdRestore(action.EtcdRestoreOptions{
		Manager: &phase.Manager{
			DistroID: o.distro,
		},
		Host:     o.host,
		Snapshot: o.snapshot,
	})
	if err != nil {
		return err
	}
	if !o.confirm {
		return fmt.Errorf("%w: this is experimental, stops etcd on every control-plane node and replaces the cluster's whole state with %s; pass --%s to proceed",
			ErrConfirmRequired, o.snapshot, InstallConfirm)
	}

	if err := riglogger.RigLogger(ctx); err != nil {
		return err
	}

	clusterDef, err := load.ClusterDefinition(ctx, o.config, load.ClusterOptions{})
	if err != nil {
		return err
	}
	// Only a controller runs etcd, so no worker is connected to.
	clusterDef.Spec.Hosts = clusterDef.Spec.Hosts.Controllers()
	restore.Manager.Config = &clusterDef

	runErr := restore.Run(ctx)
	// Printed after a failed run too: the engine's output is what says how far it got.
	printSnapshotResults(out, restore.Results())
	if runErr != nil {
		return runErr
	}
	printRestoreNextSteps(out, o.config, o.distro, restore.Stopped())
	return nil
}

// printRestoreNextSteps says what the restore left for the operator: the controllers still stopped, and how to bring them back.
func printRestoreNextSteps(out io.Writer, config, distro string, stopped []string) {
	fmt.Fprintln(out, "The snapshot is restored, and that node is now the only etcd member. This command is experimental: check the cluster before relying on it.")
	if len(stopped) == 0 {
		return
	}
	fmt.Fprintf(out, "\netcd and the API server are still stopped on: %s\n", strings.Join(stopped, ", "))
	fmt.Fprintln(out, "Reset those nodes one run at a time, then apply the cluster's package again to join them:")
	fmt.Fprintln(out)
	// One command a node: a reset refuses to remove more than one controller in a run.
	for _, host := range stopped {
		fmt.Fprintf(out, "  cargoship reset --config %s --distro %s --target-hosts %s --confirm\n", config, distro, host)
	}
	fmt.Fprintf(out, "  cargoship apply --config %s <the package and flags the cluster was installed with> --confirm\n", config)
}
