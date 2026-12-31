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

package phase

import (
	"context"
	"errors"
	"fmt"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

// ErrSnapshotsUnsupported is returned for an engine cargoship cannot snapshot yet, which today is k0s.
var ErrSnapshotsUnsupported = errors.New("cargoship does not support etcd snapshots for this engine yet")

// SnapshotResult is what one controller's engine printed for a save or a listing.
type SnapshotResult struct {
	// Host names the controller the output came from.
	Host string `json:"host"`
	// Output is the engine's own text, unparsed.
	Output string `json:"output"`
}

type snapshotSinkKey struct{}

// SnapshotSink collects what an EtcdSnapshot phase run on its context was answered. It is how the
// Ansible module, which can only run the command and read an error back, gets the text. See ResultSink.
type SnapshotSink struct {
	results []SnapshotResult
}

// WithSnapshotSink returns a context carrying a sink, and the sink itself.
func WithSnapshotSink(ctx context.Context) (context.Context, *SnapshotSink) {
	s := &SnapshotSink{}
	return context.WithValue(ctx, snapshotSinkKey{}, s), s
}

// Results is what each controller answered, in inventory order.
func (s *SnapshotSink) Results() []SnapshotResult {
	return s.results
}

// EtcdSnapshot phase state
type EtcdSnapshot struct {
	GenericPhase
	Distro distrocfg.Distro
	// List lists the snapshots every controller holds, and saves nothing.
	List bool
	// Name is what a saved snapshot is called. Unused when List is set.
	Name string

	snapshotter distrocfg.Snapshotter
	hosts       cluster.Hosts
	results     []SnapshotResult
}

// Title for the phase
func (p *EtcdSnapshot) Title() string {
	if p.List {
		return "Listing the etcd snapshots on every controller"
	}
	return "Saving an etcd snapshot on a controller"
}

// Explanation about the current phase, used for documentation generation
func (p *EtcdSnapshot) Explanation() string {
	return "Saves a named etcd snapshot on the first running controller, or lists the snapshots every controller holds, with the engine's own tooling"
}

// Prepare the phase
func (p *EtcdSnapshot) Prepare(ctx context.Context, c *cluster.Cluster, _ *distro.Distro) error {
	snapshotter, ok := p.Distro.(distrocfg.Snapshotter)
	if !ok {
		return ErrSnapshotsUnsupported
	}
	p.snapshotter = snapshotter

	controllers := c.Spec.Hosts.Controllers()
	if p.List {
		// Snapshots are local to the controller that took them, so every one is asked.
		p.hosts = controllers
		return nil
	}
	if err := distrocfg.ValidateSnapshotName(p.Name); err != nil {
		return err
	}
	// One member's snapshot holds the whole keyspace, so one running controller is enough.
	leader := controllers.Find(func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, p.Distro.GetControllerService())
	})
	if leader == nil {
		return ErrNoControllers
	}
	p.hosts = cluster.Hosts{leader}
	return nil
}

// Run the phase
func (p *EtcdSnapshot) Run(ctx context.Context) error {
	// One host at a time, so the results stay in inventory order. A controller that fails does
	// not hide what the others answered.
	var errs []error
	for _, h := range p.hosts {
		var out string
		var err error
		if p.List {
			out, err = p.snapshotter.ListSnapshots(ctx, h)
		} else {
			out, err = p.snapshotter.SaveSnapshot(ctx, h, p.Name)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", h, err))
			continue
		}
		p.results = append(p.results, SnapshotResult{Host: h.String(), Output: out})
	}
	if sink, ok := ctx.Value(snapshotSinkKey{}).(*SnapshotSink); ok {
		sink.results = p.results
	}
	return errors.Join(errs...)
}

// Changed reports a saved snapshot as a change to the fleet, and a listing as none.
func (p *EtcdSnapshot) Changed() bool {
	return !p.List && len(p.results) > 0
}

// Results is what each controller answered, in inventory order. Empty until the phase has run.
func (p *EtcdSnapshot) Results() []SnapshotResult {
	return p.results
}
