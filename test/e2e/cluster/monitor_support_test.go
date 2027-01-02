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

package cluster

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/test"
	"github.com/colonel-byte/cargoship/test/incus"
)

// keepHostLogsEnvVar keeps the host log captures after a run that passed. A failed run keeps
// them regardless, because they are the evidence the failure left behind; a passing run
// removes them by default so local runs do not accumulate capture directories.
const keepHostLogsEnvVar = "CARGOSHIP_E2E_KEEP_HOST_LOGS"

// keepHostLogs reports whether a passing run was asked to keep its captures anyway.
func keepHostLogs() bool {
	on, err := strconv.ParseBool(os.Getenv(keepHostLogsEnvVar))
	return err == nil && on
}

var (
	// hostMonitor streams each provisioned host's journal into e2e-logs/<ts>/ for the whole
	// run, so a transient host-side event -- a CNI settling after a sysctl apply, a service
	// flapping during a join -- leaves evidence a phase's own output does not carry.
	hostMonitor *test.Monitor //nolint:gochecknoglobals

	// watchedHosts remembers which hosts already have a stream, because provision runs again
	// for the join walk with the join host added and the others unchanged.
	watchedHosts = map[string]bool{} //nolint:gochecknoglobals
)

// monitorName is the capture-file name for a host: the inventory hostname where there is
// one, the connection's address otherwise (an external inventory may leave Hostname unset).
func monitorName(h *apicluster.Host) string {
	if h.Hostname != "" {
		return h.Hostname
	}
	return h.String()
}

// ensureHostMonitor returns the run's monitor, creating it on first use. A nil return means
// monitoring is off for the run (the directory could not be created), which every caller
// treats as evidence unavailable rather than a failure.
func ensureHostMonitor() (*test.Monitor, error) {
	if hostMonitor == nil {
		dir := filepath.Join(rootDir, "e2e-logs", withRunID(strconv.FormatInt(time.Now().Unix(), 10)))
		m, err := test.StartMonitor(dir)
		if err != nil {
			return nil, err
		}
		hostMonitor = m
	}
	return hostMonitor, nil
}

// watchHosts starts a journal stream for every host in the inventory that does not have one
// yet. Monitoring is evidence, not a capability under test, so a host that cannot be watched
// is logged and skipped rather than failing the run.
func watchHosts(t *testing.T, inv apicluster.Cluster) {
	t.Helper()

	if _, err := ensureHostMonitor(); err != nil {
		t.Logf("host monitoring disabled: %v", err)
		return
	}

	for _, h := range inv.Spec.Hosts {
		name := monitorName(h)
		if watchedHosts[name] {
			continue
		}
		if err := hostMonitor.WatchHost(context.Background(), name, h); err != nil {
			t.Logf("not watching %s: %v", name, err)
			continue
		}
		watchedHosts[name] = true
	}
}

// cniSignature matches journal lines that look like the pod network reacting to a host
// change: CNI components logging, conntrack churn, kernel link events. It is deliberately
// broad -- the lines it finds are reported, not asserted on.
var cniSignature = regexp.MustCompile( //nolint:gochecknoglobals
	`(?i)flannel|cni|kube-proxy|conntrack|vxlan|no route to host|connection (refused|reset)|NetworkNotReady|link.*(down|up)|carrier`)

// logCNIEvidence reports what the pod network logged inside a time window.
//
// It exists for the known issue where applying sysctls (sysctl --system in phase 20) drops
// CNI traffic until the network settles. The drop is environment-dependent, so its presence
// and its absence are both normal -- which is why this logs matches rather than asserting
// either way. The hard assertions stay where they are: the phase succeeded, and the cluster
// health checks after it still pass.
func (s *phaseWalk) logCNIEvidence(since, until time.Time) {
	s.T().Helper()
	if hostMonitor == nil {
		return
	}
	for _, h := range s.harness.hosts() {
		matches, err := hostMonitor.Grep(monitorName(h), since, until, cniSignature)
		if err != nil {
			s.T().Logf("reading %s's captures: %v", monitorName(h), err)
			continue
		}
		for _, line := range matches {
			s.T().Logf("CNI evidence on %s: %s", monitorName(h), line)
		}
	}
}

// watchIncusOOB starts the out-of-band journal stream for every node of an incus fleet. The
// stream rides the Incus guest agent (vsock) rather than the guest's network, so it keeps
// recording through the events that kill the SSH-borne stream watchHosts adds -- a firewall
// coming up, the network settling after a sysctl apply. Best-effort, like all monitoring: a
// node that cannot be watched is reported on stderr and skipped, because provision has no
// *testing.T to log through.
func watchIncusOOB(ctx context.Context, f incus.Fleet) {
	m, err := ensureHostMonitor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "host monitoring disabled: %v\n", err)
		return
	}
	for _, n := range f.Nodes {
		if err := m.WatchCmd(n.Name, "oob-journal", func() *exec.Cmd { return incus.JournalCmd(ctx, f, n) }); err != nil {
			fmt.Fprintf(os.Stderr, "not watching %s out of band: %v\n", n.Name, err)
		}
	}
}

// saveIncusConsoles copies each node's serial console into the capture directory before the
// fleet is deleted: the kernel-message backstop for anything journald rate-limited or never
// got to write.
func saveIncusConsoles(f incus.Fleet) {
	if hostMonitor == nil {
		return
	}
	for _, n := range f.Nodes {
		out, err := incus.ConsoleLog(context.Background(), f, n)
		if err != nil {
			log.Printf("no console log for %s: %v", n.Name, err)
			continue
		}
		path := filepath.Join(hostMonitor.Dir, n.Name+".console.log")
		if err := os.WriteFile(path, out, 0o644); err != nil {
			log.Printf("writing %s: %v", path, err)
		}
	}
}

// stopHostMonitor ends the streams and decides the capture directory's fate: kept when the
// run failed or when asked to, removed otherwise. Called from TestMain after the run, where
// there is no *testing.T, hence the package log.
func stopHostMonitor(failed bool) {
	if hostMonitor == nil {
		return
	}
	hostMonitor.Stop()
	if failed || keepHostLogs() {
		log.Printf("host log captures kept in %s", hostMonitor.Dir)
		return
	}
	if err := os.RemoveAll(hostMonitor.Dir); err != nil {
		log.Print(err)
	}
}
