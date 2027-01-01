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
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

func TestValidateSnapshotName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:  "letters digits and hyphens",
			input: "pre-upgrade-2",
		},
		{
			name:  "leading digit",
			input: "2026-backup",
		},
		{
			name:    "empty",
			input:   "",
			wantErr: true,
		},
		{
			name:    "the script's list flag",
			input:   "--list",
			wantErr: true,
		},
		{
			name:    "uppercase",
			input:   "Pre-upgrade",
			wantErr: true,
		},
		{
			name:    "shell expansion",
			input:   "a$(reboot)",
			wantErr: true,
		},
		{
			name:    "a second command",
			input:   "a;reboot",
			wantErr: true,
		},
		{
			name:    "a space",
			input:   "a b",
			wantErr: true,
		},
		{
			name:    "a path",
			input:   "../a",
			wantErr: true,
		},
		{
			name:    "a trailing newline",
			input:   "a\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSnapshotName(tt.input)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInvalidSnapshotName)
				return
			}
			require.NoError(t, err)
		})
	}
}

// TestK0sIsNotASnapshotter holds k0s out until it has a backup of its own, which is what makes
// the command refuse a k0s cluster.
func TestK0sIsNotASnapshotter(t *testing.T) {
	_, ok := any(newK0s()).(Snapshotter)
	require.False(t, ok)
}

func TestRancherSnapshots(t *testing.T) {
	ctx := context.Background()
	d := newTestRancher()

	// A k3s server on sqlite has no etcd directory, and must be refused before anything runs.
	sqlite, sqliteShell := &fakeHost{}, &fakeShell{}
	host := sqliteShell.connect(t, sqlite.attach(&cluster.Host{}))
	_, err := d.SaveSnapshot(ctx, host, "pre-upgrade")
	require.ErrorIs(t, err, ErrNoEmbeddedEtcd)
	_, err = d.ListSnapshots(ctx, host)
	require.ErrorIs(t, err, ErrNoEmbeddedEtcd)
	require.Empty(t, sqliteShell.ran)

	// The binary is where an RPM install puts it, which is not the path BinaryPath names.
	etcd := &fakeHost{
		lookPathResult: "/usr/bin/k3s",
		files: map[string]string{
			"/var/lib/rancher/k3s/server/db/etcd/member/snap/db": "",
		},
	}
	shell := &fakeShell{replies: map[string]string{"etcd-snapshot ls": "Name Location"}}
	host = shell.connect(t, etcd.attach(&cluster.Host{}))

	_, err = d.SaveSnapshot(ctx, host, "a;reboot")
	require.ErrorIs(t, err, ErrInvalidSnapshotName)
	require.Empty(t, shell.ran)

	_, err = d.SaveSnapshot(ctx, host, "pre-upgrade")
	require.NoError(t, err)
	require.Contains(t, shell.ran[0], "/usr/bin/k3s etcd-snapshot save --name pre-upgrade 2>&1")

	out, err := d.ListSnapshots(ctx, host)
	require.NoError(t, err)
	require.Equal(t, "Name Location", out)
	require.Contains(t, shell.ran[1], "/usr/bin/k3s etcd-snapshot ls")

	broken := &fakeShell{fail: "etcd-snapshot"}
	_, err = d.SaveSnapshot(ctx, broken.connect(t, etcd.attach(&cluster.Host{})), "pre-upgrade")
	require.ErrorContains(t, err, "k3s etcd-snapshot save")
}

func TestUpstreamSnapshots(t *testing.T) {
	ctx := context.Background()
	d := newTestUpstream()

	// A cluster that never turned snapshots on has no script, and is told where to turn them on.
	bare, bareShell := &fakeHost{}, &fakeShell{}
	host := bareShell.connect(t, bare.attach(&cluster.Host{}))
	_, err := d.SaveSnapshot(ctx, host, "pre-upgrade")
	require.ErrorIs(t, err, ErrNoSnapshotScript)
	require.ErrorContains(t, err, "cargoship.etcd.snapshot.enabled")
	require.ErrorContains(t, err, "https://colonel-byte.github.io/cargoship/guides/etcd-snapshots.html")
	_, err = d.ListSnapshots(ctx, host)
	require.ErrorIs(t, err, ErrNoSnapshotScript)
	require.Empty(t, bareShell.ran)

	installed := &fakeHost{fileExist: map[string]bool{SnapshotScriptPath: true}}
	shell := &fakeShell{replies: map[string]string{"--list": "snapshots in /var/lib/etcd-snapshots:"}}
	host = shell.connect(t, installed.attach(&cluster.Host{}))

	_, err = d.SaveSnapshot(ctx, host, "--list")
	require.ErrorIs(t, err, ErrInvalidSnapshotName)
	require.Empty(t, shell.ran)

	_, err = d.SaveSnapshot(ctx, host, "pre-upgrade")
	require.NoError(t, err)
	require.Contains(t, shell.ran[0], "/usr/local/bin/cargoship-etcd-snapshot pre-upgrade")

	out, err := d.ListSnapshots(ctx, host)
	require.NoError(t, err)
	require.Equal(t, "snapshots in /var/lib/etcd-snapshots:", out)
	require.Contains(t, shell.ran[1], "/usr/local/bin/cargoship-etcd-snapshot --list")
}

func TestValidateSnapshotPath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:  "an engine's snapshot",
			input: "/var/lib/rancher/k3s/server/db/snapshots/pre-upgrade-node1-1767225600",
		},
		{
			name:  "a script's snapshot",
			input: "/var/lib/etcd-snapshots/etcd-snapshot-node1-1767225600.db",
		},
		{
			name:    "empty",
			input:   "",
			wantErr: true,
		},
		{
			name:    "relative",
			input:   "snapshots/a.db",
			wantErr: true,
		},
		{
			name:    "shell expansion",
			input:   "/var/lib/$(reboot).db",
			wantErr: true,
		},
		{
			name:    "a second command",
			input:   "/var/lib/a.db;reboot",
			wantErr: true,
		},
		{
			name:    "a space",
			input:   "/var/lib/a b.db",
			wantErr: true,
		},
		{
			name:    "a trailing newline",
			input:   "/var/lib/a.db\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSnapshotPath(tt.input)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInvalidSnapshotPath)
				return
			}
			require.NoError(t, err)
		})
	}
}

// TestK0sIsNotARestorer holds k0s out of restore, which is what makes the command refuse it.
func TestK0sIsNotARestorer(t *testing.T) {
	_, ok := any(newK0s()).(Restorer)
	require.False(t, ok)
}

func TestRancherRestore(t *testing.T) {
	ctx := context.Background()
	d := newTestRancher()
	snapshot := "/var/lib/rancher/k3s/server/db/snapshots/pre-upgrade-node1-1767225600"

	// A k3s server on sqlite has no etcd to restore into, and must be refused before anything runs.
	sqlite, sqliteShell := &fakeHost{}, &fakeShell{}
	_, err := d.RestoreSnapshot(ctx, sqliteShell.connect(t, sqlite.attach(&cluster.Host{})), snapshot)
	require.ErrorIs(t, err, ErrNoEmbeddedEtcd)
	require.ErrorIs(t, d.CheckSnapshot(ctx, sqliteShell.connect(t, sqlite.attach(&cluster.Host{})), snapshot), ErrNoEmbeddedEtcd)
	require.Empty(t, sqliteShell.ran)

	etcd := &fakeHost{
		lookPathResult: "/usr/bin/k3s",
		files: map[string]string{
			"/var/lib/rancher/k3s/server/db/etcd/member/snap/db": "",
		},
	}
	shell := &fakeShell{replies: map[string]string{"--cluster-reset": "membership has been reset"}}
	host := shell.connect(t, etcd.attach(&cluster.Host{}))

	_, err = d.RestoreSnapshot(ctx, host, snapshot+";reboot")
	require.ErrorIs(t, err, ErrInvalidSnapshotPath)
	require.Empty(t, shell.ran)

	require.ErrorIs(t, d.CheckSnapshot(ctx, host, "a.db"), ErrInvalidSnapshotPath)
	require.Empty(t, shell.ran)
	require.NoError(t, d.CheckSnapshot(ctx, host, snapshot))
	require.Contains(t, shell.ran[0], "test -f "+snapshot)
	missing := &fakeShell{fail: "test -f"}
	require.ErrorIs(t, d.CheckSnapshot(ctx, missing.connect(t, etcd.attach(&cluster.Host{})), snapshot), ErrNoSnapshotFile)

	out, err := d.RestoreSnapshot(ctx, host, snapshot)
	require.NoError(t, err)
	require.Equal(t, "membership has been reset", out)
	require.Contains(t, shell.ran[1], "/usr/bin/k3s server --cluster-reset --cluster-reset-restore-path="+snapshot+" 2>&1")

	broken := &fakeShell{fail: "--cluster-reset"}
	_, err = d.RestoreSnapshot(ctx, broken.connect(t, etcd.attach(&cluster.Host{})), snapshot)
	require.ErrorContains(t, err, "k3s server --cluster-reset")
}
