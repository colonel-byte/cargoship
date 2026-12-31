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

package examples

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/pkg/helmvalues"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// etcdSnapshotDir is the hand-written directory the upstream flavors stage their snapshot files from.
const etcdSnapshotDir = "example/etcd-snapshot"

// renderEtcdSnapshotFile renders one of those files the way cargoship does before uploading it.
func renderEtcdSnapshotFile(t *testing.T, name string, snapshot map[string]any) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot, etcdSnapshotDir, name))
	require.NoError(t, err)
	out, err := helmvalues.RenderTemplate(string(raw), map[string]any{"Values": map[string]any{"etcdSnapshot": snapshot}})
	require.NoError(t, err)
	return out
}

// TestEtcdSnapshotTimerIsGatedOnEnabled holds the timer to what cargoship keys on: a [Timer]
// section when snapshots are on, and none when they are off.
func TestEtcdSnapshotTimerIsGatedOnEnabled(t *testing.T) {
	on := renderEtcdSnapshotFile(t, "cargoship-etcd-snapshot.timer", map[string]any{
		"enabled":  true,
		"schedule": "*-*-* 03:00:00",
	})
	require.Contains(t, on, "\n[Timer]\n")
	require.Contains(t, on, "OnCalendar=*-*-* 03:00:00\n")

	off := renderEtcdSnapshotFile(t, "cargoship-etcd-snapshot.timer", map[string]any{"enabled": false})
	require.NotContains(t, off, "\n[Timer]")
}

// TestEtcdSnapshotScript runs the script against a stub etcdctl, because the retention is the
// part that deletes files: it must keep the newest scheduled snapshots and every named one.
func TestEtcdSnapshotScript(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	snapshots := filepath.Join(root, "snapshots")
	manifest := filepath.Join(root, "etcd.yaml")
	require.NoError(t, os.Mkdir(bin, 0o700))

	// etcdctl creates the file named by its last argument; date counts up, so that runs inside
	// one second still get names and modification times in the order they ran.
	stubs := map[string]string{
		"etcdctl":  "#!/bin/sh\nfor last; do :; done\nsleep 0.01\n: > \"$last\"\n",
		"date":     "#!/bin/sh\ncount=$(cat " + root + "/count 2>/dev/null || echo 0)\necho $((count + 1)) > " + root + "/count\necho $((count + 1))\n",
		"hostname": "#!/bin/sh\necho kc0\n",
	}
	for name, body := range stubs {
		require.NoError(t, os.WriteFile(filepath.Join(bin, name), []byte(body), 0o700)) //nolint:gosec // test stubs that have to be executable
	}

	script := renderEtcdSnapshotFile(t, "cargoship-etcd-snapshot.sh", map[string]any{
		"dir":       snapshots,
		"retention": 2,
	})
	script = strings.NewReplacer(
		"/usr/local/bin/etcdctl", filepath.Join(bin, "etcdctl"),
		"/etc/kubernetes/manifests/etcd.yaml", manifest,
	).Replace(script)

	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("sh", append([]string{"-c", script, "cargoship-etcd-snapshot"}, args...)...) //nolint:gosec // the script under test
		cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	// With no etcd static pod there is nothing to save, and that is not a failure.
	run()
	require.NoDirExists(t, snapshots)

	require.NoError(t, os.WriteFile(manifest, nil, 0o600))
	run()
	run("pre-upgrade")
	run()
	run()
	run()

	entries, err := os.ReadDir(snapshots)
	require.NoError(t, err)
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	sort.Strings(got)
	require.Equal(t, []string{
		"etcd-snapshot-kc0-4.db",
		"etcd-snapshot-kc0-5.db",
		"pre-upgrade-kc0-2.db",
	}, got)

	info, err := os.Stat(snapshots)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}

// TestUpstreamValuesMatchTheirSchema is TestValuesTemplatesMatchTheirSchemas for the upstream
// flavors, which are rendered from their own data and so are not in exampleDistros.
func TestUpstreamValuesMatchTheirSchema(t *testing.T) {
	data := map[string]any{"CNI": map[string]any{"Name": "canal"}}

	var schema helmvalues.Schema
	values := map[string]any{}
	for _, path := range upstreamValues {
		rendered := renderValuesTemplate(t, filepath.Join(repoRoot, path), data)
		if strings.HasSuffix(path, ".json.tmpl") {
			s, err := helmvalues.ParseSchema(filepath.Base(path), []byte(rendered))
			require.NoError(t, err, "schema %s does not parse", path)
			schema = s
			continue
		}
		require.NoError(t, yaml.Unmarshal([]byte(rendered), &values), "values %s do not parse", path)
	}
	require.NoError(t, schema.Validate(values), "rendered values do not satisfy the rendered schema")

	// The directory is written into a shell script that runs as root, so the schema is what
	// keeps a quote or an expansion out of it.
	for _, dir := range []string{"relative/path", "/var/lib/$(id)", `/var/lib/a"b`, "/var/lib/a b"} {
		err := schema.Validate(map[string]any{"etcdSnapshot": map[string]any{"dir": dir}})
		require.Error(t, err, "the schema accepted %q", dir)
	}
}

func TestUpstreamEtcdRelease(t *testing.T) {
	tests := []struct {
		name     string
		imageTag string
		want     string
	}{
		{
			name:     "first build of a release",
			imageTag: "3.6.6-0",
			want:     "v3.6.6",
		},
		{
			name:     "tag with no build suffix",
			imageTag: "3.7.0",
			want:     "v3.7.0",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, upstreamEtcdRelease(tt.imageTag))
		})
	}
}
