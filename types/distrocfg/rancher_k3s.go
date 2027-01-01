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

package distrocfg

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/types/distrocfg/registry"
)

const (
	// DistroK3S id
	DistroK3S = "k3s"
)

// K3S distro struct
type K3S struct {
	RancherCommon
}

var (
	_ Distro      = (*K3S)(nil)
	_ Snapshotter = (*K3S)(nil)
)

func init() {
	registry.RegisterDistroModule(
		func(dis string) bool {
			return dis == DistroK3S
		},
		func() any {
			return &K3S{
				RancherCommon{
					Common{
						ID:                DistroK3S,
						BinaryDir:         "/usr/local/bin",
						Binary:            "k3s",
						Config:            "/etc/rancher/k3s/config.yaml",
						Token:             "/etc/rancher/k3s/token",
						Data:              "/var/lib/rancher/k3s",
						Supervisor:        6443,
						ServiceController: "k3s-server",
						ServiceWorker:     "k3s-agent",
					},
				},
			}
		},
	)
}

// AdminCredentials returns the cluster CA certificate and the admin client key pair, read
// out of the admin kubeconfig k3s writes on a controller host.
func (d *K3S) AdminCredentials(host *cluster.Host, dataDir string) (AdminCredentials, error) {
	return adminCredentials(host, d.KubeconfigPath(host, dataDir))
}

// KubeconfigPath returns the path to the admin config for a given
func (d *K3S) KubeconfigPath(_ *cluster.Host, _ string) string {
	return filepath.Join(filepath.Dir(d.Config), "k3s.yaml")
}

// KubectlCmdf returns a string with that can be executed to interact with the kubernetes cluster
func (d *K3S) KubectlCmdf(host *cluster.Host, dataDir string, s string, args ...any) string {
	return fmt.Sprintf(`env "KUBECONFIG=%s" %s`, d.KubeconfigPath(host, dataDir), d.DistroCmdf(`kubectl %s`, fmt.Sprintf(s, args...)))
}

// StopControllerService stops the controller service on the host
func (d *K3S) StopControllerService(h *cluster.Host) error {
	return d.stopService(h, d.GetControllerService(), "k3s-killall.sh")
}

// StopWorkerService stops the controller service on the host
func (d *K3S) StopWorkerService(h *cluster.Host) error {
	return d.stopService(h, d.GetWorkerService(), "k3s-killall.sh")
}

// StopDatastore stops the server and everything it started, which is where etcd and the API server run.
func (d *K3S) StopDatastore(_ context.Context, h *cluster.Host) error {
	return d.StopControllerService(h)
}
