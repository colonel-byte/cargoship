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
	// DistroRKE2 id
	DistroRKE2 = "rke2"
)

// RKE2 distro struct
type RKE2 struct {
	RancherCommon
}

var (
	_ Distro      = (*RKE2)(nil)
	_ Snapshotter = (*RKE2)(nil)
)

func init() {
	registry.RegisterDistroModule(
		func(dis string) bool {
			return dis == DistroRKE2
		},
		func() any {
			return &RKE2{
				RancherCommon{
					Common{
						ID:                DistroRKE2,
						BinaryDir:         "/usr/local/bin",
						Binary:            "rke2",
						Config:            "/etc/rancher/rke2/config.yaml",
						Token:             "/etc/rancher/rke2/token",
						Data:              "/var/lib/rancher/rke2",
						Supervisor:        9345,
						ServiceController: "rke2-server",
						ServiceWorker:     "rke2-agent",
					},
				},
			}
		},
	)
}

// AdminCredentials returns the cluster CA certificate and the admin client key pair, read
// out of the admin kubeconfig rke2 writes on a controller host.
func (d *RKE2) AdminCredentials(host *cluster.Host, dataDir string) (AdminCredentials, error) {
	return adminCredentials(host, d.KubeconfigPath(host, dataDir))
}

// KubeconfigPath returns the path to the admin config for a given distro
func (d *RKE2) KubeconfigPath(_ *cluster.Host, _ string) string {
	return filepath.Join(filepath.Dir(d.Config), "rke2.yaml")
}

// KubectlCmdf returns a string with that can be executed to interact with the kubernetes cluster
func (d *RKE2) KubectlCmdf(host *cluster.Host, dataDir string, s string, args ...any) string {
	return fmt.Sprintf(`env "KUBECONFIG=%s" %s/bin/kubectl %s`, d.KubeconfigPath(host, dataDir), d.DataDirPath(), fmt.Sprintf(s, args...))
}

// StopControllerService implements Distro.
func (d *RKE2) StopControllerService(h *cluster.Host) error {
	return d.stopService(h, d.GetControllerService(), "rke2-killall.sh")
}

// StopWorkerService implements Distro.
func (d *RKE2) StopWorkerService(h *cluster.Host) error {
	return d.stopService(h, d.GetWorkerService(), "rke2-killall.sh")
}

// StopDatastore stops the server and everything it started, which is where etcd and the API server run.
func (d *RKE2) StopDatastore(_ context.Context, h *cluster.Host) error {
	return d.StopControllerService(h)
}
