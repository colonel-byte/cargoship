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

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/internal/clustercfg"
	"github.com/colonel-byte/cargoship/pkg/helpers"
	"github.com/colonel-byte/cargoship/pkg/utils"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	randomLength = 64
)

// ConfigureEngine writes the engine configuration to host engine config dir
type ConfigureEngine struct {
	GenericPhase
	Distro distrocfg.Distro
	// Keyring decrypts encrypted registry credentials, in either supported format. If it holds
	// nothing that reads a given value, Prepare errors.
	Keyring *clustercfg.Keyring
	run     cluster.RuntimeMeta
	hosts   cluster.Hosts
	control cluster.Hosts
	// snapshots is the package's cargoship.etcd.snapshot values, and snapshotsDeclared whether it has any.
	snapshots         distrocfg.SnapshotSchedule
	snapshotsDeclared bool
}

// Prepare the phase
func (p *ConfigureEngine) Prepare(ctx context.Context, c *cluster.Cluster, d *distro.Distro) error {
	if err := p.GenericPhase.Prepare(c, d); err != nil {
		logger.From(ctx).Warn("got", "error", err)
	}
	p.hosts = p.manager.Config.Spec.Hosts
	p.control = p.hosts.Filter(func(h *cluster.Host) bool {
		return h.IsController()
	})

	p.run = p.manager.Config.RuntimeMetadata

	p.run.Leader = electLeader(ctx, p.hosts, p.Distro)

	p.run.ControllerTLS = append(p.run.ControllerTLS, c.Spec.Config.LoadBalancer)
	p.run.LoadBalancer = c.Spec.Config.LoadBalancer

	if err := clustercfg.DecryptRegistryAuth(c, p.Keyring); err != nil {
		logger.From(ctx).Warn("failed to decrypt registry auth", "error", err)
		return err
	}
	p.run.Registries = c.Spec.Config.Registries
	p.run.ImagesControllersOnly = c.Spec.Config.Images.ControllersOnly

	for _, h := range p.control {
		p.run.ControllerTLS = append(p.run.ControllerTLS, h.Configurer.Hostname(h))
		p.run.ControllerTLS = append(p.run.ControllerTLS, h.Configurer.LongHostname(h))
	}

	// The operator's own names go on last: a cluster reached through a VIP, a proxy or an
	// external alias needs those on the certificate too, and nothing derives them.
	p.run.ControllerTLS = helpers.Unique(append(p.run.ControllerTLS, c.Spec.Config.TLSSan...))

	p.run.ControllerToken = ""
	if p.run.Leader.FileExist(p.Distro.JoinTokenPath()) {
		if token, err := p.run.Leader.ReadFile(p.Distro.JoinTokenPath()); err == nil {
			p.run.ControllerToken = token
		} else {
			logger.From(ctx).Warn("failed to read token file", "error", err)
		}
	}
	if token, err := utils.RandomString(randomLength); err == nil && p.run.ControllerToken == "" {
		p.run.ControllerToken = token
	} else if err != nil {
		logger.From(ctx).Warn("failed to read random - control", "error", err)
		return err
	}

	p.run.AgentToken = ""
	if p.run.Leader.FileExist(p.Distro.JoinTokenPathAgent()) {
		if token, err := p.run.Leader.ReadFile(p.Distro.JoinTokenPathAgent()); err == nil {
			p.run.AgentToken = token
		} else {
			logger.From(ctx).Warn("failed to read agent token file", "error", err)
		}
	}
	if token, err := utils.RandomString(randomLength); err == nil && p.run.AgentToken == "" {
		p.run.AgentToken = token
	} else if err != nil {
		logger.From(ctx).Warn("failed to read random - agent", "error", err)
		return err
	}

	return nil
}

// Title returns the phase title
func (p *ConfigureEngine) Title() string {
	return "Configure engine"
}

// Explanation about the current phase, used for documentation generation
func (p *ConfigureEngine) Explanation() string {
	return "Runs distro specific operations"
}

// Run the phase title
func (p *ConfigureEngine) Run(ctx context.Context) error {
	warnUnknownCargoshipValues(ctx, p.manager.Values)
	// Read once, before any host is touched, so a bad value fails the phase and not the fifth host.
	schedule, declared, err := distrocfg.ParseSnapshotSchedule(p.manager.Values)
	if err != nil {
		return err
	}
	p.snapshots, p.snapshotsDeclared = schedule, declared
	return p.parallelDo(ctx, p.hosts, p.configureEngine)
}

// warnUnknownCargoshipValues names each cargoship key this binary does not know and carries on: a
// package may be newer than the binary. With strict values on, NewManager has already refused it.
func warnUnknownCargoshipValues(ctx context.Context, values map[string]any) {
	for _, path := range distrocfg.UnknownCargoshipValues(values) {
		logger.From(ctx).Warn(path+" is not recognised by this version of cargoship and may need a newer version to work as intended; continuing", "value", path)
	}
}

func (p *ConfigureEngine) configureEngine(ctx context.Context, h *cluster.Host) error {
	logger.From(ctx).Info("applying config", "host", h)
	if err := p.Distro.ConfigureEngine(ctx, h, p.run, *p.GetDistro()); err != nil {
		return err
	}
	// A package that declares no snapshot values has nothing installed and nothing removed.
	if scheduler, ok := p.Distro.(distrocfg.SnapshotScheduler); ok && p.snapshotsDeclared {
		return scheduler.SyncSnapshotSchedule(ctx, h, p.snapshots)
	}
	return nil
}
