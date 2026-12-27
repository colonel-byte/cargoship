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
	"path"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

// engineInstalled reports whether h carries the engine, and for a Bootstrapper whether it joined.
func engineInstalled(h *cluster.Host, d distrocfg.Distro) bool {
	if b, ok := d.(distrocfg.Bootstrapper); ok {
		return b.IsBootstrapped(h)
	}
	return h.Metadata.DistroVersion != "" && h.Metadata.DistroVersion != UnknownVersion
}

// holdsClusterData reports whether h stores the state of a cluster it formed or joined. k3s and RKE2
// only write these once that worked, where a host whose join failed has the engine and neither.
func holdsClusterData(h *cluster.Host, d distrocfg.Distro) bool {
	for _, data := range []string{"etcd/member/wal", "state.db"} {
		if _, err := h.Stat(path.Join(d.DataDirPath(), "server/db", data)); err == nil {
			return true
		}
	}
	return false
}

// electLeader picks the controller the others join through and marks it, and only it, as the leader.
//
// A controller already in the cluster comes before one that is not, whatever order they are listed
// in: a fresh host leading would form a second cluster. The first one listed leads a new cluster.
func electLeader(ctx context.Context, hosts cluster.Hosts, d distrocfg.Distro) *cluster.Host {
	controllers := hosts.Controllers()
	_, bootstraps := d.(distrocfg.Bootstrapper)
	installed := func(h *cluster.Host) bool { return engineInstalled(h, d) }
	// An engine that runs counts even when its version could not be read.
	running := func(h *cluster.Host) bool {
		return h.ServiceIsRunning(ctx, d.GetControllerService()) && (!bootstraps || installed(h))
	}
	member := func(h *cluster.Host) bool { return !bootstraps && holdsClusterData(h, d) }

	leader := controllers.First()
	for _, qualifies := range []func(*cluster.Host) bool{running, member, installed} {
		if h := controllers.Find(qualifies); h != nil {
			leader = h
			break
		}
	}
	markLeader(controllers, leader)
	return leader
}

// currentLeader returns the leader an earlier phase elected, and elects one when none did.
//
// It is not elected again, since a fresh controller started since then would now qualify.
func currentLeader(ctx context.Context, hosts cluster.Hosts, d distrocfg.Distro) *cluster.Host {
	if leader := hosts.Controllers().Find(isLeader); leader != nil {
		return leader
	}
	return electLeader(ctx, hosts, d)
}

func isLeader(h *cluster.Host) bool {
	return h.Metadata.IsLeader
}

// markLeader sets IsLeader on leader and clears it on every other controller.
func markLeader(controllers cluster.Hosts, leader *cluster.Host) {
	for _, h := range controllers {
		h.Metadata.IsLeader = h == leader
	}
}
