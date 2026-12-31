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
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// SnapshotValuesKey is the key in a package's values that asks for scheduled etcd snapshots.
// It is a contract between a package and cargoship: the names under it are read here, by name.
const SnapshotValuesKey = "etcdSnapshot"

// The schedule a package gets for a setting it leaves out.
const (
	DefaultSnapshotDir       = "/var/lib/etcd-snapshots"
	DefaultSnapshotSchedule  = "*-*-* 00/12:00:00"
	DefaultSnapshotRetention = 5
)

// ErrInvalidSnapshotSchedule is returned for a schedule cargoship will not write to a host.
var ErrInvalidSnapshotSchedule = errors.New("invalid " + SnapshotValuesKey + " values")

var (
	// snapshotDirRegex keeps the directory to characters that mean nothing to a shell, since it is sourced by a root script.
	snapshotDirRegex = regexp.MustCompile(`^/[A-Za-z0-9._/-]+$`)
	// snapshotScheduleRegex keeps the schedule to one line, so it cannot add a directive to the timer unit.
	snapshotScheduleRegex = regexp.MustCompile(`^[A-Za-z0-9 *.,:/~-]+$`)
)

// SnapshotSchedule is what a cluster's etcdSnapshot values ask for.
type SnapshotSchedule struct {
	// Enabled is whether each controller snapshots its etcd member on a schedule.
	Enabled bool
	// Dir is the directory on each controller the snapshots are written to.
	Dir string
	// Schedule is a systemd calendar expression.
	Schedule string
	// Retention is how many scheduled snapshots each controller keeps.
	Retention int
}

// SnapshotScheduler is implemented by a distro whose scheduled etcd snapshots cargoship installs
// itself, because the engine has none of its own.
type SnapshotScheduler interface {
	// SyncSnapshotSchedule makes host match schedule, installing the timer or removing it.
	SyncSnapshotSchedule(ctx context.Context, host *cluster.Host, schedule SnapshotSchedule) error
}

// ParseSnapshotSchedule reads the schedule out of a package's resolved values. The second result
// is false for a package that declares no etcdSnapshot values, whose hosts are then left alone.
func ParseSnapshotSchedule(values map[string]any) (SnapshotSchedule, bool, error) {
	raw, declared := values[SnapshotValuesKey]
	if !declared {
		return SnapshotSchedule{}, false, nil
	}
	settings, ok := raw.(map[string]any)
	if !ok {
		return SnapshotSchedule{}, true, fmt.Errorf("%w: %s is not a mapping", ErrInvalidSnapshotSchedule, SnapshotValuesKey)
	}

	schedule := SnapshotSchedule{
		Dir:       DefaultSnapshotDir,
		Schedule:  DefaultSnapshotSchedule,
		Retention: DefaultSnapshotRetention,
	}
	for key, value := range settings {
		var ok bool
		switch key {
		case "enabled":
			schedule.Enabled, ok = value.(bool)
		case "dir":
			schedule.Dir, ok = value.(string)
		case "schedule":
			schedule.Schedule, ok = value.(string)
		case "retention":
			// YAML decodes a whole number as an int and JSON as a float64, so go by how it prints.
			retention, err := strconv.Atoi(fmt.Sprint(value))
			schedule.Retention, ok = retention, err == nil
		default:
			return SnapshotSchedule{}, true, fmt.Errorf("%w: unknown key %s.%s", ErrInvalidSnapshotSchedule, SnapshotValuesKey, key)
		}
		if !ok {
			return SnapshotSchedule{}, true, fmt.Errorf("%w: %s.%s has the wrong type: %v", ErrInvalidSnapshotSchedule, SnapshotValuesKey, key, value)
		}
	}
	if !schedule.Enabled {
		return schedule, true, nil
	}
	return schedule, true, schedule.Validate()
}

// Validate refuses a schedule whose settings are not plain enough to write into a root script and
// a systemd unit. A package's own schema may be looser, or absent, so this is checked here too.
func (s SnapshotSchedule) Validate() error {
	switch {
	case !snapshotDirRegex.MatchString(s.Dir):
		return fmt.Errorf("%w: dir must be an absolute path of letters, digits, '.', '_', '-' and '/', got %q", ErrInvalidSnapshotSchedule, s.Dir)
	case !snapshotScheduleRegex.MatchString(s.Schedule):
		return fmt.Errorf("%w: schedule must be a systemd calendar expression on one line, got %q", ErrInvalidSnapshotSchedule, s.Schedule)
	case s.Retention < 1:
		return fmt.Errorf("%w: retention must be at least 1, got %d", ErrInvalidSnapshotSchedule, s.Retention)
	}
	return nil
}
