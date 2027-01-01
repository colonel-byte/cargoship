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
