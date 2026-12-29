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
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

// fakePreStartUpgraderDistro is a Distro that implements PreStartUpgrader, matching
// upstream/kubeadm's mid-sequence upgrade step.
type fakePreStartUpgraderDistro struct {
	fakeServiceDistro
	calls []string
	err   error
}

func (f *fakePreStartUpgraderDistro) PreStartUpgrade(_ context.Context, h *cluster.Host, _ distro.Distro) error {
	f.calls = append(f.calls, h.Hostname)
	return f.err
}

func TestPreStartUpgradeNoOpWhenNotImplemented(t *testing.T) {
	p := &UpgradeHosts{Distro: fakeServiceDistro{}, dis: &distro.Distro{}}
	h := &cluster.Host{Hostname: "node1"}

	require.NoError(t, p.preStartUpgrade(context.Background(), h))
}

func TestPreStartUpgradeDispatchesWhenImplemented(t *testing.T) {
	d := &fakePreStartUpgraderDistro{}
	p := &UpgradeHosts{Distro: d, dis: &distro.Distro{}}
	h := &cluster.Host{Hostname: "node1"}

	require.NoError(t, p.preStartUpgrade(context.Background(), h))
	require.Equal(t, []string{"node1"}, d.calls)
}

func TestPreStartUpgradePropagatesError(t *testing.T) {
	wantErr := errors.New("kubeadm upgrade apply failed")
	d := &fakePreStartUpgraderDistro{err: wantErr}
	p := &UpgradeHosts{Distro: d, dis: &distro.Distro{}}
	h := &cluster.Host{Hostname: "node1"}

	err := p.preStartUpgrade(context.Background(), h)

	require.ErrorIs(t, err, wantErr)
}

// TestUpgradeRunsTheDistroStepFirst fails if a step that needs the host runs before the distro's
// own. The host is not connected, so a drain or a stop ahead of it would return another error.
func TestUpgradeRunsTheDistroStepFirst(t *testing.T) {
	wantErr := errors.New("kubeadm upgrade apply failed")
	h := &cluster.Host{Hostname: "node1"}
	setUp := func(p *UpgradeHosts) {
		p.manager = &Manager{Config: &cluster.Cluster{}}
		p.Distro = &fakePreStartUpgraderDistro{err: wantErr}
		p.dis = &distro.Distro{}
		p.hosts = cluster.Hosts{h}
		p.leader = h
	}

	controller := &UpgradeController{}
	setUp(&controller.UpgradeHosts)
	require.ErrorIs(t, controller.Run(context.Background()), wantErr)

	workers := &UpgradeWorkers{WorkerConcurrent: "1"}
	setUp(&workers.UpgradeHosts)
	require.ErrorIs(t, workers.Run(context.Background()), wantErr)
}

// fakeEngineFilesDistro is a Distro whose engine reads two files beside its config.
type fakeEngineFilesDistro struct {
	fakeServiceDistro
	err error
}

func (f fakeEngineFilesDistro) DesiredFiles(context.Context, *cluster.Host, cluster.RuntimeMeta, distro.Distro) (map[string]distrocfg.DesiredFile, error) {
	return map[string]distrocfg.DesiredFile{
		"/etc/engine/audit.yaml":      {Content: []byte("new policy")},
		"/etc/engine/registries.yaml": {Content: []byte("new registries")},
	}, f.err
}

// TestUpgradeWritesTheFilesTheNewConfigNames upgrades a node to a package that adds an audit policy.
func TestUpgradeWritesTheFilesTheNewConfigNames(t *testing.T) {
	fsys := &fileFS{files: map[string]string{"/etc/engine/registries.yaml": "old registries"}}
	h := &cluster.Host{Hostname: "node1"}
	h.SetFS(fsys)
	p := &UpgradeHosts{
		Distro: fakeEngineFilesDistro{},
		dis:    &distro.Distro{},
	}
	p.manager = &Manager{Config: &cluster.Cluster{}}

	require.NoError(t, p.writeMissingFiles(t.Context(), h))
	require.Equal(t, map[string]string{
		"/etc/engine/audit.yaml": "new policy",
		// A changed file is the config sync's, which compares it to tell whether to restart the engine.
		"/etc/engine/registries.yaml": "old registries",
	}, fsys.files)
}

// TestUpgradeChecksTheFilesFirst fails if a node is touched for files that cannot be rendered. The host
// is not connected, so any step ahead of the check would return another error.
func TestUpgradeChecksTheFilesFirst(t *testing.T) {
	wantErr := errors.New("these registries need a newer engine")
	h := &cluster.Host{Hostname: "node1"}
	setUp := func(p *UpgradeHosts) {
		p.manager = &Manager{Config: &cluster.Cluster{}}
		p.Distro = fakeEngineFilesDistro{err: wantErr}
		p.dis = &distro.Distro{}
		p.hosts = cluster.Hosts{h}
		p.leader = h
	}

	controller := &UpgradeController{}
	setUp(&controller.UpgradeHosts)
	require.ErrorIs(t, controller.Run(t.Context()), wantErr)

	workers := &UpgradeWorkers{WorkerConcurrent: "1"}
	setUp(&workers.UpgradeHosts)
	require.ErrorIs(t, workers.Run(t.Context()), wantErr)
}
