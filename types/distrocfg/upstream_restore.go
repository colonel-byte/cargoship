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
	_ "embed" // the restore scripts
	"errors"
	"fmt"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// etcdutlPath is where an upstream package puts the etcdutl that matches its etcd.
const etcdutlPath = "/usr/local/bin/etcdutl"

// The two scripts a restore runs over SSH. Like the snapshot script they are files, so that what
// runs as root on a controller can be read on its own; neither is installed on a host.
var (
	//go:embed etcd-snapshot/stop-datastore.sh
	stopDatastore string
	//go:embed etcd-snapshot/restore-member.sh
	restoreMember string
)

// ErrNoEtcdutl is returned for a controller whose package did not put etcdutl on it.
var ErrNoEtcdutl = errors.New("no " + etcdutlPath + " on this host: set cargoship.etcd.snapshot.enabled in the cluster's values and apply, see " + snapshotGuide)

// CheckSnapshot has etcdutl read the snapshot at path, which fails for a missing or damaged file.
func (d *Upstream) CheckSnapshot(ctx context.Context, host *cluster.Host, path string) error {
	if err := ValidateSnapshotPath(path); err != nil {
		return err
	}
	if !host.FileExist(etcdutlPath) {
		return fmt.Errorf("%s: %w", host, ErrNoEtcdutl)
	}
	if out, err := host.SudoExecOutputContext(ctx, etcdutlPath+" snapshot status "+path); err != nil {
		return fmt.Errorf("%w: %s cannot read %s: %s", ErrNoSnapshotFile, host, path, out)
	}
	return nil
}

// StopDatastore moves host's etcd and API server manifests aside and waits for both to exit.
func (d *Upstream) StopDatastore(ctx context.Context, host *cluster.Host) error {
	if err := host.SudoExecContext(ctx, stopDatastore); err != nil {
		return fmt.Errorf("stopping etcd and the API server: %w", err)
	}
	return nil
}

// RestoreSnapshot rewrites host's etcd data from the snapshot at path as a one-member cluster,
// keeping the old data beside it, and returns the manifests so the kubelet starts etcd again.
func (d *Upstream) RestoreSnapshot(ctx context.Context, host *cluster.Host, path string) (string, error) {
	if err := ValidateSnapshotPath(path); err != nil {
		return "", err
	}
	// The path has passed ValidateSnapshotPath, so it cannot close the quotes.
	out, err := host.SudoExecOutputContext(ctx, "snapshot_file='"+path+"'\n"+restoreMember)
	if err != nil {
		return out, fmt.Errorf("etcdutl snapshot restore: %w", err)
	}
	return out, nil
}
