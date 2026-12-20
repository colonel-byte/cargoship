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
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// RemoveSelinuxPolicy takes the SELinux policy cargoship applied back off the hosts.
type RemoveSelinuxPolicy struct {
	GenericPhase
	// TargetHosts names the hosts being removed, empty for a whole-cluster reset. A reset of a
	// subset is driven through hosts that stay, so the configuration holds every host and the
	// target list is the only thing that says which of them this phase may touch.
	TargetHosts        []string
	selinuxPolicyHosts cluster.Hosts
}

// selinuxTargets are the hosts this phase may touch: the target list when the reset is removing a
// subset of the cluster, every host when it is removing all of it.
//
// It is separate from the capability probes in Prepare because those need a host to ask -- a
// getenforce over the connection -- while the scoping is the half that was wrong and the half
// worth holding in a test.
func (p *RemoveSelinuxPolicy) selinuxTargets() cluster.Hosts {
	return filterTargetHosts(p.manager.Config.Spec.Hosts, p.TargetHosts)
}

// Prepare the phase
func (p *RemoveSelinuxPolicy) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	p.selinuxPolicyHosts = p.selinuxTargets().Filter(func(h *cluster.Host) bool {
		return selinuxPolicyCapable(h) && h.FileExist(SELinuxStateFile)
	})

	logger.From(ctx).Info("number of systems with an selinux policy to remove", "hosts", len(p.selinuxPolicyHosts))

	return nil
}

// Title for the phase
func (p *RemoveSelinuxPolicy) Title() string {
	return "Remove the SELinux policy cargoship applied"
}

// Explanation about the current phase, used for documentation generation
func (p *RemoveSelinuxPolicy) Explanation() string {
	return "Removes the policy modules and file contexts recorded in " + SELinuxStateFile + " and returns the booleans to the values the host held before cargoship changed them"
}

// Run the phase
func (p *RemoveSelinuxPolicy) Run(ctx context.Context) error {
	return p.parallelDoWithMessage(
		ctx,
		"removing selinux policy",
		p.selinuxPolicyHosts,
		p.removeHost,
	)
}

// ShouldRun is true when a host carries a policy cargoship recorded
func (p *RemoveSelinuxPolicy) ShouldRun() bool {
	return len(p.selinuxPolicyHosts) > 0
}

// removeHost unwinds one host in the reverse of the order the policy went on: contexts, then
// booleans, then the modules the contexts may have referred to.
//
// Every step warns and carries on rather than returning. A reset has to be re-runnable, and the
// state it is undoing can legitimately be half gone - a module removed by hand, a context already
// deleted - so a failure to remove something that is not there must not strand the host with the
// state file still claiming it is.
func (p *RemoveSelinuxPolicy) removeHost(ctx context.Context, h *cluster.Host) error {
	state, err := readSELinuxState(h)
	if err != nil {
		logger.From(ctx).Warn("could not read the selinux state file, leaving the policy in place", "host", h, "file", SELinuxStateFile, "error", err)
		return nil
	}

	// Forced: the mapping is gone, and without -F restorecon leaves a customizable type in place.
	p.removeSELinuxFileContexts(ctx, h, state.FileContexts, "-R -F")
	p.restoreSELinuxBooleans(ctx, h, state.Booleans)
	p.removeSELinuxModules(ctx, h, state.Modules)

	if err := p.Wet(func() error {
		return h.DeleteFile(SELinuxStateFile)
	}); err != nil {
		logger.From(ctx).Warn("could not delete the selinux state file", "host", h, "file", SELinuxStateFile, "error", err)
	}

	return nil
}

// removeSELinuxFileContexts deletes each recorded mapping and relabels what it covered with the relabel flags.
func (p *GenericPhase) removeSELinuxFileContexts(ctx context.Context, h *cluster.Host, contexts []selinuxStateFileContext, relabel string) {
	for _, fc := range contexts {
		del := selinuxFcontextCommand("-d", distro.SELinuxFileContext{
			Path:     fc.Path,
			Type:     fc.Type,
			FileType: fc.FileType,
		})
		logger.From(ctx).Info("removing selinux file context", "host", h, "path", fc.Path)
		if err := p.Wet(func() error {
			return h.SudoExec(del)
		}); err != nil {
			logger.From(ctx).Warn("could not remove selinux file context", "host", h, "path", fc.Path, "error", err)
			continue
		}

		if err := p.relabelSELinux(ctx, h, relabel, fc.Path); err != nil {
			logger.From(ctx).Warn("could not relabel after removing selinux file context", "host", h, "path", fc.Path, "error", err)
		}
	}
}

// restoreSELinuxBooleans puts each recorded boolean back to the value the host held beforehand.
func (p *GenericPhase) restoreSELinuxBooleans(ctx context.Context, h *cluster.Host, booleans map[string]bool) {
	if len(booleans) == 0 {
		return
	}

	names := slices.Sorted(maps.Keys(booleans))
	set := "setsebool -P " + strings.Join(selinuxBooleanArgs(booleans, names), " ")
	logger.From(ctx).Info("restoring selinux booleans", "host", h, "booleans", names)
	if err := p.Wet(func() error {
		return h.SudoExec(set)
	}); err != nil {
		logger.From(ctx).Warn("could not restore selinux booleans", "host", h, "booleans", names, "error", err)
	}
}

// removeSELinuxModules uninstalls each recorded module and deletes the module file cargoship wrote.
func (p *GenericPhase) removeSELinuxModules(ctx context.Context, h *cluster.Host, modules []selinuxStateModule) {
	for _, m := range modules {
		remove := fmt.Sprintf("%s -X %d -r %s", SEModule, m.Priority, shellQuote(m.Name))
		logger.From(ctx).Info("removing selinux module", "host", h, "module", m.Name, "priority", m.Priority)
		if err := p.Wet(func() error {
			return h.SudoExec(remove)
		}); err != nil {
			logger.From(ctx).Warn("could not remove selinux module", "host", h, "module", m.Name, "error", err)
		}

		path := selinuxModulePath(m.Name)
		if m.File != "" {
			// Base, so a tampered record cannot name a file outside the policy directory.
			path = filepath.Join(SELinuxPolicyDir, filepath.Base(m.File))
		}
		if !h.FileExist(path) {
			continue
		}
		if err := p.Wet(func() error {
			return h.DeleteFile(path)
		}); err != nil {
			logger.From(ctx).Warn("could not delete selinux module source", "host", h, "file", path, "error", err)
		}
	}
}

// readSELinuxState reads the record cargoship left on h.
func readSELinuxState(h *cluster.Host) (selinuxState, error) {
	var state selinuxState

	raw, err := h.ReadFile(SELinuxStateFile)
	if err != nil {
		return state, fmt.Errorf("failed to read %s: %w", SELinuxStateFile, err)
	}
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return state, fmt.Errorf("failed to decode %s: %w", SELinuxStateFile, err)
	}

	return state, nil
}
