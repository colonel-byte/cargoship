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
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// ErrRestoreUnsupported is returned for an engine cargoship cannot restore a snapshot on, which today is k0s.
var ErrRestoreUnsupported = errors.New("cargoship does not support restoring an etcd snapshot for this engine")

// ErrRestoreHost is returned when the host named to restore on is not a controller in the configuration.
var ErrRestoreHost = errors.New("no controller in the configuration has that name")

// ErrRestoreInterrupted wraps a failure after etcd was stopped, when the cluster is down until somebody acts.
var ErrRestoreInterrupted = errors.New("the restore failed with etcd stopped on the controllers, so the cluster is down: see https://colonel-byte.github.io/cargoship/guides/etcd-snapshots.html")

// restoreReadyTimeout is how long the restored controller gets to serve the API again.
const restoreReadyTimeout = 10 * time.Minute

// EtcdRestore phase state. Experimental.
type EtcdRestore struct {
	GenericPhase
	Distro distrocfg.Distro
	// Host names the controller that holds the snapshot, and is the one restored.
	Host string
	// Snapshot is the path of the snapshot file on that controller.
	Snapshot string

	restorer    distrocfg.Restorer
	target      *cluster.Host
	controllers cluster.Hosts
	results     []SnapshotResult
	changed     bool
	// start brings the restored controller back and waits for its API. Replaced in tests.
	start func(context.Context, *cluster.Host) error
}

// Title for the phase
func (p *EtcdRestore) Title() string {
	return "Restoring an etcd snapshot on one controller"
}

// Explanation about the current phase, used for documentation generation
func (p *EtcdRestore) Explanation() string {
	return "Experimental. Stops etcd and the API server on every controller, restores a snapshot on the one that holds it as a one-member cluster, and starts that controller again. Every other controller is left stopped, to be reset and joined again"
}

// Prepare the phase. It checks the snapshot on the controller and stops nothing.
func (p *EtcdRestore) Prepare(ctx context.Context, c *cluster.Cluster, _ *distro.Distro) error {
	restorer, ok := p.Distro.(distrocfg.Restorer)
	if !ok {
		return ErrRestoreUnsupported
	}
	p.restorer = restorer
	if err := distrocfg.ValidateSnapshotPath(p.Snapshot); err != nil {
		return err
	}

	p.controllers = c.Spec.Hosts.Controllers()
	p.target = p.controllers.Find(func(h *cluster.Host) bool {
		return matchesTargetHost(h, []string{p.Host})
	})
	if p.target == nil {
		return fmt.Errorf("%w: %q", ErrRestoreHost, p.Host)
	}
	if p.start == nil {
		p.start = p.startRestored
	}
	return p.restorer.CheckSnapshot(ctx, p.target, p.Snapshot)
}

// Run the phase
func (p *EtcdRestore) Run(ctx context.Context) error {
	l := logger.From(ctx)
	// Every controller, so that none keeps serving the state being replaced. One at a time: a
	// failure then names the first host that would not stop, and the rest are not touched.
	for _, h := range p.controllers {
		l.Info("stopping etcd and the API server", "host", h)
		p.changed = true
		if err := p.restorer.StopDatastore(ctx, h); err != nil {
			return fmt.Errorf("%w: %s: %w", ErrRestoreInterrupted, h, err)
		}
	}

	l.Info("restoring the snapshot", "host", p.target, "snapshot", p.Snapshot)
	out, err := p.restorer.RestoreSnapshot(ctx, p.target, p.Snapshot)
	p.results = append(p.results, SnapshotResult{Host: p.target.String(), Output: out})
	if sink, ok := ctx.Value(snapshotSinkKey{}).(*SnapshotSink); ok {
		sink.results = p.results
	}
	if err != nil {
		return fmt.Errorf("%w: %s: %w", ErrRestoreInterrupted, p.target, err)
	}

	if err := p.start(ctx, p.target); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrRestoreInterrupted, p.target, err)
	}
	return nil
}

// startRestored starts the engine where the restore left it stopped, then waits for the API server.
func (p *EtcdRestore) startRestored(ctx context.Context, h *cluster.Host) error {
	ctx, cancel := context.WithTimeout(ctx, restoreReadyTimeout)
	defer cancel()

	service := p.Distro.GetControllerService()
	if !h.ServiceIsRunning(ctx, service) {
		if err := p.startAndEnableService(ctx, h, service); err != nil {
			return err
		}
	}

	logger.From(ctx).Info("waiting for the API server to be ready", "host", h)
	ready := p.Distro.KubectlCmdf(h, p.Distro.DataDirPath(), "get --raw=/readyz")
	for {
		err := h.Sudo().ExecContext(ctx, ready)
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("the API server was not ready after %s: %w", restoreReadyTimeout, err)
		case <-time.After(5 * time.Second):
		}
	}
}

// Changed reports a fleet that was touched, which is from the first controller stopped.
func (p *EtcdRestore) Changed() bool {
	return p.changed
}

// Results is what the restored controller's engine printed. Empty before Run.
func (p *EtcdRestore) Results() []SnapshotResult {
	return p.results
}

// Restored is the controller the snapshot was restored on.
func (p *EtcdRestore) Restored() *cluster.Host {
	return p.target
}

// Stopped are the controllers left with etcd stopped, which have to be reset and joined again.
func (p *EtcdRestore) Stopped() cluster.Hosts {
	return p.controllers.Filter(func(h *cluster.Host) bool {
		return h != p.target
	})
}
