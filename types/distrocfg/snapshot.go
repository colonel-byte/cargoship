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
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// ErrInvalidSnapshotName is returned for a snapshot name that is not safe to hand to a shell.
var ErrInvalidSnapshotName = errors.New("a snapshot name is lowercase letters, digits and hyphens, starting with a letter or a digit")

// ErrNoEmbeddedEtcd is returned for a server whose datastore is not embedded etcd, so has no snapshots.
var ErrNoEmbeddedEtcd = errors.New("this server does not run embedded etcd, so there is nothing to snapshot")

// ErrInvalidSnapshotPath is returned for a snapshot path that is not safe to hand to a shell.
var ErrInvalidSnapshotPath = errors.New("a snapshot path is absolute, and made of letters, digits, '.', '_', '-' and '/'")

// ErrNoSnapshotFile is returned for a snapshot path that names no file on the controller asked to restore it.
var ErrNoSnapshotFile = errors.New("no such snapshot on this host")

var snapshotNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidateSnapshotName rejects a name that is not plain enough to reach a shell on a host unquoted.
func ValidateSnapshotName(name string) error {
	if !snapshotNameRegex.MatchString(name) {
		return fmt.Errorf("%w: got %q", ErrInvalidSnapshotName, name)
	}
	return nil
}

// ValidateSnapshotPath rejects a path that is not plain enough to reach a shell on a host unquoted.
func ValidateSnapshotPath(path string) error {
	if !snapshotDirRegex.MatchString(path) {
		return fmt.Errorf("%w: got %q", ErrInvalidSnapshotPath, path)
	}
	return nil
}

// requireEmbeddedEtcd refuses a server with no etcd data directory: a k3s on sqlite or an external datastore.
func (d *RancherCommon) requireEmbeddedEtcd(host *cluster.Host) error {
	etcdDir := filepath.Join(d.DataDirPath(), "server", "db", "etcd")
	// Stat rather than FileExist, which is false for a directory.
	if _, err := host.Stat(etcdDir); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s has no %s", ErrNoEmbeddedEtcd, host, etcdDir)
	} else if err != nil {
		return fmt.Errorf("looking for etcd on %s: %w", host, err)
	}
	return nil
}

// engineCommand is the engine binary as host has it, followed by args. The path is looked up
// rather than taken from BinaryPath, because an RPM install puts rke2 in /usr/bin and a tarball
// install in /usr/local/bin.
func (d *RancherCommon) engineCommand(host *cluster.Host, args string) (string, error) {
	bin, err := host.FS().LookPath(d.Binary)
	if err != nil {
		return "", fmt.Errorf("%s: no %s on the host: %w", host, d.Binary, err)
	}
	return bin + " " + args, nil
}

// SaveSnapshot runs the engine's own `etcd-snapshot save` on host.
func (d *RancherCommon) SaveSnapshot(ctx context.Context, host *cluster.Host, name string) (string, error) {
	if err := ValidateSnapshotName(name); err != nil {
		return "", err
	}
	if err := d.requireEmbeddedEtcd(host); err != nil {
		return "", err
	}
	command, err := d.engineCommand(host, "etcd-snapshot save --name "+name)
	if err != nil {
		return "", err
	}
	// The engine reports what it saved on stderr, so that is folded into the output.
	out, err := host.SudoExecOutputContext(ctx, command+" 2>&1")
	if err != nil {
		return out, fmt.Errorf("%s etcd-snapshot save: %w", d.Binary, err)
	}
	return out, nil
}

// ListSnapshots runs the engine's own `etcd-snapshot ls` on host.
func (d *RancherCommon) ListSnapshots(ctx context.Context, host *cluster.Host) (string, error) {
	if err := d.requireEmbeddedEtcd(host); err != nil {
		return "", err
	}
	command, err := d.engineCommand(host, "etcd-snapshot ls")
	if err != nil {
		return "", err
	}
	out, err := host.SudoExecOutputContext(ctx, command)
	if err != nil {
		return out, fmt.Errorf("%s etcd-snapshot ls: %w", d.Binary, err)
	}
	return out, nil
}

// CheckSnapshot refuses a server with no embedded etcd, and a snapshot file that is not on host.
func (d *RancherCommon) CheckSnapshot(ctx context.Context, host *cluster.Host, path string) error {
	if err := ValidateSnapshotPath(path); err != nil {
		return err
	}
	if err := d.requireEmbeddedEtcd(host); err != nil {
		return err
	}
	// Through sudo, because the engine's snapshot directory is readable by root alone.
	if err := host.SudoExecContext(ctx, "test -f "+path); err != nil {
		return fmt.Errorf("%w: %s has no %s", ErrNoSnapshotFile, host, path)
	}
	return nil
}

// RestoreSnapshot runs the engine's own cluster reset from the snapshot at path. The engine must
// already be stopped on every server. It leaves host's etcd as a one-member cluster and the engine
// stopped, which is how the engine itself leaves it; the engine keeps the old data beside the new.
func (d *RancherCommon) RestoreSnapshot(ctx context.Context, host *cluster.Host, path string) (string, error) {
	if err := ValidateSnapshotPath(path); err != nil {
		return "", err
	}
	if err := d.requireEmbeddedEtcd(host); err != nil {
		return "", err
	}
	command, err := d.engineCommand(host, "server --cluster-reset --cluster-reset-restore-path="+path)
	if err != nil {
		return "", err
	}
	// The engine reports the reset on stderr, so that is folded into the output.
	out, err := host.SudoExecOutputContext(ctx, command+" 2>&1")
	if err != nil {
		return out, fmt.Errorf("%s server --cluster-reset: %w", d.Binary, err)
	}
	return out, nil
}
