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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	"github.com/colonel-byte/cargoship/pkg/throttle"
	"github.com/k0sproject/rig/v2/remotefs"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// SELinuxPolicyDir is the directory on the host holding cargoship's policy modules
	SELinuxPolicyDir = "/var/lib/cargoship/selinux"
	// SELinuxStateFile records the settings cargoship changed, so a reset can restore them
	SELinuxStateFile = SELinuxPolicyDir + "/cargoship-state.json"
	// SEModule name of the binary that installs a policy module
	SEModule = "semodule"
	// DefaultSELinuxModulePriority is the semodule priority a module installs at when it sets
	// none. It sits above the distribution policy's 100 so a package module overrides rather
	// than conflicts with the shipped policy.
	DefaultSELinuxModulePriority = 400
	// DefaultSELinuxFileType is the semanage fcontext file type used when a mapping sets none
	DefaultSELinuxFileType = "all"
)

// selinuxState is the on-host record of what cargoship applied, and the only input the removal
// phase has: a reset loads no distro package, so it cannot read spec.config.os.selinux and has to
// learn what to unwind from the host itself. Booleans are recorded with the value they held
// beforehand, since a boolean that has been set has no discoverable default to return to.
type selinuxState struct {
	// Booleans maps a boolean name to the value it held before cargoship first changed it.
	Booleans map[string]bool `json:"booleans,omitempty"`
	// Modules lists the policy modules cargoship installed.
	Modules []selinuxStateModule `json:"modules,omitempty"`
	// FileContexts lists the file context mappings cargoship added.
	FileContexts []selinuxStateFileContext `json:"fileContexts,omitempty"`
}

// selinuxStateModule is one installed module, carrying the priority needed to remove it again.
type selinuxStateModule struct {
	Name     string `json:"name"`
	Priority int    `json:"priority"`
	// File is the module's file name under SELinuxPolicyDir, empty in a record written before a module could be a .pp.
	File string `json:"file,omitempty"`
	// Digest is the sha256 of the module cargoship installed.
	Digest string `json:"digest,omitempty"`
}

// selinuxStateFileContext is one added mapping, carrying what semanage fcontext -d needs.
type selinuxStateFileContext struct {
	Path     string `json:"path"`
	Type     string `json:"type"`
	FileType string `json:"fileType"`
}

// PrepareSelinuxPolicy installs the distro-supplied SELinux policy on the hosts.
type PrepareSelinuxPolicy struct {
	GenericPhase
	// hostChanges carries Changed and HostsChanged. This phase reads each module file before
	// writing it, so it can report a real diff rather than only that something moved.
	hostChanges
	selinuxPolicyHosts cluster.Hosts

	// skipped records the modules no entry matched on a host. Written from the parallel apply.
	skippedMu sync.Mutex
	skipped   []Warning
}

// Warnings reports the modules a host was skipped for. See warningReporter in 05_manager.go.
func (p *PrepareSelinuxPolicy) Warnings() []Warning {
	p.skippedMu.Lock()
	defer p.skippedMu.Unlock()
	return slices.Clone(p.skipped)
}

// selinuxHostOS is what h's os-release reported, with the ID DetectOS may have replaced restored.
func selinuxHostOS(h *cluster.Host) (id string, idLike []string, version string) {
	if h.OSRelease == nil {
		return "", nil, ""
	}
	id = h.Metadata.OSID
	if id == "" {
		id = h.OSRelease.ID
	}
	return id, h.OSRelease.IDLike, h.OSRelease.Version
}

// modulesFor is the modules h takes, and the names of those no entry matched its OS.
func (p *PrepareSelinuxPolicy) modulesFor(h *cluster.Host) ([]distro.SELinuxModule, []string) {
	return p.manager.Distro.Spec.Config.OS.SELinux.ModulesFor(selinuxHostOS(h))
}

// Prepare the phase
func (p *PrepareSelinuxPolicy) Prepare(ctx context.Context, _ *cluster.Cluster, _ *distro.Distro) error {
	p.selinuxPolicyHosts = p.manager.Config.Spec.Hosts.Filter(selinuxPolicyCapable)

	logger.From(ctx).Info("number of systems that can take an selinux policy", "hosts", len(p.selinuxPolicyHosts))

	return nil
}

// Title for the phase
func (p *PrepareSelinuxPolicy) Title() string {
	return "Prepare hosts - Enterprise Linux support - SELinux policy"
}

// Explanation about the current phase, used for documentation generation
func (p *PrepareSelinuxPolicy) Explanation() string {
	return "Installs the policy modules the host's operating system selects, and the booleans and file contexts, from spec.config.os.selinux, creating the directories a file context lists, on hosts running SELinux in enforcing mode, using semodule, setsebool and semanage fcontext"
}

// Run the phase
func (p *PrepareSelinuxPolicy) Run(ctx context.Context) error {
	// Checked again here because a package can be built by something other than cargoship.
	if err := p.manager.Distro.Spec.Config.OS.SELinux.Validate(); err != nil {
		return err
	}
	// A sourced module is staged under its index in the list, which the per-host selection does not keep.
	modules := p.manager.Distro.Spec.Config.OS.SELinux.Modules
	for i := range modules {
		if name, err := modules[i].FileName(); err == nil && modules[i].Source != "" {
			modules[i].LocalPath = filepath.Join(p.manager.TempDirectory, config.SELinuxDir, strconv.Itoa(i), name)
		}
	}
	for _, fc := range p.manager.Distro.Spec.Config.OS.SELinux.FileContexts {
		if err := fc.Validate(); err != nil {
			return err
		}
	}

	return p.parallelDoWithMessage(
		ctx,
		"applying selinux policy",
		p.selinuxPolicyHosts,
		p.recordState,
		p.applyModules,
		p.applyBooleans,
		p.applyFileContexts,
	)
}

// ShouldRun is true when a host can take a policy and the distro package supplies one
func (p *PrepareSelinuxPolicy) ShouldRun() bool {
	return len(p.selinuxPolicyHosts) > 0 && !p.manager.Distro.Spec.Config.OS.SELinux.IsZero()
}

// applyModules writes every module the host's OS selects to the host and installs it. The modules run ahead of the
// booleans and file contexts because a module can define the type a context refers to.
func (p *PrepareSelinuxPolicy) applyModules(ctx context.Context, h *cluster.Host) error {
	modules, unmatched := p.modulesFor(h)
	// A warning, not an error: a selector miss means the module was not built for this host.
	for _, name := range unmatched {
		id, _, version := selinuxHostOS(h)
		logger.From(ctx).Warn("no selinux module entry matches the host operating system, skipping it", "host", h, "module", name, "os", id, "version", version)
		p.skippedMu.Lock()
		p.skipped = append(p.skipped, Warning{
			Host:   h.ConfiguredAddress(),
			Reason: fmt.Sprintf("selinux module %s skipped, no entry matches %s %s", name, id, version),
		})
		p.skippedMu.Unlock()
	}
	if len(modules) == 0 {
		return nil
	}

	installed, err := installedSELinuxModules(h)
	if err != nil {
		return err
	}

	for _, m := range modules {
		name, err := m.FileName()
		if err != nil {
			return err
		}
		path := filepath.Join(SELinuxPolicyDir, name)

		// A module that moved between inline CIL and a .pp source leaves its other file behind.
		for _, ext := range []string{".cil", ".pp"} {
			other := filepath.Join(SELinuxPolicyDir, m.Name+ext)
			if other == path || !h.FileExist(other) {
				continue
			}
			if err := p.Wet(func() error {
				return h.DeleteFile(other)
			}); err != nil {
				logger.From(ctx).Warn("could not delete the module's previous file", "host", h, "file", other, "error", err)
			}
		}

		exists := h.FileExist(path)
		same, diff := false, ""
		write := func() error {
			return h.WriteFile(path, m.CIL, "0600")
		}
		if m.Source != "" {
			// Compared by digest and uploaded as bytes: a .pp is binary, so there is no text to read back or diff.
			same = exists && !h.FileChanged(m.LocalPath, path)
			write = func() error {
				fsys, err := throttle.FS(h.Sudo().FS())
				if err != nil {
					return err
				}
				return remotefs.Upload(fsys, m.LocalPath, path, remotefs.WithPermissions(0o600))
			}
		} else {
			current := ""
			if exists {
				current, err = h.ReadFile(path)
				if err != nil {
					return fmt.Errorf("failed to read %s: %w", path, err)
				}
			}
			same = exists && current == m.CIL
			diff = unifiedDiff(path, current, m.CIL)
		}

		// Both halves matter. Matching content with the module absent means an earlier run wrote
		// the file and then failed to install it, and skipping would leave the policy inactive.
		if same && installed[m.Name] {
			logger.From(ctx).Debug("selinux module already installed", "host", h, "module", m.Name)
			p.observed(h)
			continue
		}

		if !same {
			if err := p.Wet(write); err != nil {
				return fmt.Errorf("failed to write %s: %w", path, err)
			}
			reason := reasonOutOfSync
			if !exists {
				reason = reasonMissing
			}
			p.changedFile(h, path, reason, diff)
		} else {
			// The file is right and the module is not installed, which is the half-finished
			// state the check above is about. Installing it changes the host even though
			// nothing was written.
			p.changedHost(h)
		}

		install := fmt.Sprintf("%s -X %d -i %s", SEModule, selinuxModulePriority(m), shellQuote(path))
		logger.From(ctx).Info("installing selinux module", "host", h, "module", m.Name, "priority", selinuxModulePriority(m))
		if err := p.Wet(func() error {
			compiled := filepath.Ext(name) == ".pp"
			if err := h.SudoExecContext(ctx, install); err != nil {
				if compiled {
					// semodule's own message is a linker error that names neither cause.
					return fmt.Errorf("%w; a compiled module needs the policy it was built against on the host, such as container-selinux, and a module format the host's semodule reads", err)
				}
				return err
			}
			// semodule names a .pp from inside the file, so a mismatch installs under a name reset never removes.
			if !compiled {
				return nil
			}
			now, err := installedSELinuxModules(h)
			if err != nil {
				return err
			}
			if now[m.Name] {
				return nil
			}
			// Taken back off rather than left: nothing records it, so nothing would ever remove it.
			strays := straySELinuxModules(installed, now, modules)
			for _, stray := range strays {
				remove := fmt.Sprintf("%s -X %d -r %s", SEModule, selinuxModulePriority(m), shellQuote(stray))
				if err := h.SudoExec(remove); err != nil {
					logger.From(ctx).Warn("could not remove the module installed under another name", "host", h, "module", stray, "error", err)
				}
			}
			if len(strays) == 0 {
				// Already there before this run, so which module it is cannot be told from the list.
				return fmt.Errorf("%s installed under another name; set the entry's name to the module's own", m.Source)
			}
			return fmt.Errorf("%s installed under another name (%s) and was removed; set the entry's name to the module's own", m.Source, strings.Join(strays, ", "))
		}); err != nil {
			return fmt.Errorf("failed to install selinux module %q: %w", m.Name, err)
		}
	}

	return nil
}

// applyBooleans sets every configured boolean persistently, recording the values the host held
// beforehand so RemoveSelinuxPolicy can put them back.
func (p *PrepareSelinuxPolicy) applyBooleans(ctx context.Context, h *cluster.Host) error {
	booleans := p.manager.Distro.Spec.Config.OS.SELinux.Booleans
	if len(booleans) == 0 {
		return nil
	}

	names := slices.Sorted(maps.Keys(booleans))

	set := "setsebool -P " + strings.Join(selinuxBooleanArgs(booleans, names), " ")
	logger.From(ctx).Info("setting selinux booleans", "host", h, "booleans", names)
	if err := p.Wet(func() error {
		return h.SudoExecContext(ctx, set)
	}); err != nil {
		return fmt.Errorf("failed to set selinux booleans: %w", err)
	}

	return nil
}

// applyFileContexts adds every configured file context mapping and relabels the paths it covers.
func (p *PrepareSelinuxPolicy) applyFileContexts(ctx context.Context, h *cluster.Host) error {
	contexts := p.manager.Distro.Spec.Config.OS.SELinux.FileContexts
	if len(contexts) == 0 {
		return nil
	}

	for _, fc := range contexts {
		add := selinuxFcontextCommand("-a", fc)
		logger.From(ctx).Info("adding selinux file context", "host", h, "path", fc.Path, "type", fc.Type)
		if err := p.Wet(func() error {
			if err := h.SudoExecContext(ctx, add); err == nil {
				return nil
			}
			// semanage rejects a mapping it already holds, so -a is not re-runnable. Modifying
			// the existing mapping is what makes a second apply land on the configured type.
			modify := selinuxFcontextCommand("-m", fc)
			logger.From(ctx).Debug("file context exists, modifying it instead", "host", h, "path", fc.Path)
			return h.SudoExecContext(ctx, modify)
		}); err != nil {
			return fmt.Errorf("failed to add selinux file context for %q: %w", fc.Path, err)
		}

		// No perm, so an existing directory keeps its mode.
		for _, dir := range fc.Create {
			existed := pathExists(h, dir)
			if err := p.ensureDir(ctx, h, dir, "", ""); err != nil {
				return err
			}
			// Forced only where cargoship made the directory: -F on live data strips its MCS categories.
			if !existed {
				if err := p.restorecon(ctx, h, "-R -F", dir); err != nil {
					return err
				}
			}
		}

		if err := p.relabelSELinux(ctx, h, "-R", fc.Path); err != nil {
			return err
		}
	}

	return nil
}

// relabel runs restorecon over the paths a mapping covers. restorecon takes a real path and the
// mapping holds a regular expression, so the literal prefix is resolved against the host rather
// than guessed: the prefix itself when it exists, otherwise its parent directory.
func (p *GenericPhase) relabelSELinux(ctx context.Context, h *cluster.Host, flags, path string) error {
	target := selinuxRelabelTarget(h, path)
	if target == "" {
		logger.From(ctx).Warn("no existing path to relabel for selinux file context", "host", h, "path", path)
		return nil
	}

	return p.restorecon(ctx, h, flags, target)
}

// restorecon relabels target to what the loaded policy says.
func (p *GenericPhase) restorecon(ctx context.Context, h *cluster.Host, flags, target string) error {
	restore := "restorecon " + flags + " " + shellQuote(target)
	if err := p.Wet(func() error {
		return h.SudoExecContext(ctx, restore)
	}); err != nil {
		return fmt.Errorf("failed to relabel %q: %w", target, err)
	}

	return nil
}

// recordState writes what this apply is about to do to the host's state file, before anything is
// changed. Booleans already recorded keep the value written the first time, which is the one the
// host had before cargoship touched it; the module and file context lists are replaced, so they
// describe what is actually installed now.
func (p *PrepareSelinuxPolicy) recordState(ctx context.Context, h *cluster.Host) error {
	cfg := p.manager.Distro.Spec.Config.OS.SELinux

	state := selinuxState{Booleans: map[string]bool{}}
	if h.FileExist(SELinuxStateFile) {
		raw, err := h.ReadFile(SELinuxStateFile)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", SELinuxStateFile, err)
		}
		if err := json.Unmarshal([]byte(raw), &state); err != nil {
			logger.From(ctx).Warn("selinux state file is unreadable, rewriting it", "host", h, "file", SELinuxStateFile, "error", err)
			state = selinuxState{}
		}
		if state.Booleans == nil {
			state.Booleans = map[string]bool{}
		}
	}

	// What an earlier apply put on the host and this package no longer asks for comes off before the record forgets it.
	dropped := maps.Clone(state.Booleans)
	maps.DeleteFunc(dropped, func(name string, _ bool) bool {
		_, wanted := cfg.Booleans[name]
		return wanted
	})
	p.restoreSELinuxBooleans(ctx, h, dropped)
	maps.DeleteFunc(state.Booleans, func(name string, _ bool) bool {
		_, gone := dropped[name]
		return gone
	})

	if len(cfg.Booleans) > 0 {
		names := slices.Sorted(maps.Keys(cfg.Booleans))
		prior, err := currentSELinuxBooleans(h, names)
		if err != nil {
			return err
		}
		for _, name := range names {
			if _, ok := state.Booleans[name]; ok {
				continue
			}
			state.Booleans[name] = prior[name]
		}
	}

	// Only what this host's OS selects, so a reset removes what was installed here.
	modules, _ := p.modulesFor(h)
	// A module the package dropped, one this host no longer selects, or one whose priority moved.
	p.removeSELinuxModules(ctx, h, staleSELinuxModules(state.Modules, modules))
	state.Modules = make([]selinuxStateModule, 0, len(modules))
	for _, m := range modules {
		name, err := m.FileName()
		if err != nil {
			return err
		}
		digest, err := selinuxModuleDigest(m)
		if err != nil {
			return err
		}
		state.Modules = append(state.Modules, selinuxStateModule{
			Name:     m.Name,
			Priority: selinuxModulePriority(m),
			File:     name,
			Digest:   digest,
		})
	}

	// Not forced: -F would strip the MCS categories of live data, so a customizable type stays on existing files.
	p.removeSELinuxFileContexts(ctx, h, staleSELinuxFileContexts(state.FileContexts, cfg.FileContexts), "-R")
	state.FileContexts = make([]selinuxStateFileContext, 0, len(cfg.FileContexts))
	for _, fc := range cfg.FileContexts {
		state.FileContexts = append(state.FileContexts, selinuxStateFileContext{
			Path:     fc.Path,
			Type:     fc.Type,
			FileType: selinuxFileType(fc),
		})
	}

	b, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode selinux state: %w", err)
	}

	if err := p.Wet(func() error {
		return h.Sudo().FS().MkdirAll(SELinuxPolicyDir, 0o700)
	}); err != nil {
		return fmt.Errorf("failed to create %s: %w", SELinuxPolicyDir, err)
	}

	if err := p.Wet(func() error {
		return h.WriteFile(SELinuxStateFile, string(b)+"\n", "0600")
	}); err != nil {
		return fmt.Errorf("failed to write %s: %w", SELinuxStateFile, err)
	}

	return nil
}

// selinuxPolicyCapable reports whether h can take a policy module at all: SELinux has to be
// enforcing, and the tooling that installs a module has to be present.
func selinuxPolicyCapable(h *cluster.Host) bool {
	return selinuxEnabled(h) && h.FS().CommandExist(SEModule)
}

// installedSELinuxModules reads the module names semodule already knows about. Its output lists
// one module per line as "<priority> <name> <language>".
func installedSELinuxModules(h *cluster.Host) (map[string]bool, error) {
	out, err := h.SudoExecOutput(SEModule + " -lfull")
	if err != nil {
		return nil, fmt.Errorf("failed to list selinux modules: %w", err)
	}

	installed := map[string]bool{}
	for line := range strings.SplitSeq(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		installed[fields[1]] = true
	}

	return installed, nil
}

// currentSELinuxBooleans reads the present value of every named boolean. getsebool writes one
// line per boolean as "<name> --> on".
func currentSELinuxBooleans(h *cluster.Host, names []string) (map[string]bool, error) {
	out, err := h.SudoExecOutput("getsebool " + strings.Join(names, " "))
	if err != nil {
		return nil, fmt.Errorf("failed to read selinux booleans: %w", err)
	}

	values := map[string]bool{}
	for line := range strings.SplitSeq(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		values[fields[0]] = fields[2] == "on"
	}

	for _, name := range names {
		if _, ok := values[name]; !ok {
			return nil, fmt.Errorf("selinux boolean %q is not defined on the host", name)
		}
	}

	return values, nil
}

// selinuxBooleanArgs renders the key=value arguments for setsebool, in the order of names.
func selinuxBooleanArgs(booleans map[string]bool, names []string) []string {
	args := make([]string, 0, len(names))
	for _, name := range names {
		value := "off"
		if booleans[name] {
			value = "on"
		}
		args = append(args, name+"="+value)
	}
	return args
}

// selinuxFcontextCommand renders a semanage fcontext call for op, which is -a, -m or -d.
func selinuxFcontextCommand(op string, fc distro.SELinuxFileContext) string {
	return fmt.Sprintf(
		"semanage fcontext %s -t %s -f %s %s",
		op,
		shellQuote(fc.Type),
		shellQuote(selinuxFileType(fc)),
		shellQuote(fc.Path),
	)
}

// straySELinuxModules is the modules an install added that no selected entry is named for.
func straySELinuxModules(before, after map[string]bool, selected []distro.SELinuxModule) []string {
	var strays []string
	for _, name := range slices.Sorted(maps.Keys(after)) {
		if !before[name] && !slices.ContainsFunc(selected, func(m distro.SELinuxModule) bool { return m.Name == name }) {
			strays = append(strays, name)
		}
	}
	return strays
}

// staleSELinuxModules is the recorded modules the host no longer selects at the priority they were installed with.
func staleSELinuxModules(recorded []selinuxStateModule, selected []distro.SELinuxModule) []selinuxStateModule {
	return slices.DeleteFunc(slices.Clone(recorded), func(r selinuxStateModule) bool {
		return slices.ContainsFunc(selected, func(m distro.SELinuxModule) bool {
			return m.Name == r.Name && selinuxModulePriority(m) == r.Priority
		})
	})
}

// staleSELinuxFileContexts is the recorded mappings the package no longer declares; a changed type is modified in place.
func staleSELinuxFileContexts(recorded []selinuxStateFileContext, declared []distro.SELinuxFileContext) []selinuxStateFileContext {
	return slices.DeleteFunc(slices.Clone(recorded), func(r selinuxStateFileContext) bool {
		return slices.ContainsFunc(declared, func(fc distro.SELinuxFileContext) bool {
			return fc.Path == r.Path && selinuxFileType(fc) == r.FileType
		})
	})
}

// selinuxModuleDigest is the sha256 of what m installs: its inline CIL, or its staged file.
func selinuxModuleDigest(m distro.SELinuxModule) (string, error) {
	if m.Source == "" {
		sum := sha256.Sum256([]byte(m.CIL))
		return hex.EncodeToString(sum[:]), nil
	}
	f, err := os.Open(m.LocalPath)
	if err != nil {
		return "", fmt.Errorf("selinux module %q is not in the package: %w", m.Name, err)
	}
	defer f.Close() //nolint:errcheck
	return helpers.GetSHA256Hash(f)
}

// selinuxModulePath is where an inline module's CIL lives on the host, and where a record without a file name points.
func selinuxModulePath(name string) string {
	return filepath.Join(SELinuxPolicyDir, name+".cil")
}

// selinuxModulePriority is the priority m installs at, defaulted when it sets none.
func selinuxModulePriority(m distro.SELinuxModule) int {
	if m.Priority <= 0 {
		return DefaultSELinuxModulePriority
	}
	return m.Priority
}

// semanageFileTypes maps the file-type names a package declares onto the single letters
// `semanage fcontext -f` accepts.
//
// The two vocabularies are not the same and semanage's is not guessable: it takes the letters ls
// shows in its mode field -- a, f, d, c, b, s, l, p -- and rejects anything else outright, with
// "argument -f/--ftype: invalid choice". The schema documents the words because they are what an
// operator writing YAML can read, so the translation has to happen here. Without it every mapping
// a package declares fails, which is the whole of the SELinux policy phase on any host whose
// package carries file contexts.
var semanageFileTypes = map[string]string{ //nolint:gochecknoglobals
	// keep-sorted start
	"all":     "a",
	"block":   "b",
	"char":    "c",
	"dir":     "d",
	"file":    "f",
	"pipe":    "p",
	"socket":  "s",
	"symlink": "l",
	// keep-sorted end
}

// selinuxFileType is the semanage file type fc applies to, defaulted when it sets none.
//
// A value semanage already accepts is passed through, so a package that spells the letter is not
// second-guessed, and so is anything neither table knows -- semanage names what it will not take,
// which is a better error than one invented here.
func selinuxFileType(fc distro.SELinuxFileContext) string {
	name := fc.FileType
	if name == "" {
		name = DefaultSELinuxFileType
	}
	if letter, ok := semanageFileTypes[strings.ToLower(name)]; ok {
		return letter
	}
	return name
}

// selinuxRelabelTarget resolves the path regular expression to a directory on h that restorecon
// can be pointed at, or "" when there is none. "/" is never returned: relabeling the whole
// filesystem is never what a single mapping asked for.
func selinuxRelabelTarget(h *cluster.Host, path string) string {
	prefix := selinuxLiteralPrefix(path)
	if prefix == "" {
		return ""
	}
	// Not FileExist: that is test -f, false for every directory.
	if pathExists(h, prefix) {
		return prefix
	}

	// The prefix can end mid-segment, as in /var/lib/ran*her, so the parent is the next candidate.
	parent := filepath.Dir(prefix)
	if parent == "/" || parent == "." || !pathExists(h, parent) {
		return ""
	}

	return parent
}

// selinuxLiteralPrefix returns the leading part of a file context path that holds no regular
// expression metacharacters, with any trailing separator removed. It returns "" when that leaves
// nothing usable. "." is treated as literal: it is a metacharacter, but it appears far more often
// as part of a real filename.
func selinuxLiteralPrefix(path string) string {
	cut := strings.IndexAny(path, `([*?+{|\^$`)
	if cut >= 0 {
		path = path[:cut]
	}

	// A trailing "/." is what a cut at the "*" in /opt/cni/bin/.* leaves behind, so the dot goes
	// with the separator here even though "." is otherwise treated as a literal character.
	path = strings.TrimRight(path, "/.")
	if path == "" || !strings.HasPrefix(path, "/") {
		return ""
	}

	return path
}

// shellQuote wraps s for a POSIX shell, so a path holding a space or a metacharacter reaches the
// command as one argument.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
