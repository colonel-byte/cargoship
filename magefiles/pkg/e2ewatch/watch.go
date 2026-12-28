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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/term"
)

const (
	pollInterval = time.Second
	// recent is how long after its last output a run is still worth showing.
	recent = time.Hour
)

// draw shows the runs as they are now.
type draw func(runs []*Run, now time.Time) error

// Watch shows the recorded runs of every worktree of this repository until all of them end or ctx is done. The view is tui, plain
// (a line per step, for a pipe or an agent), json or once; empty picks tui on a terminal, else plain. The json view is for a program to draw, and goes on after the runs end.
func Watch(ctx context.Context, view string, out *os.File) error {
	if view == "" {
		view = "plain"
		if term.IsTerminal(int(out.Fd())) {
			view = "tui"
		}
	}

	w := &watcher{checkouts: func() ([]string, error) { return worktrees(ctx) }, files: map[string]*tail{}}
	runs, err := w.poll(time.Now())
	if err != nil {
		return err
	}
	if len(runs) == 0 {
		none := fmt.Sprintf("no cluster e2e run has written to %s in any worktree in the last hour", LogDir)
		if view == "once" {
			return errors.New(none)
		}
		if view != "json" {
			if _, err := fmt.Fprintln(out, none+", waiting for one"); err != nil {
				return err
			}
		}
	}

	var show draw
	stop := func() {}
	switch view {
	case "once":
		_, err := fmt.Fprintln(out, render(runs, time.Now(), 0))
		return err
	case "plain":
		show = plainView(out)
	case "json":
		show = jsonView(out)
	case "tui":
		show, stop, err = tuiView(ctx, out)
	default:
		return fmt.Errorf("unknown view %q: use tui, plain, json or once", view)
	}
	if err != nil {
		return err
	}
	defer stop()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		if err := show(runs, time.Now()); err != nil {
			return err
		}
		if view != "json" && len(runs) > 0 && !slices.ContainsFunc(runs, func(r *Run) bool { return !r.Ended }) {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
		if runs, err = w.poll(time.Now()); err != nil {
			return err
		}
	}
}

// render is the runs as text, each line cut to width, or whole when width is 0.
func render(runs []*Run, now time.Time, width int) string {
	var lines []string
	for _, r := range runs {
		lines = append(lines,
			fmt.Sprintf("%s   %s   %s", r.title(), r.Step(), r.elapsed(now)),
			"      "+r.counts())
		for _, f := range r.Failed {
			lines = append(lines, "      failed: "+stepName(f))
		}
		lines = append(lines, "      last "+r.last(now))
	}
	for i, line := range lines {
		if runes := []rune(line); width > 0 && len(runes) > width {
			lines[i] = string(runes[:width-1]) + "…"
		}
	}
	return strings.Join(lines, "\n")
}

// plainView prints a line when a run moves to another step, or a count changes.
func plainView(out io.Writer) draw {
	seen := map[string]string{}
	return func(runs []*Run, now time.Time) error {
		for _, r := range runs {
			line := fmt.Sprintf("%s: %s, %s", r.title(), r.Step(), r.counts())
			if len(r.Failed) > 0 {
				line += ", last failure " + stepName(r.Failed[len(r.Failed)-1])
			}
			if seen[r.title()] == line {
				continue
			}
			seen[r.title()] = line
			if _, err := fmt.Fprintf(out, "%s, %s\n", line, r.elapsed(now)); err != nil {
				return err
			}
		}
		return nil
	}
}

// jsonRun is a run as the json view writes it, worded as the other views show it.
type jsonRun struct {
	Title   string   `json:"title"`
	Step    string   `json:"step"`
	Elapsed string   `json:"elapsed"`
	Passed  int      `json:"passed"`
	Skipped int      `json:"skipped"`
	Failed  []string `json:"failed"`
	Last    string   `json:"last"`
	Ended   bool     `json:"ended"`
	OK      bool     `json:"ok"`
}

// jsonView writes every run as one array on a line, changed or not, so that a watcher whose reader
// is gone finds out at the next write.
func jsonView(out io.Writer) draw {
	enc := json.NewEncoder(out)
	return func(runs []*Run, now time.Time) error {
		all := []jsonRun{}
		for _, r := range runs {
			failed := []string{}
			for _, f := range r.Failed {
				failed = append(failed, stepName(f))
			}
			all = append(all, jsonRun{
				Title:   r.title(),
				Step:    r.Step(),
				Elapsed: r.elapsed(now),
				Passed:  r.Passed,
				Skipped: r.Skipped,
				Failed:  failed,
				Last:    r.last(now),
				Ended:   r.Ended,
				OK:      r.Ended && !r.EndFailed,
			})
		}
		return enc.Encode(all)
	}
}

// tail is a recorded run and how much of its file has been read.
type tail struct {
	run    *Run
	offset int64
}

type watcher struct {
	// checkouts lists the directories to look in, the one being watched from first.
	checkouts func() ([]string, error)
	files     map[string]*tail
}

// worktrees is every checkout of this repository, with the current one first.
func worktrees(ctx context.Context) ([]string, error) {
	here, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	out, err := exec.CommandContext(ctx, "git", "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil, fmt.Errorf("list the worktrees: %w", err)
	}
	dirs := []string{here}
	for line := range strings.Lines(string(out)) {
		if dir, ok := strings.CutPrefix(strings.TrimSpace(line), "worktree "); ok && dir != here {
			dirs = append(dirs, dir)
		}
	}
	return dirs, nil
}

// poll reads what the runs wrote since the last call. A run once shown stays, however old it gets.
func (w *watcher) poll(now time.Time) ([]*Run, error) {
	checkouts, err := w.checkouts()
	if err != nil {
		return nil, err
	}
	var runs []*Run
	for i, checkout := range checkouts {
		worktree := ""
		if i > 0 {
			worktree = filepath.Base(checkout)
		}
		found, err := w.pollCheckout(checkout, worktree, now)
		if err != nil {
			return nil, err
		}
		runs = append(runs, found...)
	}
	return runs, nil
}

func (w *watcher) pollCheckout(checkout, worktree string, now time.Time) ([]*Run, error) {
	paths, err := filepath.Glob(filepath.Join(checkout, LogDir, "run-*.jsonl"))
	if err != nil {
		return nil, err
	}
	var runs []*Run
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		t := w.files[path]
		if t == nil && now.Sub(info.ModTime()) > recent {
			continue
		}
		// A shorter file is a new run of the same name.
		if t == nil || info.Size() < t.offset {
			name := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "run-"), ".jsonl")
			t = &tail{run: &Run{Name: name, Worktree: worktree}}
			w.files[path] = t
		}
		if err := t.read(path); err != nil {
			return nil, err
		}
		if !t.run.Started.IsZero() {
			runs = append(runs, t.run)
		}
	}
	return runs, nil
}

func (t *tail) read(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck // read only
	if _, err := f.Seek(t.offset, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	// The last line may be half written, so it waits for the next poll.
	data = data[:bytes.LastIndexByte(data, '\n')+1]
	t.offset += int64(len(data))
	for line := range bytes.Lines(data) {
		t.run.apply(line)
	}
	return nil
}
