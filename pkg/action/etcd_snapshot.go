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

package action

import (
	"context"
	"fmt"

	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// DefaultSnapshotName is what a saved snapshot is called when the caller names none.
const DefaultSnapshotName = "on-demand"

// EtcdSnapshotOptions struct
type EtcdSnapshotOptions struct {
	// Manager is the phase manager
	Manager *phase.Manager
	// List lists the snapshots every controller holds, and saves nothing
	List bool
	// Name is what a saved snapshot is called, DefaultSnapshotName when empty. Unused when List is set
	Name string
}

// EtcdSnapshot state logic
type EtcdSnapshot struct {
	EtcdSnapshotOptions
	Phases phase.Phases
	// snapshot is the phase that talks to the controllers, retained so Results can read what they said.
	snapshot *phase.EtcdSnapshot
}

// NewEtcdSnapshot saves an etcd snapshot on one controller, or lists the snapshots on all of them
func NewEtcdSnapshot(opts EtcdSnapshotOptions) (*EtcdSnapshot, error) {
	d, err := DistroModule(opts.Manager.DistroID)
	if err != nil {
		return nil, err
	}
	// Checked here as well as in the phase, so an unsupported engine or a bad name connects to nothing.
	if _, ok := d.(distrocfg.Snapshotter); !ok {
		return nil, fmt.Errorf("%w: %s", phase.ErrSnapshotsUnsupported, opts.Manager.DistroID)
	}
	if opts.Name == "" {
		opts.Name = DefaultSnapshotName
	}
	if !opts.List {
		if err := distrocfg.ValidateSnapshotName(opts.Name); err != nil {
			return nil, err
		}
	}

	snapshot := &phase.EtcdSnapshot{
		Distro: d,
		List:   opts.List,
		Name:   opts.Name,
	}

	return &EtcdSnapshot{
		EtcdSnapshotOptions: opts,
		snapshot:            snapshot,
		Phases: phase.Phases{
			&phase.Connect{},
			&phase.DetectOS{},
			&phase.GatherFacts{},
			snapshot,
			&phase.Disconnect{},
		},
	}, nil
}

// Results is what each controller's engine printed, in inventory order. Read it after Run, and
// after a failed one too: a listing keeps the controllers that answered.
func (a EtcdSnapshot) Results() []phase.SnapshotResult {
	return a.snapshot.Results()
}

// Run the actions
func (a EtcdSnapshot) Run(ctx context.Context) error {
	a.Manager.SetPhases(a.Phases)

	if result := a.Manager.Run(ctx); result != nil {
		logger.From(ctx).Info("etcd-snapshot failed", "error", result)
		return result
	}
	return nil
}

// EtcdRestoreOptions struct
type EtcdRestoreOptions struct {
	// Manager is the phase manager
	Manager *phase.Manager
	// Host names the controller that holds the snapshot, by hostname or by the address the
	// configuration connects through. It is the one controller restored.
	Host string
	// Snapshot is the path of the snapshot file on that controller
	Snapshot string
}

// EtcdRestore state logic. Experimental.
type EtcdRestore struct {
	EtcdRestoreOptions
	Phases phase.Phases
	// restore is the phase that talks to the controllers, retained so its outcome can be read.
	restore *phase.EtcdRestore
}

// NewEtcdRestore restores an etcd snapshot on one controller, in place, and leaves every other controller stopped
func NewEtcdRestore(opts EtcdRestoreOptions) (*EtcdRestore, error) {
	d, err := DistroModule(opts.Manager.DistroID)
	if err != nil {
		return nil, err
	}
	// Checked here as well as in the phase, so an unsupported engine or a bad path connects to nothing.
	if _, ok := d.(distrocfg.Restorer); !ok {
		return nil, fmt.Errorf("%w: %s", phase.ErrRestoreUnsupported, opts.Manager.DistroID)
	}
	if err := distrocfg.ValidateSnapshotPath(opts.Snapshot); err != nil {
		return nil, err
	}
	if opts.Host == "" {
		return nil, fmt.Errorf("%w: none was named", phase.ErrRestoreHost)
	}

	restore := &phase.EtcdRestore{
		Distro:   d,
		Host:     opts.Host,
		Snapshot: opts.Snapshot,
	}
	lockPhase := &phase.Lock{}

	return &EtcdRestore{
		EtcdRestoreOptions: opts,
		restore:            restore,
		Phases: phase.Phases{
			&phase.Connect{},
			&phase.DetectOS{},
			// Locked, unlike a save: nothing else may change the controllers while etcd is down.
			lockPhase,
			&phase.GatherFacts{},
			restore,
			lockPhase.UnlockPhase(),
			&phase.Disconnect{},
		},
	}, nil
}

// Results is what the restored controller's engine printed. Read it after Run, and after a failed one too.
func (a EtcdRestore) Results() []phase.SnapshotResult {
	return a.restore.Results()
}

// Stopped names the controllers left with etcd stopped, which have to be reset and joined again.
func (a EtcdRestore) Stopped() []string {
	var names []string
	for _, h := range a.restore.Stopped() {
		// A hostname, configured or reported, is what reset's --target-hosts matches.
		switch {
		case h.Hostname != "":
			names = append(names, h.Hostname)
		case h.Metadata.Hostname != "":
			names = append(names, h.Metadata.Hostname)
		default:
			names = append(names, h.String())
		}
	}
	return names
}

// Run the actions
func (a EtcdRestore) Run(ctx context.Context) error {
	a.Manager.SetPhases(a.Phases)

	if result := a.Manager.Run(ctx); result != nil {
		logger.From(ctx).Info("etcd-snapshot restore failed", "error", result)
		return result
	}
	return nil
}
