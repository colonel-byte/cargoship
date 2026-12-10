// Copyright 2023 k0sctl authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from k0sctl:
// https://github.com/k0sproject/k0sctl
//
// Modifications Copyright 2026 colonel-byte.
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
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/pkg/retry"
	configurer "github.com/colonel-byte/cargoship/types/os"
	rig "github.com/k0sproject/rig/v2"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// sysctlConfPath is where the distro's sysctl settings are rendered on each host. The zz prefix
// sorts after every numbered file in the sysctl.d directories, including 99-sysctl.conf -- the
// symlink to /etc/sysctl.conf on Enterprise Linux, where hardening profiles put forwarding = 0
// -- so it is the last file systemd-sysctl reads at boot and its values win.
//
// shortcut: procps `sysctl --system` reads /etc/sysctl.conf itself after every sysctl.d file,
// so a tool that runs it still ends on that file's values; no file name beats that. Upgrade
// to checking the host for conflicting keys if that shows up.
const sysctlConfPath = "/etc/sysctl.d/zz-cargoship.conf"

// legacySysctlConfPath is where the file lived before it was renamed to sort last. It is removed
// so that a setting dropped from the package does not live on in it.
const legacySysctlConfPath = "/etc/sysctl.d/99-cargoship.conf"

// PrepareHosts installs required packages and so on on the hosts.
type PrepareHosts struct {
	GenericPhase
	hostChanges
	d *distro.Distro
}

// Title for the phase
func (p *PrepareHosts) Title() string {
	return "Prepare hosts"
}

// Explanation about the current phase, used for documentation generation
func (p *PrepareHosts) Explanation() string {
	return "Updates the remote nodes; environment variables and sysctl"
}

// Prepare the phase
func (p *PrepareHosts) Prepare(_ context.Context, _ *cluster.Cluster, d *distro.Distro) error {
	p.d = d
	return nil
}

// Run the phase
func (p *PrepareHosts) Run(ctx context.Context) error {
	return p.parallelDo(ctx, p.manager.Config.Spec.Hosts, p.prepareHost)
}

type prepare interface {
	Prepare(configurer.Host) error
}

func (p *PrepareHosts) prepareHost(ctx context.Context, h *cluster.Host) error {
	if c, ok := h.Configurer.(prepare); ok {
		if err := c.Prepare(h); err != nil {
			return err
		}
	}

	if len(h.Environment) > 0 {
		logger.From(ctx).Info("updating environment", "host", h)
		if err := p.updateEnvironment(ctx, h, h.Environment); err != nil {
			return fmt.Errorf("failed to updated environment: %w", err)
		}
	}

	if len(p.d.Spec.Config.OS.Environment) > 0 {
		logger.From(ctx).Info("updating environment from the distro package", "host", h)
		if err := p.updateEnvironment(ctx, h, p.d.Spec.Config.OS.Environment); err != nil {
			return fmt.Errorf("failed to updated environment: %w", err)
		}
	}

	if len(p.manager.Distro.Spec.Config.OS.Sysctl) > 0 {
		changed, err := p.updateSysctlConfig(ctx, h)
		if err != nil {
			return fmt.Errorf("failed to create sysctls config: %w", err)
		}
		if changed {
			logger.From(ctx).Info("updating sysctls", "host", h)
			if err := h.Configurer.ApplySysctl(h, sysctlConfPath); err != nil {
				// An unchanged file skips the apply, so one left behind here would turn the
				// next run into a success with nothing loaded. Remove it so that run retries.
				return fmt.Errorf("failed apply the new sysctls: %w", errors.Join(err, h.DeleteFile(sysctlConfPath)))
			}
		}
	}

	return nil
}

func (p *PrepareHosts) updateEnvironment(ctx context.Context, h *cluster.Host, env map[string]string) error {
	if err := h.Configurer.UpdateEnvironment(h, env); err != nil {
		return err
	}
	if h.ProtocolName() != "SSH" {
		return nil
	}

	// XXX: this is a workaround. UpdateEnvironment on rig's os/linux.go writes
	// the environment to /etc/environment and then exports the same variables
	// using 'export' command. This is not enough for the environment to be
	// preserved across multiple ssh sessions. We need to write the environment
	// and then reopen the ssh session. Go's ssh client.Setenv() depends on ssh
	// server configuration (sshd only accepts LC_* variables by default).
	logger.From(ctx).Info("reconnecting to apply new environment", "host", h)
	h.Disconnect()
	return retry.Timeout(ctx, 10*time.Minute, func(ctx context.Context) error {
		if err := h.Connect(ctx); err != nil {
			if errors.Is(err, rig.ErrNonRetryable) || strings.Contains(err.Error(), "host key mismatch") {
				return errors.Join(retry.ErrAbort, err)
			}
			return fmt.Errorf("failed to reconnect to %s: %w", h, err)
		}
		return nil
	})
}

func (p *PrepareHosts) updateSysctlConfig(ctx context.Context, h *cluster.Host) (bool, error) {
	var sb strings.Builder

	keys := make([]string, 0, len(p.GetDistro().Spec.Config.OS.Sysctl))
	for k := range p.GetDistro().Spec.Config.OS.Sysctl {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	w := tabwriter.NewWriter(&sb, 1, 1, 1, ' ', 0)
	fmt.Fprintln(w, "# sysctl generated from cargoship")

	for _, key := range keys {
		fmt.Fprintf(w, "%s\t=\t%s\n", key, p.GetDistro().Spec.Config.OS.Sysctl[key])
	}
	if err := w.Flush(); err != nil {
		logger.From(ctx).Warn("failed to render sysctl tables")
	}

	if h.FileExist(legacySysctlConfPath) {
		if err := h.DeleteFile(legacySysctlConfPath); err != nil {
			return false, err
		}
	}

	desired := sb.String()
	current := ""
	reason := reasonMissing
	if h.FileExist(sysctlConfPath) {
		var err error
		current, err = h.ReadFile(sysctlConfPath)
		if err != nil {
			return false, err
		}
		if current == desired {
			p.observed(h)
			return false, nil
		}
		reason = reasonOutOfSync
	}

	if err := h.WriteFile(sysctlConfPath, desired, "0644"); err != nil {
		return false, err
	}
	p.changedFile(h, sysctlConfPath, reason, unifiedDiff(sysctlConfPath, current, desired))
	return true, nil
}
