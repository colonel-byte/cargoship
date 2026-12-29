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

const (
	// readBootID reads the ID the kernel generates once per boot, so a new one proves the host restarted.
	readBootID = "cat /proc/sys/kernel/random/boot_id"
	// rebootPending marks a host that still owes the reboot its new modules need. A boot empties /run.
	rebootPending = "/run/cargoship-reboot-pending"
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
	// Distro is what a node already in a cluster is drained through before its reboot. Nil reboots
	// without draining, which is what prepare does.
	Distro  distrocfg.Distro
	modules []string
	hosts   cluster.Hosts
}

// Title for the phase
func (p *PrepareKernelModules) Title() string {
	return "Enable the requested kernel modules"
}

// Explanation about the current phase, used for documentation generation
func (p *PrepareKernelModules) Explanation() string {
	return "Turns on the list of requested modules on the host, then reboots the box if modules are added. Hosts are taken one at a time, and each has to come back before the next one goes down. An apply drains a host that is already in the cluster first, and reboots no controller while another one is down, unless that one needs the reboot too. A host whose reboot failed is rebooted by the next run"
}

// Prepare the phase
func (p *PrepareKernelModules) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	p.modules = p.manager.Distro.Spec.Config.OS.Kernel
	if !p.Enabled || len(p.modules) == 0 {
		return nil
	}
	p.hosts = p.manager.Config.Spec.Hosts.Filter(func(h *cluster.Host) bool {
		return len(p.missingModules(h)) > 0 || h.FileExist(rebootPending)
	})
	logger.From(ctx).Debug("number of hosts to reboot for a kernel module", "hosts", len(p.hosts))
	if p.manager.DryRun {
		for _, h := range p.hosts {
			logger.From(ctx).Info("would reboot to load kernel modules", "host", h,
				"missing", p.missingModules(h), "drained", p.Distro != nil && engineInstalled(h, p.Distro))
		}
	}
	return nil
}

// ShouldRun is true when a host is missing a module or still has to reboot for one
func (p *PrepareKernelModules) ShouldRun() bool {
	return len(p.hosts) > 0
}

// Run the phase
func (p *PrepareKernelModules) Run(ctx context.Context) error {
	for _, h := range p.manager.Config.Spec.Hosts {
		p.observed(h)
	}
	if err := p.startStoppedControllers(ctx); err != nil {
		return err
	}
	leader, nodes, err := p.clusterNodes(ctx)
	if err != nil {
		return err
	}
	if leader != nil && len(p.hosts.Controllers()) > 0 {
		if err := p.checkOtherControllers(ctx, leader, p.Distro, p.hosts); err != nil {
			return err
		}
	}
	return p.batchedParallelWithMessage(
		ctx,
		"enabling kernel modules",
		p.hosts,
		1,
		func(ctx context.Context, h *cluster.Host) error {
			// Checked again, since a file check that fails looks the same as a file that is missing.
			if len(p.missingModules(h)) == 0 && !h.FileExist(rebootPending) {
				logger.From(ctx).Info("the kernel modules are already enabled, not rebooting", "host", h)
				return nil
			}
			node, ok := nodes[h.String()]
			if !ok {
				return p.enableAndReboot(ctx, h)
			}
			logger.From(ctx).Info("draining node to load the kernel modules", "node", h)
			if err := p.drainClusterNode(ctx, leader, p.Distro, node); err != nil {
				return err
			}
			if err := p.enableAndReboot(ctx, h); err != nil {
				return fmt.Errorf("node %s is still cordoned: %w", node, err)
			}
			if err := p.waitNodeReady(ctx, leader, p.Distro, node); err != nil {
				return fmt.Errorf("node %s is still cordoned: %w", node, err)
			}
			return uncordonClusterNode(ctx, leader, p.Distro, node)
		},
	)
}

// startStoppedControllers starts the engine an interrupted run left stopped, so that the check on the
// other controllers does not refuse a cluster StartStoppedEngines would have repaired later on.
func (p *PrepareKernelModules) startStoppedControllers(ctx context.Context) error {
	if p.Distro == nil {
		return nil
	}
	start := &StartStoppedEngines{
		GenericPhase: p.GenericPhase,
		Distro:       p.Distro,
		hosts:        stoppedEngines(ctx, p.manager.Config.Spec.Hosts.Controllers(), p.Distro),
	}
	return start.Run(ctx)
}

// clusterNodes returns a running controller and the node name of every host already in its cluster.
// Both are empty before an install, when there is nothing to drain.
func (p *PrepareKernelModules) clusterNodes(ctx context.Context) (*cluster.Host, map[string]string, error) {
	if p.Distro == nil {
		return nil, nil, nil
	}
	leader := p.manager.Config.Spec.Hosts.Controllers().Find(func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, p.Distro.GetControllerService())
	})
	if leader == nil {
		return nil, nil, nil
	}
	var nodes map[string]string
	// Retried, because a control plane started moments ago may not answer yet.
	err := p.manager.RetryTimeout(ctx, func(ctx context.Context) error {
		if nodes = resolveNodeNames(ctx, leader, p.Distro, p.manager.Config.Spec.Hosts); nodes == nil {
			return errors.New("the cluster did not list its nodes")
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("%s runs a cluster whose nodes could not be listed, so no host can be drained before its reboot: %w", leader, err)
	}
	return leader, nodes, nil
}

func moduleFile(module string) string {
	return fmt.Sprintf("/etc/modules-load.d/%s.conf", module)
}

func (p *PrepareKernelModules) missingModules(h *cluster.Host) []string {
	var missing []string
	for _, m := range p.modules {
		if !h.FileExist(moduleFile(m)) {
			missing = append(missing, m)
		}
	}
	return missing
}

func (p *PrepareKernelModules) enableAndReboot(ctx context.Context, h *cluster.Host) error {
	if err := p.enableModules(ctx, h); err != nil {
		return err
	}
	return p.rebootNode(ctx, h)
}

func (p *PrepareKernelModules) enableModules(ctx context.Context, h *cluster.Host) error {
	// Before the module files, which are what a later run would otherwise take for done.
	if err := h.WriteFile(rebootPending, "cargoship enabled a kernel module\n", "0600"); err != nil {
		return fmt.Errorf("marking the host for a reboot: %w", err)
	}
	for _, m := range p.missingModules(h) {
		logger.From(ctx).Info("enabling kernel module", "host", h, "modules", m)
		if err := h.WriteFile(moduleFile(m), m, "0600"); err != nil {
			return fmt.Errorf("enabling kernel module %s: %w", m, err)
		}
		h.Metadata.ModulesAdded = true
		p.changedFile(h, moduleFile(m), reasonMissing, "")
	}
	return nil
}

// rebootNode reboots a host and waits for it to finish starting.
func (p *PrepareKernelModules) rebootNode(ctx context.Context, h *cluster.Host) error {
	before, err := h.SudoExecOutput(readBootID)
	if err != nil {
		return fmt.Errorf("reading the boot id: %w", err)
	}
	logger.From(ctx).Info("rebooting to load the kernel modules", "host", h)
	// A host going down can drop SSH before it answers, so an error here is not proof: the boot ID is.
	rebootErr := h.Sudo().FS().Reboot(ctx)
	if rebootErr != nil {
		logger.From(ctx).Warn("the reboot command failed, checking whether the host went down", "host", h, "error", rebootErr)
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
		return fmt.Errorf("waiting for the reboot: %w", errors.Join(err, rebootErr))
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
