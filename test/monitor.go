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

package test

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	rig "github.com/k0sproject/rig/v2"
)

// grepSkew widens every Grep window on both ends. The window's endpoints are read from this
// machine's clock and the captured timestamps are stamped by the guest, and nothing
// synchronizes the two; a window-grep tolerates the slack, anything needing event ordering
// across hosts should not be built on Grep.
const grepSkew = 30 * time.Second

// followAgainAfter is how long a stream that ended waits before it is started again.
const followAgainAfter = 5 * time.Second

// journalFollow is the stream every watched source produces: followed journal lines with a
// guest-stamped short-iso timestamp leading each line, which is what Grep parses.
const journalFollow = "journalctl -f -o short-iso"

// Monitor streams logs from fleet hosts into files under Dir, one file per watched source,
// for the lifetime of a test run. It exists to catch transient host-side events - a CNI
// settling after a sysctl apply, a service flapping during a join - that leave no trace in a
// phase's own output, so a failed or suspicious run has evidence to read after teardown.
type Monitor struct {
	// Dir is where the capture files land, as <name>.<suffix>.log.
	Dir string

	// followAgain overrides followAgainAfter, for tests.
	followAgain time.Duration

	mu      sync.Mutex
	streams []*stream
}

// stream is one followed source: the file it writes and the handle that stops it.
type stream struct {
	file *os.File
	stop func()
	done chan struct{}
}

// StartMonitor creates dir and returns a Monitor writing into it. Streams are added with
// WatchHost and WatchCmd and run until Stop.
func StartMonitor(dir string) (*Monitor, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("creating monitor dir %s: %w", dir, err)
	}
	return &Monitor{Dir: dir}, nil
}

// WatchHost follows the host's journal over SSH into <dir>/<name>.journal.log.
//
// It opens its own rig client from the host's connection config rather than sharing the
// host's: phases disconnect and reconnect the suite's connection deliberately (the
// prepare-hosts environment update), and a stream riding it would die there by design.
//
// A stream that dies is started again: the walks reboot nodes on purpose, and a capture that
// ended at the first reboot has nothing to say about a failure after it.
func (m *Monitor) WatchHost(ctx context.Context, name string, h *apicluster.Host) error {
	f, err := m.createFile(name, "journal")
	if err != nil {
		return err
	}
	return m.follow(f, func() (func() error, func(), error) {
		client, err := rig.NewClient(rig.WithConnectionFactory(&h.ConnectionConfig))
		if err != nil {
			return nil, nil, fmt.Errorf("monitor client for %s: %w", name, err)
		}
		if err := client.Connect(ctx); err != nil {
			return nil, nil, fmt.Errorf("monitor connect to %s: %w", name, err)
		}
		waiter, err := client.StartProcess(ctx, journalFollow, nil, f, f)
		if err != nil {
			client.Disconnect()
			return nil, nil, fmt.Errorf("monitor journal stream on %s: %w", name, err)
		}
		return waiter.Wait, client.Disconnect, nil
	})
}

// WatchCmd streams the stdout and stderr of the command newCmd returns into
// <dir>/<name>.<suffix>.log. The command should follow its source until killed - Stop kills
// it. Used for out-of-band channels like `incus exec <vm> -- journalctl -f`, which reach the
// guest without touching its network.
//
// newCmd is called again each time the command exits, since a command cannot be run twice,
// so that the stream comes back after the node it follows reboots.
func (m *Monitor) WatchCmd(name, suffix string, newCmd func() *exec.Cmd) error {
	f, err := m.createFile(name, suffix)
	if err != nil {
		return err
	}
	return m.follow(f, func() (func() error, func(), error) {
		cmd := newCmd()
		cmd.Stdout = f
		cmd.Stderr = f
		if err := cmd.Start(); err != nil {
			return nil, nil, fmt.Errorf("monitor command for %s.%s: %w", name, suffix, err)
		}
		// Killing an already-exited process returns an error that means the stream is
		// already stopped, which is the goal.
		return cmd.Wait, func() { _ = cmd.Process.Kill() }, nil //nolint:errcheck
	})
}

// follow starts a stream into f and keeps it going until Stop: each time the stream ends it
// is marked in the file and started again, quietly retrying while the host is down.
//
// start returns the running stream's wait and stop. A first start that fails is returned,
// so a host that cannot be watched at all is reported once rather than retried forever.
func (m *Monitor) follow(f *os.File, start func() (wait func() error, stop func(), err error)) error {
	wait, stop, err := start()
	if err != nil {
		f.Close() //nolint:errcheck // nothing was written to it
		return err
	}
	again := cmp.Or(m.followAgain, followAgainAfter)

	var mu sync.Mutex // guards stop, which is replaced each time the stream is started again
	quit := make(chan struct{})
	s := &stream{
		file: f,
		done: make(chan struct{}),
		stop: func() {
			close(quit)
			mu.Lock()
			defer mu.Unlock()
			stop()
		},
	}
	go func() {
		defer close(s.done)
		for {
			fmt.Fprintf(f, "-- stream ended: %v --\n", wait())
			for restarted := false; !restarted; {
				select {
				case <-quit:
					return
				case <-time.After(again):
				}
				nextWait, nextStop, err := start()
				if err != nil {
					continue
				}
				mu.Lock()
				wait, stop = nextWait, nextStop
				mu.Unlock()
				restarted = true
			}
			select {
			case <-quit:
				// Stop ran while this stream was starting, and stopped the one before it.
				stop()
				return
			default:
			}
			fmt.Fprintln(f, "-- stream resumed --")
		}
	}()
	m.add(s)
	return nil
}

// Stop ends every stream and closes its file. Streams that do not end within a few seconds
// of being told to are abandoned rather than waited on forever.
func (m *Monitor) Stop() {
	m.mu.Lock()
	streams := m.streams
	m.streams = nil
	m.mu.Unlock()

	for _, s := range streams {
		s.stop()
	}
	deadline := time.After(5 * time.Second)
	for _, s := range streams {
		select {
		case <-s.done:
		case <-deadline:
		}
		s.file.Close() //nolint:errcheck // captures are best-effort evidence; a close error loses nothing a failure needs
	}
}

// Grep returns the lines from name's capture files whose timestamp falls inside
// [since-grepSkew, until+grepSkew] and match pattern. A line without a leading short-iso
// timestamp (journal continuation lines, stream markers) inherits the previous line's, so a
// multi-line message is windowed as one event.
func (m *Monitor) Grep(name string, since, until time.Time, pattern *regexp.Regexp) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(m.Dir, name+".*.log"))
	if err != nil {
		return nil, fmt.Errorf("globbing captures for %s: %w", name, err)
	}

	lo, hi := since.Add(-grepSkew), until.Add(grepSkew)
	var matches []string
	for _, path := range files {
		lines, err := grepFile(path, lo, hi, pattern)
		if err != nil {
			return nil, err
		}
		matches = append(matches, lines...)
	}
	return matches, nil
}

// grepFile scans one capture file for pattern inside the [lo, hi] window.
func grepFile(path string, lo, hi time.Time, pattern *regexp.Regexp) (_ []string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening capture %s: %w", path, err)
	}
	defer f.Close() //nolint:errcheck // read-only

	var matches []string
	var current time.Time
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if ts, ok := leadingTimestamp(line); ok {
			current = ts
		}
		// A zero current means no timestamp has been seen yet; those lines have no
		// place in time and never match a window.
		if current.IsZero() || current.Before(lo) || current.After(hi) {
			continue
		}
		if pattern.MatchString(line) {
			matches = append(matches, filepath.Base(path)+": "+line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading capture %s: %w", path, err)
	}
	return matches, nil
}

// leadingTimestamp parses the short-iso timestamp journalctl leads each line with.
func leadingTimestamp(line string) (time.Time, bool) {
	field, _, ok := strings.Cut(line, " ")
	if !ok {
		return time.Time{}, false
	}
	ts, err := time.Parse("2006-01-02T15:04:05-0700", field)
	if err != nil {
		return time.Time{}, false
	}
	return ts, true
}

// createFile opens <dir>/<name>.<suffix>.log for a stream to append into.
func (m *Monitor) createFile(name, suffix string) (*os.File, error) {
	path := filepath.Join(m.Dir, fmt.Sprintf("%s.%s.log", name, suffix))
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("creating capture file %s: %w", path, err)
	}
	return f, nil
}

// add registers a running stream for Stop.
func (m *Monitor) add(s *stream) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.streams = append(m.streams, s)
}
