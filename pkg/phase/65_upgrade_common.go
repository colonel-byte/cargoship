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
	"fmt"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	configurer "github.com/colonel-byte/cargoship/types/os"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	drainNode    = `drain --delete-emptydir-data --ignore-daemonsets --disable-eviction %s`
	uncordonNode = `uncordon %s`
	readyNode    = `get node -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' %s`
)

// UpgradeHosts phase state
type UpgradeHosts struct {
	GenericPhase
	Distro  distrocfg.Distro
	service string
	hosts   cluster.Hosts
	leader  *cluster.Host
	dis     *distro.Distro
	// nodes maps a host to the name its node carries in the cluster. See nodeName.
	nodes nodeNameCache
}

// nodeName is what the cluster calls h's node. See nodeNameCache.
func (p *UpgradeHosts) nodeName(ctx context.Context, h *cluster.Host) string {
	return p.nodes.nameFor(ctx, p.leader, p.Distro, p.hosts, h)
}

// ShouldRun is true when there are workers
func (p *UpgradeHosts) ShouldRun() bool {
	return len(p.hosts) > 0
}

// waitForPackageManager comes first in an upgrade, so that a node waits for another package manager
// while it still serves, not once it is drained and stopped.
func (p *UpgradeHosts) waitForPackageManager(ctx context.Context, h *cluster.Host) error {
	w, ok := h.Configurer.(configurer.PackageManagerWaiter)
	if !ok {
		return nil
	}
	return w.WaitForPackageManager(ctx, h)
}

func (p *UpgradeHosts) drainNode(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("draining nodes", "node", h)
	return p.drainClusterNode(ctx, p.leader, p.Distro, p.nodeName(ctx, h))
}

func (p *UpgradeHosts) installDistro(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("installing distro packages", "host", h)
	return p.installPackages(ctx, h)
}

// preStartUpgrade runs the distro's kubeadm-style upgrade step, when it implements one. It comes
// before the drain and the stop: kubeadm checks that the node is Ready, and needs its kubelet to
// restart the control plane. A no-op for rke2/k3s, whose plain restart on the new binary is enough.
func (p *UpgradeHosts) preStartUpgrade(ctx context.Context, h *cluster.Host) error {
	u, ok := p.Distro.(distrocfg.PreStartUpgrader)
	if !ok {
		return nil
	}
	logger.From(ctx).Info("running pre-start upgrade step", "host", h)
	return u.PreStartUpgrade(ctx, h, *p.dis)
}

// engineFiles renders the files the engine reads beside its config. kubeadm gets none here: its upgrade
// keeps the API server's flags, so nothing it starts names a new file.
func (p *UpgradeHosts) engineFiles(ctx context.Context, h *cluster.Host) (map[string]distrocfg.DesiredFile, error) {
	if _, ok := p.Distro.(distrocfg.PreStartUpgrader); ok {
		return nil, nil
	}
	spec := p.manager.Config.Spec.Config
	return p.Distro.DesiredFiles(ctx, h, cluster.RuntimeMeta{
		Registries:            spec.Registries,
		ImagesControllersOnly: spec.Images.ControllersOnly,
	}, *p.dis)
}

// checkEngineFiles finds files that cannot be rendered while the node is still in service.
func (p *UpgradeHosts) checkEngineFiles(ctx context.Context, h *cluster.Host) error {
	_, err := p.engineFiles(ctx, h)
	return err
}

// writeMissingFiles writes the engine files the host does not have. The config already names them, such
// as an audit policy new in this package, and the engine does not start without them. One the host has
// is left to the config sync after the upgrade.
func (p *UpgradeHosts) writeMissingFiles(ctx context.Context, h *cluster.Host) error {
	files, err := p.engineFiles(ctx, h)
	if err != nil {
		return err
	}
	for path, file := range files {
		if h.FileExist(path) {
			continue
		}
		logger.From(ctx).Info("writing a file the upgraded engine needs", "host", h, "file", path)
		if err := h.WriteFile(path, string(file.Content), cmp.Or(file.Mode, defaultFileMode)); err != nil {
			return fmt.Errorf("writing %s: %w", path, err)
		}
	}
	return nil
}

func (p *UpgradeHosts) startService(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("waiting for the service to start", "service", p.service, "host", h)
	return p.startAndEnableService(ctx, h, p.service)
}

func (p *UpgradeHosts) waitForNodeReady(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("waiting for the node to be in a ready state", "host", h)
	return p.waitNodeReady(ctx, p.leader, p.Distro, p.nodeName(ctx, h))
}

func (p *UpgradeHosts) uncordonNode(ctx context.Context, h *cluster.Host) error {
	return uncordonClusterNode(ctx, p.leader, p.Distro, p.nodeName(ctx, h))
}
