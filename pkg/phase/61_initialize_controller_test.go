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
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/k0sproject/dig"
	"github.com/stretchr/testify/require"
)

// fakeServiceState is a HostServices double that reports a fixed running state, for testing the
// non-Bootstrapper fallback path of controllersNeedingInit/workersNeedingInit.
type fakeServiceState struct {
	running bool
}

func (f *fakeServiceState) ServiceIsRunning(context.Context, string) bool { return f.running }
func (f *fakeServiceState) StartService(context.Context, string) error    { return nil }
func (f *fakeServiceState) StopService(context.Context, string) error     { return nil }
func (f *fakeServiceState) RestartService(context.Context, string) error  { return nil }
func (f *fakeServiceState) EnableService(context.Context, string) error   { return nil }

// fakeServiceDistro is a Distro that does not implement Bootstrapper, matching rke2/k3s.
type fakeServiceDistro struct {
	distrocfg.Distro
}

func (fakeServiceDistro) GetControllerService() string { return "control-service" }
func (fakeServiceDistro) GetWorkerService() string     { return "worker-service" }
func (fakeServiceDistro) DataDirPath() string          { return "/data" }

// fakeBootstrapperDistro is a Distro that implements Bootstrapper, matching upstream/kubeadm.
type fakeBootstrapperDistro struct {
	distrocfg.Distro
	bootstrapped   map[string]bool
	bootstrapCalls []string
	bootstrapErr   error
}

func (f *fakeBootstrapperDistro) IsBootstrapped(h *cluster.Host) bool {
	return f.bootstrapped[h.Hostname]
}

func (f *fakeBootstrapperDistro) Bootstrap(_ context.Context, h *cluster.Host, _ cluster.RuntimeMeta, _ distro.Distro) error {
	f.bootstrapCalls = append(f.bootstrapCalls, h.Hostname)
	return f.bootstrapErr
}

func newServiceHost(hostname string, controller bool, running bool) *cluster.Host {
	role := cluster.RoleWorker
	if controller {
		role = cluster.RoleController
	}
	h := &cluster.Host{Hostname: hostname, Role: role}
	h.Metadata.DistroVersion = UnknownVersion
	h.SetServices(&fakeServiceState{running: running})
	return h
}

func TestControllersNeedingInitFallsBackToServiceCheck(t *testing.T) {
	d := fakeServiceDistro{}
	running := newServiceHost("controller-running", true, true)
	stopped := newServiceHost("controller-stopped", true, false)
	worker := newServiceHost("worker-1", false, false)

	got := controllersNeedingInit(context.Background(), cluster.Hosts{running, stopped, worker}, d)

	require.Len(t, got, 1)
	require.Equal(t, "controller-stopped", got[0].Hostname)
}

func TestControllersNeedingInitUsesBootstrapperWhenImplemented(t *testing.T) {
	d := &fakeBootstrapperDistro{bootstrapped: map[string]bool{"controller-done": true}}
	done := &cluster.Host{Hostname: "controller-done", Role: cluster.RoleController}
	pending := &cluster.Host{Hostname: "controller-pending", Role: cluster.RoleController}
	worker := &cluster.Host{Hostname: "worker-1", Role: cluster.RoleWorker}

	got := controllersNeedingInit(context.Background(), cluster.Hosts{done, pending, worker}, d)

	require.Len(t, got, 1)
	require.Equal(t, "controller-pending", got[0].Hostname)
}

func TestValidateK3SDatastore(t *testing.T) {
	etcdName := "/var/lib/rancher/k3s/server/db/etcd/name"

	tests := []struct {
		name        string
		distroType  string
		controllers int
		engine      dig.Mapping
		leaderFiles map[string]string
		wantErr     bool
	}{
		{
			name:        "two controllers on the sqlite default are refused",
			distroType:  distrocfg.DistroK3S,
			controllers: 2,
			wantErr:     true,
		},
		{
			name:        "one controller needs no shared datastore",
			distroType:  distrocfg.DistroK3S,
			controllers: 1,
		},
		{
			name:        "cluster-init selects embedded etcd",
			distroType:  distrocfg.DistroK3S,
			controllers: 2,
			engine: dig.Mapping{
				"config": dig.Mapping{
					"cluster-init": true,
				},
			},
		},
		{
			name:        "cluster-init set false is still sqlite",
			distroType:  distrocfg.DistroK3S,
			controllers: 2,
			engine: dig.Mapping{
				"config": dig.Mapping{
					"cluster-init": false,
				},
			},
			wantErr: true,
		},
		{
			name:        "an external datastore is shared already",
			distroType:  distrocfg.DistroK3S,
			controllers: 2,
			engine: dig.Mapping{
				"config": dig.Mapping{
					"datastore-endpoint": "postgres://db.internal:5432/k3s",
				},
			},
		},
		{
			name:        "an etcd member already on the first controller",
			distroType:  distrocfg.DistroK3S,
			controllers: 2,
			leaderFiles: map[string]string{
				etcdName: "kc0-1234",
			},
		},
		{
			name:        "rke2 always runs etcd",
			distroType:  distrocfg.DistroRKE2,
			controllers: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hosts := cluster.Hosts{}
			for range tt.controllers {
				h := &cluster.Host{Role: cluster.RoleController}
				h.SetFS(&fileFS{})
				hosts = append(hosts, h)
			}
			hosts[0].SetFS(&fileFS{files: tt.leaderFiles})
			hosts = append(hosts, &cluster.Host{Role: cluster.RoleWorker})

			d := &distro.Distro{}
			d.Spec.Type = tt.distroType
			d.Spec.Config.Engine = tt.engine

			err := validateK3SDatastore(d, hosts, hosts[0], "/var/lib/rancher/k3s")
			if tt.wantErr {
				require.ErrorIs(t, err, ErrK3SNeedsClusterDatastore)
				return
			}
			require.NoError(t, err)
		})
	}

	t.Run("no package, as on reset", func(t *testing.T) {
		hosts := cluster.Hosts{
			&cluster.Host{Role: cluster.RoleController},
			&cluster.Host{Role: cluster.RoleController},
		}
		require.NoError(t, validateK3SDatastore(nil, hosts, hosts[0], "/var/lib/rancher/k3s"))
	})
}
