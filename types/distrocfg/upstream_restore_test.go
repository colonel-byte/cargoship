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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

func TestUpstreamRestore(t *testing.T) {
	ctx := context.Background()
	d := newTestUpstream()
	snapshot := "/var/lib/etcd-snapshots/pre-upgrade-kc0-1767225600.db"

	// A cluster that never turned snapshots on has no etcdutl, and is told where to turn them on.
	bare, bareShell := &fakeHost{}, &fakeShell{}
	err := d.CheckSnapshot(ctx, bareShell.connect(t, bare.attach(&cluster.Host{})), snapshot)
	require.ErrorIs(t, err, ErrNoEtcdutl)
	require.Empty(t, bareShell.ran)

	installed := &fakeHost{fileExist: map[string]bool{etcdutlPath: true}}
	shell := &fakeShell{replies: map[string]string{"snapshot_file=": "restored"}}
	host := shell.connect(t, installed.attach(&cluster.Host{}))

	require.ErrorIs(t, d.CheckSnapshot(ctx, host, "a.db;reboot"), ErrInvalidSnapshotPath)
	_, err = d.RestoreSnapshot(ctx, host, "/var/lib/a.db'; reboot; '")
	require.ErrorIs(t, err, ErrInvalidSnapshotPath)
	require.Empty(t, shell.ran)

	require.NoError(t, d.CheckSnapshot(ctx, host, snapshot))
	require.Contains(t, shell.ran[0], "/usr/local/bin/etcdutl snapshot status "+snapshot)
	unreadable := &fakeShell{fail: "snapshot status"}
	require.ErrorIs(t, d.CheckSnapshot(ctx, unreadable.connect(t, installed.attach(&cluster.Host{})), snapshot), ErrNoSnapshotFile)

	require.NoError(t, d.StopDatastore(ctx, host))
	require.Contains(t, shell.ran[1], "stopped_dir=/etc/kubernetes/cargoship-restore")

	out, err := d.RestoreSnapshot(ctx, host, snapshot)
	require.NoError(t, err)
	require.Equal(t, "restored", out)
	// The shell quotes the whole script once more, so the assignment's own quotes are not matched here.
	require.Contains(t, shell.ran[2], "snapshot_file=")
	require.Contains(t, shell.ran[2], snapshot)
	require.Contains(t, shell.ran[2], "etcdutl snapshot restore \"$snapshot_file\"")
}

// TestRestoreScriptsNameTheirPaths holds the two scripts to the paths the Go code and each other use.
func TestRestoreScriptsNameTheirPaths(t *testing.T) {
	for _, script := range []string{stopDatastore, restoreMember} {
		require.Contains(t, script, "\nmanifest_dir=/etc/kubernetes/manifests\n")
		require.Contains(t, script, "\nstopped_dir=/etc/kubernetes/cargoship-restore\n")
	}
	require.Contains(t, restoreMember, etcdutlPath+" snapshot restore \"$snapshot_file\"")
	require.NotContains(t, stopDatastore+restoreMember, "rm ", "a restore renames and never deletes")
}

// runRestoreScript runs one of the two scripts with its absolute paths moved under root and bin ahead of PATH.
func runRestoreScript(t *testing.T, script, root, bin string) (string, error) {
	t.Helper()
	script = strings.NewReplacer(
		"/etc/kubernetes/manifests", filepath.Join(root, "manifests"),
		"/etc/kubernetes/cargoship-restore", filepath.Join(root, "stopped"),
		etcdutlPath, filepath.Join(bin, "etcdutl"),
	).Replace(script)
	cmd := exec.Command("sh", "-c", script) //nolint:gosec // the script under test
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TestRestoreScripts runs both scripts against stand-ins for pgrep and etcdutl, because they are
// the part that moves a cluster's data: the old directory must survive and the manifests must return.
func TestRestoreScripts(t *testing.T) {
	root := t.TempDir()
	manifests := filepath.Join(root, "manifests")
	dataDir := filepath.Join(root, "etcd")
	calls := filepath.Join(root, "calls")
	require.NoError(t, os.Mkdir(manifests, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(dataDir, "member"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dataDir, "member", "old"), nil, 0o600))
	etcdManifest := "spec:\n  containers:\n  - command:\n    - etcd\n    - --data-dir=" + dataDir +
		"\n    - --initial-advertise-peer-urls=https://10.0.0.1:2380\n    - --initial-cluster=kc0=https://10.0.0.1:2380,kc1=https://10.0.0.2:2380\n    - --name=kc0\n"
	require.NoError(t, os.WriteFile(filepath.Join(manifests, "etcd.yaml"), []byte(etcdManifest), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(manifests, "kube-apiserver.yaml"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(manifests, "kube-scheduler.yaml"), nil, 0o600))

	// pgrep finds nothing, as on a host whose pods have stopped. etcdutl records its arguments
	// and creates the directory named after --data-dir.
	bin := writeStubs(t, root, map[string]string{
		"pgrep": "exit 1\n",
		"etcdutl": "if [ \"$3\" = --help ]; then echo '--bump-revision uint'; exit 0; fi\necho \"$@\" >> " + calls +
			"\nwhile [ \"$1\" != --data-dir ]; do shift; done\nmkdir \"$2\"\n",
		"date": "echo 100\n",
	})
	restore := "snapshot_file='/snapshots/a.db'\n" + restoreMember

	// Before the stop script has run, the restore refuses and touches nothing.
	out, err := runRestoreScript(t, restore, root, bin)
	require.Error(t, err, out)
	require.Contains(t, out, "etcd has not been stopped")
	require.FileExists(t, filepath.Join(dataDir, "member", "old"))

	out, err = runRestoreScript(t, stopDatastore, root, bin)
	require.NoError(t, err, out)
	require.NoFileExists(t, filepath.Join(manifests, "etcd.yaml"))
	require.NoFileExists(t, filepath.Join(manifests, "kube-apiserver.yaml"))
	require.FileExists(t, filepath.Join(manifests, "kube-scheduler.yaml"))
	// A second run, as after an interrupted restore, is not an error.
	out, err = runRestoreScript(t, stopDatastore, root, bin)
	require.NoError(t, err, out)

	out, err = runRestoreScript(t, restore, root, bin)
	require.NoError(t, err, out)
	require.FileExists(t, filepath.Join(dataDir+".before-restore-100", "member", "old"))
	require.DirExists(t, dataDir)
	require.FileExists(t, filepath.Join(manifests, "etcd.yaml"))
	require.FileExists(t, filepath.Join(manifests, "kube-apiserver.yaml"))

	got, err := os.ReadFile(calls)
	require.NoError(t, err)
	require.Equal(t, "snapshot restore /snapshots/a.db --name kc0 --initial-cluster kc0=https://10.0.0.1:2380"+
		" --initial-advertise-peer-urls https://10.0.0.1:2380 --data-dir "+dataDir+" --bump-revision 1000000000 --mark-compacted\n", string(got))

	// A process that never exits makes the stop script give up, and not carry on to a restore.
	stuck := writeStubs(t, t.TempDir(), map[string]string{
		"pgrep": "exit 0\n",
		"sleep": "exit 0\n",
	})
	out, err = runRestoreScript(t, stopDatastore, root, stuck)
	require.Error(t, err, out)
	require.Contains(t, out, "still running after 120 seconds")
}
