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
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
)

// walksTest is the suite's one test whose subtests are the walks, and theirs the steps. The package's
// other tests are unit tests, which count only when they fail.
const walksTest = "TestClusterPhases/"

// Run is how far one recorded run has got.
type Run struct {
	// path is the recorded file, which tells apart runs that share a title.
	path string
	Name string
	// Worktree is the checkout that started the run, or empty for the one being watched from.
	Worktree string
	Distro   string
	Started  time.Time
	// Updated is when the run last wrote anything.
	Updated time.Time
	Passed  int
	Skipped int
	Failed  []string
	Last    string
	Ended   bool
	// EndFailed is the exit of go test, which also covers a build failure or a timeout.
	EndFailed bool

	running []string
	parents map[string]bool
}

// apply reads one line of a recorded run. A line that is not an event is ignored.
func (r *Run) apply(line []byte) {
	var e event
	if json.Unmarshal(line, &e) != nil {
		return
	}
	// The text comes from the hosts, and the file from any branch that is checked out.
	e.Test, e.Output, e.Distro = clean(e.Test), clean(e.Output), clean(e.Distro)
	if !e.Time.IsZero() {
		r.Updated = e.Time
	}
	switch e.Action {
	case actionRunStart:
		*r = Run{path: r.path, Name: r.Name, Worktree: r.Worktree, Distro: e.Distro, Started: e.Time, Updated: e.Time}
	case actionRunEnd:
		r.Ended, r.EndFailed = true, e.Failed
	case "run":
		r.running = append(r.running, e.Test)
		if i := strings.LastIndex(e.Test, "/"); i > 0 {
			if r.parents == nil {
				r.parents = map[string]bool{}
			}
			r.parents[e.Test[:i]] = true
		}
	case "output":
		// A frame is go test's own line, such as "=== RUN".
		if e.Output != "" && e.OutputType != "frame" {
			r.Last = e.Output
		}
	case "pass", "skip", "fail":
		if e.Test != "" {
			r.finish(e.Test, e.Action)
		}
	}
}

func (r *Run) finish(test, action string) {
	r.running = slices.DeleteFunc(r.running, func(t string) bool { return t == test })
	step := strings.HasPrefix(test, walksTest) && !r.parents[test]
	switch {
	case action == "pass" && step:
		r.Passed++
	case action == "skip" && step:
		r.Skipped++
	case action == "fail":
		// A parent fails with its child, so it counts only when it failed on its own, as in a teardown.
		if !slices.ContainsFunc(r.Failed, func(t string) bool { return strings.HasPrefix(t, test+"/") }) {
			r.Failed = append(r.Failed, test)
		}
	}
}

// Step is the walk and step running now, such as "upgrade > Test_66_UpgradeControllers".
func (r *Run) Step() string {
	switch {
	case r.interrupted():
		return "interrupted"
	case r.Ended && r.EndFailed:
		return "FAILED"
	case r.Ended:
		return "finished"
	case len(r.running) == 0:
		return "starting"
	}
	return stepName(r.running[len(r.running)-1])
}

// interrupted is whether somebody stopped the run, with Ctrl-C or kill. go test then ends with the signal's name.
// "signal: killed" is left out, since that is also how a run ends when memory runs out.
func (r *Run) interrupted() bool {
	return r.Ended && r.EndFailed && (r.Last == "signal: interrupt" || r.Last == "signal: terminated")
}

// key tells a run from every other, including an earlier one recorded to the same file.
func (r *Run) key() string {
	return r.path + r.Started.String()
}

func (r *Run) title() string {
	if r.Worktree != "" {
		return fmt.Sprintf("%s (%s, %s)", r.Distro, r.Worktree, r.Name)
	}
	return fmt.Sprintf("%s (%s)", r.Distro, r.Name)
}

func (r *Run) elapsed(now time.Time) string {
	if r.Ended {
		now = r.Updated
	}
	return fmt.Sprintf("%d min, started %s", int(now.Sub(r.Started).Minutes()), r.Started.Local().Format("15:04"))
}

func (r *Run) counts() string {
	return fmt.Sprintf("%d passed, %d skipped, %d failed", r.Passed, r.Skipped, len(r.Failed))
}

// last is the newest log line and its age, which is what tells a slow step from a killed run.
func (r *Run) last(now time.Time) string {
	if r.Ended {
		return r.Last
	}
	return fmt.Sprintf("%s ago: %s", now.Sub(r.Updated).Round(time.Second), cmp.Or(r.Last, "no output yet"))
}

// maxText is the longest text shown from a recorded run, in characters.
const maxText = 500

// clean drops what could drive a terminal, such as escape sequences and text direction marks, and
// cuts the text to maxText.
func clean(s string) string {
	s = strings.TrimSpace(strings.Map(func(c rune) rune {
		switch {
		case c == '\t':
			return ' '
		case unicode.IsControl(c) || unicode.Is(unicode.Cf, c):
			return -1
		}
		return c
	}, s))
	if runes := []rune(s); len(runes) > maxText {
		return string(runes[:maxText])
	}
	return s
}

func stepName(test string) string {
	return strings.ReplaceAll(strings.TrimPrefix(test, walksTest), "/", " > ")
}
