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
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// readBootID reads the ID the kernel generates once per boot, so a new one proves the host restarted.
	readBootID = "cat /proc/sys/kernel/random/boot_id"
	// rebootAttemptTimeout bounds one try at reaching a host that may be going down under it.
	rebootAttemptTimeout = 30 * time.Second
	// rebootSettleTimeout bounds the wait for the services a host starts at boot.
	rebootSettleTimeout = 5 * time.Minute
)

// PrepareKernelModules enables the list of requested modules on the host, then reboots the box if modules are added
type PrepareKernelModules struct {
	GenericPhase
	// hostChanges carries Changed and HostsChanged. A module file is written only when it is
	// absent, so there is never a prior version to diff against.
	hostChanges
	Enabled bool
	modules []string
}

// Title for the phase
func (p *PrepareKernelModules) Title() string {
	return "Enable the requested kernel modules"
}

// Explanation about the current phase, used for documentation generation
func (p *PrepareKernelModules) Explanation() string {
	return "Turns on the list of requested modules on the host, then reboots the box if modules are added. Hosts are taken one at a time, and each has to come back before the next one goes down"
}

// Prepare the phase
func (p *PrepareKernelModules) Prepare(_ context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	p.modules = p.manager.Distro.Spec.Config.OS.Kernel
	return nil
}

// ShouldRun is true when we need to enable kernel modules
func (p *PrepareKernelModules) ShouldRun() bool {
	return p.Enabled && len(p.modules) > 0
}

// Run the phase
func (p *PrepareKernelModules) Run(ctx context.Context) error {
	return p.batchedParallelWithMessage(
		ctx,
		"enabling kernel modules",
		p.manager.Config.Spec.Hosts,
		1,
		// One step rather than two: a later step still runs on a host an earlier one failed on.
		func(ctx context.Context, h *cluster.Host) error {
			if err := p.enableModules(ctx, h); err != nil {
				return err
			}
			return p.rebootNode(ctx, h)
		},
	)
}

func (p *PrepareKernelModules) enableModules(ctx context.Context, h *cluster.Host) error {
	p.observed(h)
	for _, m := range p.modules {
		load := fmt.Sprintf("/etc/modules-load.d/%s.conf", m)
		if !h.FileExist(load) {
			logger.From(ctx).Info("enabling kernel module", "host", h, "modules", m)
			if err := h.WriteFile(load, m, "0600"); err != nil {
				return fmt.Errorf("enabling kernel module %s: %w", m, err)
			}
			h.Metadata.ModulesAdded = true
			p.changedFile(h, load, reasonMissing, "")
		}
	}
	return nil
}

// rebootNode reboots a host that gained a module and waits for it to finish starting.
func (p *PrepareKernelModules) rebootNode(ctx context.Context, h *cluster.Host) error {
	if !h.Metadata.ModulesAdded {
		return nil
	}

	before, err := h.SudoExecOutput(readBootID)
	if err != nil {
		return fmt.Errorf("reading the boot id: %w", err)
	}
	logger.From(ctx).Info("rebooting to load the kernel modules", "host", h)
	if err := h.Sudo().FS().Reboot(ctx); err != nil {
		return fmt.Errorf("rebooting: %w", err)
	}

	if err := p.manager.RetryTimeout(ctx, func(ctx context.Context) error {
		attempt, cancel := context.WithTimeout(ctx, rebootAttemptTimeout)
		defer cancel()

		h.Disconnect()
		if err := h.Connect(attempt); err != nil {
			return err
		}
		// A host answers for a while after it is told to reboot, so only a new boot id counts.
		after, err := h.Sudo().ExecOutputContext(attempt, readBootID)
		if err != nil {
			return err
		}
		if after == before {
			return errors.New("the host has not gone down yet")
		}
		return nil
	}); err != nil {
		return fmt.Errorf("waiting for the reboot: %w", err)
	}

	// SSH answers before the engine does, and the next controller must not go down until this one
	// has rejoined. The exit code also reports any unrelated failed unit, so it decides nothing.
	settle, cancel := context.WithTimeout(ctx, rebootSettleTimeout)
	defer cancel()
	if err := h.Sudo().ExecContext(settle, "systemctl is-system-running --wait"); err != nil {
		logger.From(ctx).Debug("the host is back with a unit that is not running", "host", h, "error", err)
	}
	logger.From(ctx).Info("back from the reboot", "host", h)
	return nil
}
