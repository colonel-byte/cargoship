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
)

// etcdSnapshotParams is the cargoship_etcd_snapshot module's parameter surface.
type etcdSnapshotParams struct {
	common

	// Command is the subcommand to run, save or ls.
	Command string `json:"command"`
	// Distro is the distro the cluster runs.
	Distro string `json:"distro"`
	// Name is what a saved snapshot is called. Only save takes it.
	Name string `json:"name"`
}

// validate holds command to the two subcommands, and name to the one that takes it.
func (p *etcdSnapshotParams) validate() error {
	if err := p.common.validate(); err != nil {
		return err
	}
	switch p.Command {
	case snapshotSave:
	case snapshotList:
		if p.Name != "" {
			return fmt.Errorf(`the "name" parameter names a snapshot to save, and "command" is %q`, snapshotList)
		}
	default:
		return fmt.Errorf(`the "command" parameter is required and is %q or %q, got %q`, snapshotSave, snapshotList, p.Command)
	}
	return nil
}

// runEtcdSnapshot saves an etcd snapshot on a controller, or lists the ones every controller holds.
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
	if p.Command == snapshotList {
		// A listing changes no host, so check mode runs it as it is.
		msg = messages{
			done:  "listed the etcd snapshots",
			check: "listed the etcd snapshots",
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
// There is no --confirm and no --dry-run: neither subcommand has either.
func buildEtcdSnapshotArgs(p *etcdSnapshotParams, inventory string, control Control) []string {
	c := begin("etcd-snapshot", []string{p.Command}, inventory, control, surface{})

	c.flag(flagDistro, p.Distro)
	c.flag(flagName, p.Name)
	p.finish(c, control)

	return c.args()
}
