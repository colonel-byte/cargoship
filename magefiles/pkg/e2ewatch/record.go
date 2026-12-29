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

// Package e2ewatch records a cluster e2e run as it happens, and shows how far each one has got.
package e2ewatch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"
)

// LogDir is where runs are recorded, beside the host journals the suite captures.
const LogDir = "e2e-logs"

// validName is what a run can be called, since it becomes a file name.
var validName = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// The recorder writes these two itself, around the events go test reports.
const (
	actionRunStart = "e2e-start"
	actionRunEnd   = "e2e-end"
)

// event is one line of a recorded run: what go test -json writes, plus Distro and Failed on the
// recorder's own lines.
type event struct {
	Time       time.Time
	Action     string
	Test       string `json:",omitempty"`
	Output     string `json:",omitempty"`
	OutputType string `json:",omitempty"`
	Distro     string `json:",omitempty"`
	Failed     bool   `json:",omitempty"`
}

// Recorder takes the output of go test -json. It prints the text to the screen, and saves the text
// to run-<name>.log and the events to run-<name>.jsonl.
type Recorder struct {
	screen io.Writer
	text   *os.File
	events *os.File
	buf    []byte
}

// NewRecorder starts recording a run. It replaces the last one of the same name once that has ended, and
// refuses to start while it is still going.
func NewRecorder(dir, name, distro string, screen io.Writer) (*Recorder, error) {
	if !validName.MatchString(name) {
		return nil, fmt.Errorf("run name %q can hold only letters, digits, dots, underscores and hyphens: check CARGOSHIP_E2E_ID", name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	base := filepath.Join(dir, "run-"+name)
	// Opened without truncating, because the file may be the log of a run still going.
	events, err := os.OpenFile(base+".jsonl", os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return nil, err
	}
	// The kernel drops the lock with the process, so a killed run does not hold the name.
	if err := syscall.Flock(int(events.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = events.Close() //nolint:errcheck // nothing was written to it
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("a run named %s is still going and writing %s.log: wait for it, or name this one with CARGOSHIP_E2E_ID", name, base)
		}
		return nil, fmt.Errorf("lock %s.jsonl: %w", base, err)
	}
	text, err := os.OpenFile(base+".log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC|syscall.O_NOFOLLOW, 0o644)
	if err == nil {
		err = events.Truncate(0)
	}
	if err != nil {
		_ = events.Close() //nolint:errcheck // nothing was written to it
		return nil, err
	}
	r := &Recorder{screen: screen, text: text, events: events}
	r.mark(event{Action: actionRunStart, Distro: distro})
	return r, nil
}

// Write implements io.Writer. It reports no error for the files: a full disk should cost the view
// rather than the run.
func (r *Recorder) Write(p []byte) (int, error) {
	r.buf = append(r.buf, p...)
	for {
		i := bytes.IndexByte(r.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		line := r.buf[:i+1]
		r.buf = r.buf[i+1:]
		if err := r.line(line); err != nil {
			return 0, err
		}
	}
}

func (r *Recorder) line(line []byte) error {
	var e event
	out := line
	if json.Unmarshal(line, &e) == nil && e.Action != "" {
		_, _ = r.events.Write(line) //nolint:errcheck // see Write
		out = []byte(e.Output)
	}
	// The suite logs the output of find -print0, and one NUL makes grep take the whole log for a binary.
	out = bytes.ReplaceAll(out, []byte{0}, []byte(`\0`))
	_, _ = r.text.Write(out) //nolint:errcheck // see Write
	_, err := r.screen.Write(out)
	return err
}

func (r *Recorder) mark(e event) {
	e.Time = time.Now()
	line, err := json.Marshal(e)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(r.events, "%s\n", line)
}

// Close records how the run ended. A run killed before this has no end, and shows as still going.
func (r *Recorder) Close(failed bool) {
	if len(r.buf) > 0 {
		_ = r.line(r.buf) //nolint:errcheck // the run is over
	}
	r.mark(event{Action: actionRunEnd, Failed: failed})
	_ = r.text.Close()   //nolint:errcheck // see Write
	_ = r.events.Close() //nolint:errcheck // see Write
}
