// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package e2ewatch

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakeSuite has the shape of the cluster suite. The teardown fails on its own, without a failed step.
const fakeSuite = `package fake

import (
	"fmt"
	"testing"
)

func TestUnit(t *testing.T) {}

func TestClusterPhases(t *testing.T) {
	t.Run("apply", func(t *testing.T) {
		t.Run("Test_01", func(t *testing.T) { fmt.Println("one") })
		t.Run("Test_02", func(t *testing.T) { t.Skip("no SELinux here") })
		t.Run("Test_03", func(t *testing.T) { t.Error("broken") })
	})
	t.Run("reset", func(t *testing.T) {
		t.Run("Test_01", func(t *testing.T) {})
		t.Error("teardown")
	})
}
`

// TestRecordAndRead records a real go test -json, so a toolchain that changes its output fails here.
func TestRecordAndRead(t *testing.T) {
	src, checkout := t.TempDir(), t.TempDir()
	dir := filepath.Join(checkout, LogDir)
	require.NoError(t, os.WriteFile(filepath.Join(src, "go.mod"), []byte("module fake\n\ngo 1.27\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(src, "fake_test.go"), []byte(fakeSuite), 0o600))

	var screen bytes.Buffer
	rec, err := NewRecorder(dir, "incus-jump", "k3s", &screen)
	require.NoError(t, err)
	cmd := exec.Command("go", "test", "-count=1", "-json", ".")
	cmd.Dir = src
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	cmd.Stdout = rec
	require.Error(t, cmd.Run())
	rec.Close(true)

	require.Contains(t, screen.String(), "--- SKIP: TestClusterPhases/apply/Test_02")
	require.NotContains(t, screen.String(), `"Action"`)
	saved, err := os.ReadFile(filepath.Join(dir, "run-incus-jump.log"))
	require.NoError(t, err)
	require.Equal(t, screen.String(), string(saved))

	w := &watcher{checkouts: only(checkout), files: map[string]*tail{}}
	runs, err := w.poll(time.Now())
	require.NoError(t, err)
	require.Len(t, runs, 1)
	got := runs[0]
	require.Equal(t, "k3s (incus-jump)", got.title())
	require.Equal(t, 2, got.Passed)
	require.Equal(t, 1, got.Skipped)
	require.Equal(t, []string{"TestClusterPhases/apply/Test_03", "TestClusterPhases/reset"}, got.Failed)
	require.Equal(t, "FAILED", got.Step())

	var out bytes.Buffer
	require.NoError(t, jsonView(&out)(runs, time.Now()))
	require.Contains(t, out.String(), `"title":"k3s (incus-jump)","step":"FAILED"`)
	require.Contains(t, out.String(), `"passed":2,"skipped":1,"failed":["apply \u003e Test_03","reset"]`)
	require.Contains(t, out.String(), `"ended":true,"ok":false`)
}

// TestPollFollowsARun reads a run while it is written, then a second one that takes over its file.
func TestPollFollowsARun(t *testing.T) {
	checkout := t.TempDir()
	dir := filepath.Join(checkout, LogDir)
	w := &watcher{checkouts: only(checkout), files: map[string]*tail{}}
	poll := func() *Run {
		t.Helper()
		runs, err := w.poll(time.Now())
		require.NoError(t, err)
		require.Len(t, runs, 1)
		return runs[0]
	}

	rec, err := NewRecorder(dir, "incus", "rke2", &bytes.Buffer{})
	require.NoError(t, err)
	require.Equal(t, "starting", poll().Step())

	write := func(s string) {
		t.Helper()
		_, err := rec.Write([]byte(s))
		require.NoError(t, err)
	}
	write(`{"Action":"run","Test":"TestClusterPhases/upgrade/Test_66"}` + "\n" + `{"Action":"output","Out`)
	require.Equal(t, "upgrade > Test_66", poll().Step())
	write(`put":"waiting\n"}` + "\n")
	require.Equal(t, "waiting", poll().Last)
	write(strings.Repeat(`{"Action":"output","Output":"x\n"}`+"\n", 5))
	poll()

	_, err = NewRecorder(dir, "incus", "k3s", &bytes.Buffer{})
	require.ErrorContains(t, err, "still going")
	require.Equal(t, "x", poll().Last, "the refused run has to leave the log alone")

	rec.Close(false)
	rec, err = NewRecorder(dir, "incus", "k3s", &bytes.Buffer{})
	require.NoError(t, err)
	defer rec.Close(false)
	got := poll()
	require.Equal(t, "k3s", got.Distro)
	require.Empty(t, got.Last)
}

// TestPollReadsEveryCheckout has the same run name in two worktrees.
func TestPollReadsEveryCheckout(t *testing.T) {
	here, other := t.TempDir(), filepath.Join(t.TempDir(), "timeout-upgrade")
	for _, checkout := range []string{here, other} {
		rec, err := NewRecorder(filepath.Join(checkout, LogDir), "incus", "k3s", &bytes.Buffer{})
		require.NoError(t, err)
		defer rec.Close(false)
	}

	w := &watcher{checkouts: only(here, other, t.TempDir()), files: map[string]*tail{}}
	runs, err := w.poll(time.Now())
	require.NoError(t, err)
	require.Len(t, runs, 2)
	require.Equal(t, "k3s (incus)", runs[0].title())
	require.Equal(t, "k3s (timeout-upgrade, incus)", runs[1].title())
}

func only(dirs ...string) func() ([]string, error) {
	return func() ([]string, error) { return dirs, nil }
}
