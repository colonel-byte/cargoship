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
