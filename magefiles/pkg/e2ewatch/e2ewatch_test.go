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
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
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
	require.Contains(t, poll().last(time.Now()), "ago: no output yet")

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

// TestPollSkipsWhatIsNotARun plants what a checked out branch could hold beside a real run.
func TestPollSkipsWhatIsNotARun(t *testing.T) {
	// The brackets are a pattern to filepath.Glob.
	checkout := filepath.Join(t.TempDir(), "fix[1]")
	dir := filepath.Join(checkout, LogDir)
	rec, err := NewRecorder(dir, "incus", "k3s", &bytes.Buffer{})
	require.NoError(t, err)
	defer rec.Close(false)
	require.NoError(t, os.Symlink("/nowhere", filepath.Join(dir, "run-dangling.jsonl")))
	require.NoError(t, os.Symlink("/dev/zero", filepath.Join(dir, "run-endless.jsonl")))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "run-directory.jsonl"), 0o755))
	require.NoError(t, syscall.Mkfifo(filepath.Join(dir, "run-pipe.jsonl"), 0o600))

	w := &watcher{checkouts: only(checkout, "/nowhere"), files: map[string]*tail{}}
	runs, err := w.poll(time.Now())
	require.NoError(t, err)
	require.Len(t, runs, 1)
	require.Equal(t, "incus", runs[0].Name)
}

func TestRecorderRefusesALinkOrABadName(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "precious")
	require.NoError(t, os.WriteFile(target, []byte("keep"), 0o600))
	require.NoError(t, os.Symlink(target, filepath.Join(dir, "run-incus.log")))
	_, err := NewRecorder(dir, "incus", "k3s", &bytes.Buffer{})
	require.Error(t, err)
	kept, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, "keep", string(kept))

	_, err = NewRecorder(dir, "incus-fix/foo", "k3s", &bytes.Buffer{})
	require.ErrorContains(t, err, "CARGOSHIP_E2E_ID")
}

func TestClean(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "clipboard sequence",
			input: "a\x1b]52;c;cm0=\x07b\n",
			want:  "a]52;c;cm0=b",
		},
		{
			name:  "one byte escape and text direction",
			input: "a\u009b31mb\u202ec",
			want:  "a31mbc",
		},
		{
			name:  "tab and other scripts",
			input: "\tна\tузле ✔",
			want:  "на узле ✔",
		},
		{
			name:  "long line",
			input: strings.Repeat("é", maxText+1),
			want:  strings.Repeat("é", maxText),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, clean(tt.input))
		})
	}
}

// TestWatchWaitsForALiveRun starts with a run that has ended, which is not the one being waited for.
func TestWatchWaitsForALiveRun(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, exec.Command("git", "init", "-q").Run())
	old, err := NewRecorder(LogDir, "old", "k3s", &bytes.Buffer{})
	require.NoError(t, err)
	old.Close(true)
	out, err := os.Create("out")
	require.NoError(t, err)
	defer out.Close() //nolint:errcheck // read back below

	done := make(chan error, 1)
	go func() { done <- Watch(t.Context(), "plain", out) }()
	select {
	case err := <-done:
		t.Fatalf("ended on the old run: %v", err)
	case <-time.After(pollInterval + pollInterval/2):
	}

	rec, err := NewRecorder(LogDir, "new", "k3s", &bytes.Buffer{})
	require.NoError(t, err)
	time.Sleep(pollInterval + pollInterval/2)
	rec.Close(false)
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * pollInterval):
		t.Fatal("did not end with the new run")
	}
	text, err := os.ReadFile("out")
	require.NoError(t, err)
	require.Contains(t, string(text), "k3s (new): finished")
	require.Equal(t, 1, strings.Count(string(text), "k3s (old)"))
}

// TestInterrupted stops a real go test, so a toolchain that words its ending differently fails here.
func TestInterrupted(t *testing.T) {
	const suite = `package fake

import (
	"os"
	"syscall"
	"testing"
	"time"
)

func TestClusterPhases(t *testing.T) {
	t.Run("apply", func(t *testing.T) {
		_ = syscall.Kill(os.Getpid(), syscall.%s)
		time.Sleep(time.Minute)
	})
}
`
	tests := []struct {
		signal string
		want   string
	}{
		{
			signal: "SIGINT",
			want:   "interrupted",
		},
		{
			signal: "SIGTERM",
			want:   "interrupted",
		},
		{
			signal: "SIGKILL",
			want:   "FAILED",
		},
	}
	for _, tt := range tests {
		t.Run(tt.signal, func(t *testing.T) {
			t.Parallel()
			src, checkout := t.TempDir(), t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(src, "go.mod"), []byte("module fake\n\ngo 1.27\n"), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(src, "fake_test.go"), fmt.Appendf(nil, suite, tt.signal), 0o600))
			rec, err := NewRecorder(filepath.Join(checkout, LogDir), "incus", "k3s", &bytes.Buffer{})
			require.NoError(t, err)
			cmd := exec.Command("go", "test", "-count=1", "-json", ".")
			cmd.Dir = src
			cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
			cmd.Stdout = rec
			require.Error(t, cmd.Run())
			rec.Close(true)

			w := &watcher{checkouts: only(checkout), files: map[string]*tail{}}
			runs, err := w.poll(time.Now())
			require.NoError(t, err)
			require.Len(t, runs, 1)
			require.Equal(t, tt.want, runs[0].Step())
		})
	}
}

// TestInterruptedOnlyAtTheEnd has a host log the words that go test ends an interrupted run with.
func TestInterruptedOnlyAtTheEnd(t *testing.T) {
	r := &Run{}
	r.apply([]byte(`{"Action":"output","Output":"signal: terminated\n"}`))
	require.False(t, r.interrupted())
	r.apply([]byte(`{"Action":"output","Output":"a step failed\n"}`))
	r.apply([]byte(`{"Action":"e2e-end","Failed":true}`))
	require.Equal(t, "FAILED", r.Step())
}

// TestLogHoldsNoNUL keeps the saved log searchable with grep.
func TestLogHoldsNoNUL(t *testing.T) {
	dir := t.TempDir()
	rec, err := NewRecorder(dir, "incus", "k3s", &bytes.Buffer{})
	require.NoError(t, err)
	_, err = rec.Write([]byte(`{"Action":"output","Output":"/usr/local/bin\u0000/opt\u0000\n"}` + "\n"))
	require.NoError(t, err)
	rec.Close(false)
	saved, err := os.ReadFile(filepath.Join(dir, "run-incus.log"))
	require.NoError(t, err)
	require.Equal(t, `/usr/local/bin\0/opt\0`+"\n", string(saved))
}

func only(dirs ...string) func() ([]string, error) {
	return func() ([]string, error) { return dirs, nil }
}
