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
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/node"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

// Four phases take a node out of the cluster, change it, and put it back: the two initialize
// phases start a service on a fresh host, and the upgrade and config-sync phases drain, restart
// and wait for ready. The steps in the middle were written out once per phase, and the copies
// drifted in their log lines while staying identical in the parts that are easy to get wrong --
// the fire-and-wait around systemd, the readiness probe's string comparison. They live here for
// the same reason resolveNodeNames does, one file over: so the next phase that needs one does
// not learn it a fifth time.
//
// Each caller keeps its own log line. What is shared is the mechanism, not what it says.

// nodeNameCache resolves what the cluster calls each host's node, once per phase.
//
// The lookup is deferred rather than done in Prepare because it costs a kubectl call on the
// leader, and a phase with nothing to do should not make one. Resolving it on first use rather
// than per host keeps that at one call for the whole phase however many hosts it touches.
type nodeNameCache struct {
	names map[string]string
	once  sync.Once
}

// nameFor returns the name h's node carries in the cluster, or "" when it has none.
func (c *nodeNameCache) nameFor(ctx context.Context, leader *cluster.Host, d distrocfg.Distro, hosts cluster.Hosts, h *cluster.Host) string {
	c.once.Do(func() {
		c.names = resolveNodeNames(ctx, leader, d, hosts)
	})
	return nodeNameFor(c.names, h)
}

// startAndEnableService starts service on h, waits for it to report running, and enables it.
//
// The start is fired into a goroutine and the outcome is read from the retry rather than from
// StartService: a unit that takes minutes to settle makes systemd's own start block for the
// whole of it, and a failure there says only that the start timed out. The retry on
// ServiceRunningFunc polls instead, which is what lets captureServiceLogsOnFailure attach the
// unit's own log from startedAt when it never comes up.
func (p *GenericPhase) startAndEnableService(ctx context.Context, h *cluster.Host, service string) error {
	startedAt := time.Now()
	go func() {
		// The batch cancels ctx when it is done, and a start cut short by that has not failed.
		if err := h.StartService(ctx, service); err != nil && ctx.Err() == nil {
			logger.From(ctx).Warn("failed to start", "service", service, "host", h)
		}
	}()

	if err := p.manager.RetryTimeout(ctx, node.ServiceRunningFunc(h, service)); err != nil {
		return p.captureServiceLogsOnFailure(ctx, h, service, startedAt, err)
	}

	return h.EnableService(ctx, service)
}

// drainedAnnotation marks a node Cargoship drained and has not put back. UncordonDrained looks for it.
const drainedAnnotation = "cargoship.colonel-byte.dev/drained"

const (
	markDrained   = `annotate --overwrite node %s ` + drainedAnnotation + `=true`
	unmarkDrained = `annotate node %s ` + drainedAnnotation + `-`
)

// drainClusterNode drains nodeName through the leader, retrying for the manager's timeout. The node
// is marked first, so that a run that ends before uncordoning it leaves a trace a later one can find.
//
// With no timeout set, as in a reset, the default one only limits the retries: a drain that is still
// moving pods is left to finish.
func (p *GenericPhase) drainClusterNode(ctx context.Context, leader *cluster.Host, d distrocfg.Distro, nodeName string) error {
	err := p.manager.RetryTimeout(ctx, func(retryCtx context.Context) error {
		if err := leader.Sudo().ExecContext(retryCtx, d.KubectlCmdf(leader, d.DataDirPath(), markDrained, nodeName)); err != nil {
			return err
		}
		drainCtx := retryCtx
		if p.manager.Timeout <= 0 {
			drainCtx = ctx
		}
		return leader.Sudo().ExecContext(drainCtx, d.KubectlCmdf(leader, d.DataDirPath(), drainNode, nodeName))
	})
	if err != nil {
		return fmt.Errorf("failed to drain node %s, it may still be cordoned: %w", nodeName, err)
	}
	return nil
}

// waitNodeReady blocks until the cluster reports nodeName Ready on enough checks in a row, or the
// manager's timeout runs out.
//
// One check is not enough: the cluster keeps reporting a stopped node Ready until its lease runs
// out, so the first answer after a restart can be the one from before it.
func (p *GenericPhase) waitNodeReady(ctx context.Context, leader *cluster.Host, d distrocfg.Distro, nodeName string) error {
	return p.manager.RetryTimeout(ctx, func(ctx context.Context) error {
		return p.manager.NodeReady.wait(ctx, func() error {
			out, err := leader.Sudo().ExecOutputContext(ctx, d.KubectlCmdf(leader, d.DataDirPath(), readyNode, nodeName))
			if err != nil {
				return err
			}
			if strings.ToLower(out) != "true" {
				return errors.New("node not ready")
			}
			return nil
		})
	})
}

// The NodeReady a zero value stands for.
const (
	DefaultNodeReadyInterval = 10 * time.Second
	DefaultNodeReadyPasses   = 3
)

// NodeReady is how a restarted node has to look before a phase moves on to the next one.
type NodeReady struct {
	// Interval is the time between two checks. Zero means DefaultNodeReadyInterval.
	Interval time.Duration
	// Passes is how many checks in a row have to find the node Ready. Zero means DefaultNodeReadyPasses.
	Passes int
}

// wait runs check every Interval until it succeeds Passes times in a row or ctx ends.
func (r NodeReady) wait(ctx context.Context, check func() error) error {
	interval := cmp.Or(r.Interval, DefaultNodeReadyInterval)
	passes := cmp.Or(r.Passes, DefaultNodeReadyPasses)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for passed := 0; ; {
		err := check()
		if err == nil {
			passed++
		} else {
			if passed > 0 {
				logger.From(ctx).Info("node stopped being ready, starting the count again", "passed", passed, "wanted", passes, "error", err)
			}
			passed = 0
		}
		if passed >= passes {
			return nil
		}
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-ticker.C:
		}
	}
}

// uncordonClusterNode puts nodeName back into scheduling. No retry: it is the last step of a
// walk whose earlier steps already established that the leader answers.
func uncordonClusterNode(ctx context.Context, leader *cluster.Host, d distrocfg.Distro, nodeName string) error {
	if err := leader.Sudo().ExecContext(ctx, d.KubectlCmdf(leader, d.DataDirPath(), uncordonNode, nodeName)); err != nil {
		return err
	}
	return leader.Sudo().ExecContext(ctx, d.KubectlCmdf(leader, d.DataDirPath(), unmarkDrained, nodeName))
}

// installPackages runs the install closure the package staged on h, when it staged one.
//
// The closure is cleared once it has run, so it runs at most once per host. That is what lets
// InstallStagedFiles tell a host whose install nothing ran from one that is already installed:
// the initialize and upgrade phases are each gated on having a host to act on, and a converge of
// a cluster already at the package's version runs neither -- see InstallStagedFiles for what that
// left behind.
func (p *GenericPhase) installPackages(ctx context.Context, h *cluster.Host) error {
	install := h.Metadata.Install
	if install == nil {
		return nil
	}
	h.Metadata.Install = nil
	err := install(ctx, h)
	// After the install, because that is what moves a staged file to the path its label is keyed on.
	p.relabelUploads(ctx, h)
	return err
}

// relabelUploads gives what this run placed on h the type the host's SELinux policy holds for it.
//
// A file keeps the type of the directory it was created in, through a rename too, so a staged
// engine binary stays bin_t whatever the policy says about its path. Failing only warns. See #1372.
func (p *GenericPhase) relabelUploads(ctx context.Context, h *cluster.Host) {
	targets := relabelTargets(h.Metadata.CreatedDirs, h.Metadata.UploadedFiles)
	if len(targets) == 0 || !selinuxPolicyCapable(h) {
		return
	}

	logger.From(ctx).Info("relabeling uploaded files", "host", h, "paths", len(targets))
	if err := p.Wet(func() error {
		return h.SudoExec(restoreconUploadsCommand(targets))
	}); err != nil {
		logger.From(ctx).Warn("failed to relabel uploaded files, they keep the type of their directory", "host", h, "error", err)
	}
}

// relabelTargets is the directories this run created and the paths it uploaded, without repeats.
func relabelTargets(createdDirs, uploaded []string) []string {
	targets := slices.Clone(createdDirs)
	for _, e := range ParseManifest(strings.Join(uploaded, "\n")) {
		targets = append(targets, e.Path)
	}
	slices.Sort(targets)
	return slices.Compact(targets)
}

// restoreconUploadsCommand relabels targets, descending into the directories among them.
func restoreconUploadsCommand(targets []string) string {
	quoted := make([]string, 0, len(targets))
	for _, t := range targets {
		quoted = append(quoted, shellQuote(t))
	}
	// No -F: it resets the whole context, stripping MCS categories. -i skips a path already gone.
	return "restorecon -i -R " + strings.Join(quoted, " ")
}

// checkOtherControllers makes sure that stopping the controllers in hosts one by one keeps the rest up,
// since etcd loses its quorum when one goes down beside another that already is.
//
// One that is down is moved to the front when it is in hosts, where the walk repairs it. Any other
// stops the run.
func (p *GenericPhase) checkOtherControllers(ctx context.Context, leader *cluster.Host, d distrocfg.Distro, hosts cluster.Hosts) error {
	service := d.GetControllerService()
	controllers := p.manager.Config.Spec.Hosts.Controllers().Filter(func(h *cluster.Host) bool {
		return engineInstalled(h, d) || h.ServiceIsRunning(ctx, service)
	})
	if len(controllers) < 2 {
		return nil
	}

	var names map[string]string
	// Retried, because a control plane started moments ago may not answer yet.
	err := p.manager.RetryTimeout(ctx, func(ctx context.Context) error {
		if names = resolveNodeNames(ctx, leader, d, controllers); names == nil {
			return errors.New("the cluster did not list its nodes")
		}
		return nil
	})
	if err != nil {
		return err
	}

	var mu sync.Mutex
	down := map[*cluster.Host]error{}
	err = p.parallelDo(ctx, controllers, func(ctx context.Context, h *cluster.Host) error {
		err := ErrEngineStopped
		if h.ServiceIsRunning(ctx, service) {
			err = p.waitNodeReady(ctx, leader, d, nodeNameFor(names, h))
		}
		if err != nil {
			mu.Lock()
			defer mu.Unlock()
			down[h] = err
		}
		return nil
	})
	if err != nil {
		return err
	}

	var refused error
	for _, h := range controllers {
		if down[h] != nil && !slices.Contains(hosts, h) {
			refused = errors.Join(refused, fmt.Errorf("not taking another controller down while %s is: %w", h, down[h]))
		}
	}
	slices.SortStableFunc(hosts, func(a, b *cluster.Host) int {
		switch {
		case (down[a] != nil) == (down[b] != nil):
			return 0
		case down[a] != nil:
			return -1
		}
		return 1
	})
	return refused
}
