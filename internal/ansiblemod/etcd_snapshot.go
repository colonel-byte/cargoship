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

package ansiblemod

import (
	"context"
	"fmt"

	"github.com/colonel-byte/cargoship/pkg/phase"
)

const (
	snapshotSave = "save"
	snapshotList = "ls"
	// snapshotRestore is experimental, and runs only with confirm set.
	snapshotRestore = "restore"
)

// etcdSnapshotParams is the cargoship_etcd_snapshot module's parameter surface.
type etcdSnapshotParams struct {
	common

	// Command is the subcommand to run: save, ls or restore.
	Command string `json:"command"`
	// Distro is the distro the cluster runs.
	Distro string `json:"distro"`
	// Name is what a saved snapshot is called. Only save takes it.
	Name string `json:"name"`
	// Host names the controller that holds the snapshot and is restored. Only restore takes it.
	Host string `json:"host"`
	// Snapshot is the path of the snapshot file on that controller. Only restore takes it.
	Snapshot string `json:"snapshot"`
	// Confirm must be true for a restore to run. A pointer, so that it renders no flag when unset.
	Confirm *bool `json:"confirm"`
}

// validate holds command to the three subcommands, and each parameter to the one that takes it.
func (p *etcdSnapshotParams) validate() error {
	if err := p.common.validate(); err != nil {
		return err
	}
	restoreOnly := p.Host != "" || p.Snapshot != "" || p.Confirm != nil
	switch p.Command {
	case snapshotSave:
	case snapshotList, snapshotRestore:
		if p.Name != "" {
			return fmt.Errorf(`the "name" parameter names a snapshot to save, and "command" is %q`, p.Command)
		}
	default:
		return fmt.Errorf(`the "command" parameter is required and is %q, %q or %q, got %q`, snapshotSave, snapshotList, snapshotRestore, p.Command)
	}
	if p.Command != snapshotRestore {
		if restoreOnly {
			return fmt.Errorf(`the "host", "snapshot" and "confirm" parameters belong to a restore, and "command" is %q`, p.Command)
		}
		return nil
	}
	if p.Host == "" || p.Snapshot == "" {
		return fmt.Errorf(`a restore needs both the "host" and "snapshot" parameters`)
	}
	// Other modules treat the task as the confirmation. A restore replaces the cluster's state, so it asks to be told twice.
	if p.Confirm == nil || !*p.Confirm {
		return fmt.Errorf(`a restore is experimental and replaces the cluster's whole state: set the "confirm" parameter to true to run it`)
	}
	return nil
}

// runEtcdSnapshot saves an etcd snapshot on a controller, lists the ones every controller holds, or restores one.
func runEtcdSnapshot(ctx context.Context, exec Exec, args *Args, resp *Response) error {
	var p etcdSnapshotParams
	if err := args.Params(&p); err != nil {
		return err
	}
	if err := p.validate(); err != nil {
		return err
	}

	msg := messages{
		done: "saved an etcd snapshot",
		// A save has no dry run, so there is nothing safe to do under check mode. See runAction.
		noCheck: "check mode: cargoship etcd-snapshot save has no dry run, so the task was skipped rather than run",
	}
	switch p.Command {
	case snapshotList:
		// A listing changes no host, so check mode runs it as it is.
		msg = messages{
			done:  "listed the etcd snapshots",
			check: "listed the etcd snapshots",
		}
	case snapshotRestore:
		msg = messages{
			done:    "restored an etcd snapshot on one controller",
			noCheck: "check mode: cargoship etcd-snapshot restore has no dry run, so the task was skipped rather than run",
		}
	}

	// The command prints the engine's text to a standard output this process has taken over, so
	// it comes back on the context instead. It is kept on a failed run: a listing reports the
	// controllers that answered.
	var sink *phase.SnapshotSink
	err := runAction(ctx, func(ctx context.Context, argv []string) error {
		ctx, sink = phase.WithSnapshotSink(ctx)
		return exec(ctx, argv)
	}, resp, &p.common, args.Control,
		func(inventory string) []string {
			return buildEtcdSnapshotArgs(&p, inventory, args.Control)
		}, msg)
	if sink != nil {
		resp.Cargoship.Snapshots = sink.Results()
	}
	return err
}

// buildEtcdSnapshotArgs renders the parameters as the command line an operator would have typed.
//
// There is no --dry-run on any subcommand, and --confirm is rendered only from the restore's own parameter.
func buildEtcdSnapshotArgs(p *etcdSnapshotParams, inventory string, control Control) []string {
	c := begin("etcd-snapshot", []string{p.Command}, inventory, control, surface{})

	c.flag(flagDistro, p.Distro)
	c.flag(flagName, p.Name)
	c.flag(flagHost, p.Host)
	c.flag(flagSnapshot, p.Snapshot)
	c.boolFlag(flagConfirm, p.Confirm)
	p.finish(c, control)

	return c.args()
}
