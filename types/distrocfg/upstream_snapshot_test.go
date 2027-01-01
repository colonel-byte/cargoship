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
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// snapshotValues nests settings where a package's values hold them.
func snapshotValues(settings map[string]any) map[string]any {
	return map[string]any{
		"cargoship": map[string]any{
			"etcd": map[string]any{"snapshot": settings},
		},
	}
}

func TestParseSnapshotSchedule(t *testing.T) {
	tests := []struct {
		name         string
		values       map[string]any
		want         SnapshotSchedule
		wantDeclared bool
		wantErr      bool
	}{
		{
			name:   "a package with no snapshot values",
			values: map[string]any{"other": true},
		},
		{
			name:   "off, with the rest left out",
			values: snapshotValues(map[string]any{"enabled": false}),
			want: SnapshotSchedule{
				Dir:       DefaultSnapshotDir,
				Schedule:  DefaultSnapshotSchedule,
				Retention: DefaultSnapshotRetention,
			},
			wantDeclared: true,
		},
		{
			name: "every setting, with the retention as JSON decodes it",
			values: snapshotValues(map[string]any{
				"enabled":   true,
				"dir":       "/srv/backup/etcd",
				"schedule":  "0 3 * * *",
				"retention": float64(7),
			}),
			want: SnapshotSchedule{
				Enabled:   true,
				Dir:       "/srv/backup/etcd",
				Schedule:  "0 3 * * *",
				Retention: 7,
			},
			wantDeclared: true,
		},
		{
			name: "off is not validated, so a bad value cannot block turning it off",
			values: snapshotValues(map[string]any{
				"enabled": false,
				"dir":     "relative",
			}),
			want: SnapshotSchedule{
				Dir:       "relative",
				Schedule:  DefaultSnapshotSchedule,
				Retention: DefaultSnapshotRetention,
			},
			wantDeclared: true,
		},
		{
			name: "a directory a shell would expand",
			values: snapshotValues(map[string]any{
				"enabled": true,
				"dir":     "/var/lib/$(id)",
			}),
			wantDeclared: true,
			wantErr:      true,
		},
		{
			name: "a schedule that adds a line to the unit",
			values: snapshotValues(map[string]any{
				"enabled":  true,
				"schedule": "0 0 * * *\nUnit=other.service",
			}),
			wantDeclared: true,
			wantErr:      true,
		},
		{
			name: "a retention that keeps nothing",
			values: snapshotValues(map[string]any{
				"enabled":   true,
				"retention": 0,
			}),
			wantDeclared: true,
			wantErr:      true,
		},
		{
			name:   "a misspelt key is skipped here, and warned about by UnknownCargoshipValues",
			values: snapshotValues(map[string]any{"enabeld": true}),
			want: SnapshotSchedule{
				Dir:       DefaultSnapshotDir,
				Schedule:  DefaultSnapshotSchedule,
				Retention: DefaultSnapshotRetention,
			},
			wantDeclared: true,
		},
		{
			name:         "a value of the wrong type",
			values:       snapshotValues(map[string]any{"enabled": "yes"}),
			wantDeclared: true,
			wantErr:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, declared, err := ParseSnapshotSchedule(tt.values)
			require.Equal(t, tt.wantDeclared, declared)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInvalidSnapshotSchedule)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

// TestUnknownCargoshipValues covers what an older binary says about a package built for a newer
// one: every level of the tree is named by its full path, and a known key is never listed.
func TestUnknownCargoshipValues(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]any
		want   []string
	}{
		{
			name:   "a package with nothing under the key",
			values: map[string]any{"other": map[string]any{"enabled": true}},
		},
		{
			name: "every key this version knows",
			values: snapshotValues(map[string]any{
				"enabled":   true,
				"dir":       "/srv/backup/etcd",
				"schedule":  "@daily",
				"retention": 7,
			}),
		},
		{
			name: "an unknown feature, named once and not by what it holds",
			values: map[string]any{
				"cargoship": map[string]any{
					"foo": map[string]any{"bar": true, "baz": 1},
				},
			},
			want: []string{".cargoship.foo"},
		},
		{
			name: "an unknown area of a known feature",
			values: map[string]any{
				"cargoship": map[string]any{
					"etcd": map[string]any{"defrag": map[string]any{"enabled": true}},
				},
			},
			want: []string{".cargoship.etcd.defrag"},
		},
		{
			name:   "an unknown setting, or a misspelt one, beside known ones",
			values: snapshotValues(map[string]any{"enabled": true, "compress": true, "enabeld": true}),
			want:   []string{".cargoship.etcd.snapshot.compress", ".cargoship.etcd.snapshot.enabeld"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, UnknownCargoshipValues(tt.values))
		})
	}
}

// TestSyncSnapshotSchedule covers which hosts are touched and what is written to them. A test
// host cannot run a command, so reaching ErrNotConnected is the start or the remove script running.
func TestSyncSnapshotSchedule(t *testing.T) {
	d := newTestUpstream()
	on := SnapshotSchedule{
		Enabled:   true,
		Dir:       "/srv/backup/etcd",
		Schedule:  "0 3 * * *",
		Retention: 7,
	}

	tests := []struct {
		name      string
		role      string
		schedule  SnapshotSchedule
		existing  map[string]bool
		wantFiles []string
		wantErr   error
	}{
		{
			name:     "a worker is given nothing",
			role:     cluster.RoleWorker,
			schedule: on,
		},
		{
			name: "a controller with snapshots off and nothing installed is left alone",
			role: cluster.RoleController,
		},
		{
			name:     "a controller with snapshots off and a timer installed has it removed",
			role:     cluster.RoleController,
			existing: map[string]bool{snapshotTimerUnit: true},
			wantErr:  cluster.ErrNotConnected,
		},
		{
			name:      "a controller with snapshots on gets all four files, then the timer is started",
			role:      cluster.RoleController,
			schedule:  on,
			wantFiles: []string{snapshotConfPath, snapshotServiceUnit, snapshotTimerUnit, SnapshotScriptPath},
			wantErr:   cluster.ErrNotConnected,
		},
		{
			name: "a schedule that fails validation writes nothing",
			role: cluster.RoleController,
			schedule: SnapshotSchedule{
				Enabled:   true,
				Dir:       "/var/lib/$(id)",
				Schedule:  DefaultSnapshotSchedule,
				Retention: 5,
			},
			wantErr: ErrInvalidSnapshotSchedule,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			existing := tt.existing
			if existing == nil {
				existing = map[string]bool{}
			}
			fake := &fakeHost{fileExist: existing}
			err := d.SyncSnapshotSchedule(context.Background(), fake.attach(&cluster.Host{Role: tt.role}), tt.schedule)
			if tt.wantErr == nil {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, tt.wantErr)
			}

			var got []string
			for path := range fake.files {
				got = append(got, path)
			}
			sort.Strings(got)
			sort.Strings(tt.wantFiles)
			require.Equal(t, tt.wantFiles, got)
			if len(tt.wantFiles) == 0 {
				return
			}
			require.Equal(t, "# Written by cargoship from the cluster's cargoship.etcd.snapshot values. Do not edit: the next apply rewrites it.\nsnapshot_dir='/srv/backup/etcd'\nretention=7\n", fake.files[snapshotConfPath])
			require.Contains(t, fake.files[snapshotTimerUnit], "\nOnCalendar=*-*-* 3:0:00\n", "the cron schedule is written in systemd's form")
			require.NotContains(t, fake.files[snapshotTimerUnit], "OnCalendar="+snapshotSchedulePlaceholder)
			require.Equal(t, snapshotScript, fake.files[SnapshotScriptPath], "the script is the same on every host")
		})
	}
}

// TestSnapshotFilesNameTheirPaths holds the embedded files to the Go constants. Each path is
// written out in a file so the file can be read on its own, which is two places to keep in step.
func TestSnapshotFilesNameTheirPaths(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
	}{
		{
			name:    "the script reads the settings file and runs the package's etcdctl",
			content: snapshotScript,
			want:    []string{"\n. " + snapshotConfPath + "\n", "/usr/local/bin/etcdctl"},
		},
		{
			name:    "the service runs the script",
			content: snapshotServiceContent,
			want:    []string{"\nExecStart=" + SnapshotScriptPath + "\n"},
		},
		{
			name:    "the timer leaves the schedule to be filled in, once",
			content: snapshotTimerContent,
			want:    []string{"\nOnCalendar=" + snapshotSchedulePlaceholder + "\n"},
		},
		{
			name:    "the start script names the timer",
			content: startSnapshotTimer,
			want:    []string{"systemctl enable " + snapshotTimer + "\n", "systemctl restart " + snapshotTimer + "\n"},
		},
		{
			name:    "the remove script deletes every file cargoship wrote",
			content: removeSnapshotTimer,
			want: []string{
				"systemctl disable --now " + snapshotTimer,
				"rm -f " + snapshotTimerUnit + "\n",
				"rm -f " + snapshotServiceUnit + "\n",
				"rm -f " + SnapshotScriptPath + "\n",
				"rm -f " + snapshotConfPath + "\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, want := range tt.want {
				require.Contains(t, tt.content, want)
			}
		})
	}
	require.Equal(t, 1, strings.Count(snapshotTimerContent, snapshotSchedulePlaceholder), "a second placeholder would be the one filled in")
	require.NotContains(t, removeSnapshotTimer, DefaultSnapshotDir, "a reset must keep the snapshots")
}

// runScript runs an embedded script with bin ahead of PATH, after moving its absolute paths under root.
func runScript(t *testing.T, script, root, bin string, args ...string) string {
	t.Helper()
	script = strings.NewReplacer(
		"/usr/local/bin/etcdctl", filepath.Join(bin, "etcdctl"),
		"/etc/kubernetes/manifests", root,
		"/etc/systemd/system", root,
		"/usr/local/bin", root,
		"/etc/cargoship", root,
	).Replace(script)
	cmd := exec.Command("sh", append([]string{"-c", script, "script"}, args...)...) //nolint:gosec // the script under test
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(out)
}

// writeStubs puts executable stand-ins for host commands in a new directory and returns it.
func writeStubs(t *testing.T, root string, stubs map[string]string) string {
	t.Helper()
	bin := filepath.Join(root, "bin")
	require.NoError(t, os.Mkdir(bin, 0o700))
	for name, body := range stubs {
		require.NoError(t, os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body), 0o700)) //nolint:gosec // test stubs that have to be executable
	}
	return bin
}

// TestSnapshotScript runs the script against a stub etcdctl, because the retention is the part
// that deletes files: it must keep the newest scheduled snapshots and every named one.
func TestSnapshotScript(t *testing.T) {
	root := t.TempDir()
	snapshots := filepath.Join(root, "snapshots")
	// etcdctl creates the file named by its last argument; date counts up, so that runs inside
	// one second still get names and modification times in the order they ran.
	bin := writeStubs(t, root, map[string]string{
		"etcdctl":  "for last; do :; done\nsleep 0.01\n: > \"$last\"\n",
		"date":     "count=$(cat " + root + "/count 2>/dev/null || echo 0)\necho $((count + 1)) > " + root + "/count\necho $((count + 1))\n",
		"hostname": "echo kc0\n",
	})
	conf := "snapshot_dir='" + snapshots + "'\nretention=2\n"
	require.NoError(t, os.WriteFile(filepath.Join(root, "etcd-snapshot.conf"), []byte(conf), 0o600))

	// With no etcd static pod there is nothing to save, and that is not a failure.
	runScript(t, snapshotScript, root, bin)
	require.NoDirExists(t, snapshots)
	require.Contains(t, runScript(t, snapshotScript, root, bin, "--list"), "no snapshots")

	require.NoError(t, os.WriteFile(filepath.Join(root, "etcd.yaml"), nil, 0o600))
	runScript(t, snapshotScript, root, bin)
	runScript(t, snapshotScript, root, bin, "pre-upgrade")
	runScript(t, snapshotScript, root, bin)
	runScript(t, snapshotScript, root, bin)
	runScript(t, snapshotScript, root, bin)

	entries, err := os.ReadDir(snapshots)
	require.NoError(t, err)
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	sort.Strings(got)
	want := []string{
		"etcd-snapshot-kc0-4.db",
		"etcd-snapshot-kc0-5.db",
		"pre-upgrade-kc0-2.db",
	}
	require.Equal(t, want, got)

	listing := runScript(t, snapshotScript, root, bin, "--list")
	for _, name := range want {
		require.Contains(t, listing, name)
	}

	info, err := os.Stat(snapshots)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}

// TestSnapshotTimerScripts runs the two scripts cargoship sends over SSH against a systemctl
// that records its arguments, and checks the remove script takes the files and leaves the snapshots.
func TestSnapshotTimerScripts(t *testing.T) {
	root := t.TempDir()
	calls := filepath.Join(root, "calls")
	// The disable fails, as it does on a host where the timer was never enabled.
	bin := writeStubs(t, root, map[string]string{
		"systemctl": "echo \"$@\" >> " + calls + "\n[ \"$1\" != disable ]\n",
	})
	installed := []string{snapshotTimer, snapshotService, "cargoship-etcd-snapshot", "etcd-snapshot.conf"}
	for _, name := range append(installed, "etcd-snapshot-kc0-1.db") {
		require.NoError(t, os.WriteFile(filepath.Join(root, name), nil, 0o600))
	}

	runScript(t, startSnapshotTimer, root, bin)
	runScript(t, removeSnapshotTimer, root, bin)

	got, err := os.ReadFile(calls)
	require.NoError(t, err)
	require.Equal(t, strings.Join([]string{
		"daemon-reload",
		"enable " + snapshotTimer,
		"restart " + snapshotTimer,
		"disable --now " + snapshotTimer,
		"daemon-reload",
		"",
	}, "\n"), string(got))

	for _, name := range installed {
		require.NoFileExists(t, filepath.Join(root, name))
	}
	require.FileExists(t, filepath.Join(root, "etcd-snapshot-kc0-1.db"))
}

// TestRefuseUnknownCargoshipValues is the strict reading: the same list, as an error that names
// every path, and nothing to say about a package this version knows all of.
func TestRefuseUnknownCargoshipValues(t *testing.T) {
	require.NoError(t, RefuseUnknownCargoshipValues(snapshotValues(map[string]any{"enabled": true})))
	require.NoError(t, RefuseUnknownCargoshipValues(nil))

	err := RefuseUnknownCargoshipValues(map[string]any{
		"cargoship": map[string]any{
			"foo":  map[string]any{"bar": true},
			"etcd": map[string]any{"snapshot": map[string]any{"compress": true}},
		},
	})
	require.ErrorIs(t, err, ErrUnknownCargoshipValues)
	require.ErrorContains(t, err, ".cargoship.etcd.snapshot.compress, .cargoship.foo")
}

// TestSnapshotScheduleValidateAgreesWithTheSchema keeps Validate no looser than the pattern the
// generated schema carries, which is the same string: what one refuses for its shape, so does the other.
func TestSnapshotScheduleValidateAgreesWithTheSchema(t *testing.T) {
	tests := []struct {
		name     string
		schedule string
		wantErr  bool
	}{
		{
			name:     "five fields",
			schedule: "0 8-18/2 * * 1,3",
		},
		{
			name:     "a shorthand",
			schedule: "@weekly",
		},
		{
			name:     "two spaces between fields, which the pattern refuses",
			schedule: "0  0 * * *",
			wantErr:  true,
		},
		{
			name:     "three digits, which the pattern refuses",
			schedule: "000 0 * * *",
			wantErr:  true,
		},
		{
			name:     "an hour out of range, which only the conversion can refuse",
			schedule: "0 24 * * *",
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SnapshotSchedule{Dir: DefaultSnapshotDir, Retention: 1, Schedule: tt.schedule}.Validate()
			if tt.wantErr {
				require.ErrorIs(t, err, ErrInvalidSnapshotSchedule)
				return
			}
			require.NoError(t, err)
		})
	}
	require.NoError(t, SnapshotSchedule{Dir: DefaultSnapshotDir, Retention: 1, Schedule: DefaultSnapshotSchedule}.Validate())
}
