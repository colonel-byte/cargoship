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
	_ "embed" // the snapshot script and units
	"errors"
	"fmt"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// What cargoship writes to an upstream controller to snapshot etcd on a schedule. All four are
// cargoship's own, not a package's: see docs/agent/choice-etcd-snapshot-ownership.md.
const (
	// SnapshotScriptPath is the script that saves a snapshot and prunes the old ones.
	SnapshotScriptPath = "/usr/local/bin/cargoship-etcd-snapshot"
	// snapshotConfPath holds the two settings the script reads, so that the script itself is constant.
	snapshotConfPath = StateDir + "/etcd-snapshot.conf"

	snapshotService     = "cargoship-etcd-snapshot.service"
	snapshotTimer       = "cargoship-etcd-snapshot.timer"
	snapshotServiceUnit = "/etc/systemd/system/" + snapshotService
	snapshotTimerUnit   = "/etc/systemd/system/" + snapshotTimer

	modeSnapshotScript = "0755"
	modeSnapshotUnit   = "0644"
)

// The files under etcd-snapshot/ are what cargoship writes to, or runs on, a controller. They are
// embedded rather than written as Go strings so that they can be read, linted and audited as the
// shell and systemd files they are. TestSnapshotFilesNameTheirPaths holds them to the constants above.
var (
	//go:embed etcd-snapshot/cargoship-etcd-snapshot.sh
	snapshotScript string
	//go:embed etcd-snapshot/cargoship-etcd-snapshot.service
	snapshotServiceContent string
	//go:embed etcd-snapshot/cargoship-etcd-snapshot.timer
	snapshotTimerContent string
	//go:embed etcd-snapshot/start-timer.sh
	startSnapshotTimer string
	//go:embed etcd-snapshot/remove-timer.sh
	removeSnapshotTimer string
)

// snapshotSchedulePlaceholder is the one thing the timer unit leaves for cargoship to fill in.
const snapshotSchedulePlaceholder = "@SCHEDULE@"

// snapshotConf is the settings file the script sources, which is what lets the script itself be
// the same on every host. Its two values are checked by SnapshotSchedule.Validate first.
const snapshotConf = `# Written by cargoship from the cluster's cargoship.etcd.snapshot values. Do not edit: the next apply rewrites it.
snapshot_dir='%s'
retention=%d
`

// SyncSnapshotSchedule makes a controller match schedule: it writes the script, its settings and
// both units and starts the timer, or removes all of them once snapshots are turned off. A worker
// is left alone, and so is a controller that never had the timer and is not asked to have one.
func (d *Upstream) SyncSnapshotSchedule(_ context.Context, host *cluster.Host, schedule SnapshotSchedule) error {
	if !host.IsController() {
		return nil
	}
	if !schedule.Enabled {
		return d.removeSnapshotSchedule(host)
	}
	if err := schedule.Validate(); err != nil {
		return err
	}
	// Validate has already converted it once, so this cannot fail.
	calendar, err := CronToCalendar(schedule.Schedule)
	if err != nil {
		return err
	}

	files := []struct {
		path    string
		content string
		mode    string
	}{
		{
			path:    snapshotConfPath,
			content: fmt.Sprintf(snapshotConf, schedule.Dir, schedule.Retention),
			mode:    modeConfigFile,
		},
		{
			path:    SnapshotScriptPath,
			content: snapshotScript,
			mode:    modeSnapshotScript,
		},
		{
			path:    snapshotServiceUnit,
			content: snapshotServiceContent,
			mode:    modeSnapshotUnit,
		},
		{
			path:    snapshotTimerUnit,
			content: strings.Replace(snapshotTimerContent, snapshotSchedulePlaceholder, calendar, 1),
			mode:    modeSnapshotUnit,
		},
	}
	for _, file := range files {
		if err := host.WriteFile(file.path, file.content, file.mode); err != nil {
			return fmt.Errorf("writing %s: %w", file.path, err)
		}
	}
	if err := host.SudoExec(startSnapshotTimer); err != nil {
		return fmt.Errorf("starting %s: %w", snapshotTimer, err)
	}
	return nil
}

// removeSnapshotSchedule takes the timer and what it runs off a controller that has them.
func (d *Upstream) removeSnapshotSchedule(host *cluster.Host) error {
	if !host.FileExist(snapshotTimerUnit) && !host.FileExist(SnapshotScriptPath) {
		return nil
	}
	if err := host.SudoExec(removeSnapshotTimer); err != nil {
		return fmt.Errorf("removing %s: %w", snapshotTimer, err)
	}
	return nil
}

// snapshotGuide is where an operator reads how to turn scheduled snapshots on.
const snapshotGuide = "https://colonel-byte.github.io/cargoship/guides/etcd-snapshots.html"

// ErrNoSnapshotScript is returned for a controller cargoship never installed the snapshot script on.
var ErrNoSnapshotScript = errors.New("no " + SnapshotScriptPath + " on this host: set cargoship.etcd.snapshot.enabled in the cluster's values and apply, see " + snapshotGuide)

// runSnapshotScript runs the snapshot script on host with one argument of cargoship's choosing.
func (d *Upstream) runSnapshotScript(ctx context.Context, host *cluster.Host, arg string) (string, error) {
	if !host.FileExist(SnapshotScriptPath) {
		return "", fmt.Errorf("%s: %w", host, ErrNoSnapshotScript)
	}
	out, err := host.SudoExecOutputContext(ctx, SnapshotScriptPath+" "+arg)
	if err != nil {
		return out, fmt.Errorf("%s %s: %w", SnapshotScriptPath, arg, err)
	}
	return out, nil
}

// SaveSnapshot saves a snapshot of host's etcd member with the script cargoship installed.
func (d *Upstream) SaveSnapshot(ctx context.Context, host *cluster.Host, name string) (string, error) {
	if err := ValidateSnapshotName(name); err != nil {
		return "", err
	}
	return d.runSnapshotScript(ctx, host, name)
}

// ListSnapshots lists host's snapshot directory, which only the script knows the path of.
func (d *Upstream) ListSnapshots(ctx context.Context, host *cluster.Host) (string, error) {
	return d.runSnapshotScript(ctx, host, "--list")
}
