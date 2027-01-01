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
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// CargoshipValuesKey is the key in a package's values that cargoship itself reads, to turn on
// things it does on a host. What a package's own templates consume lives beside it, not under it.
const CargoshipValuesKey = "cargoship"

// SnapshotValuesPath is where a package's values ask for scheduled etcd snapshots. It is a
// contract between a package and cargoship: the names are read here, by name.
const SnapshotValuesPath = CargoshipValuesKey + ".etcd.snapshot"

// The schedule a package gets for a setting it leaves out.
const (
	DefaultSnapshotDir       = "/var/lib/etcd-snapshots"
	DefaultSnapshotSchedule  = "0 */12 * * *"
	DefaultSnapshotRetention = 5
)

// ErrInvalidSnapshotSchedule is returned for a schedule cargoship will not write to a host.
var ErrInvalidSnapshotSchedule = errors.New("invalid " + SnapshotValuesPath + " values")

var (
	// snapshotDirRegex keeps the directory to characters that mean nothing to a shell, since it is sourced by a root script.
	snapshotDirRegex = regexp.MustCompile(`^/[A-Za-z0-9._/-]+$`)
)

// CargoshipValues is every key cargoship knows under CargoshipValuesKey. A key it does not hold
// is one this version does not recognise: see UnknownCargoshipValues.
type CargoshipValues struct {
	// Etcd holds what cargoship does for the cluster's etcd.
	Etcd EtcdValues `json:"etcd"`
}

// EtcdValues is the etcd features a package's values can turn on.
type EtcdValues struct {
	// Snapshot schedules etcd snapshots. Nil for a package that declares none.
	Snapshot *SnapshotSchedule `json:"snapshot"`
}

// SnapshotSchedule is what a cluster's cargoship.etcd.snapshot values ask for.
type SnapshotSchedule struct {
	// Enabled is whether each controller snapshots its etcd member on a schedule.
	Enabled bool `json:"enabled"`
	// Dir is the directory on each controller the snapshots are written to.
	Dir string `json:"dir"`
	// Schedule is a cron expression, which CronToCalendar converts for an engine scheduled by a systemd timer.
	Schedule string `json:"schedule"`
	// Retention is how many scheduled snapshots each controller keeps.
	Retention int `json:"retention"`
}

// SnapshotScheduler is implemented by a distro whose scheduled etcd snapshots cargoship installs
// itself, because the engine has none of its own.
type SnapshotScheduler interface {
	// SyncSnapshotSchedule makes host match schedule, installing the timer or removing it.
	SyncSnapshotSchedule(ctx context.Context, host *cluster.Host, schedule SnapshotSchedule) error
}

// parseCargoshipValues decodes what a package's resolved values hold under CargoshipValuesKey.
// A key the struct does not name is skipped here, and reported by UnknownCargoshipValues.
func parseCargoshipValues(values map[string]any) (CargoshipValues, error) {
	var parsed CargoshipValues
	raw, declared := values[CargoshipValuesKey]
	if !declared {
		return parsed, nil
	}
	// A schedule starts from the defaults, so a package may leave any of its settings out.
	if settings, ok := raw.(map[string]any); ok {
		if etcd, ok := settings["etcd"].(map[string]any); ok && etcd["snapshot"] != nil {
			parsed.Etcd.Snapshot = &SnapshotSchedule{
				Dir:       DefaultSnapshotDir,
				Schedule:  DefaultSnapshotSchedule,
				Retention: DefaultSnapshotRetention,
			}
		}
	}
	// Through JSON, so that the struct tags are the one list of known names and types.
	encoded, err := json.Marshal(raw)
	if err != nil {
		return CargoshipValues{}, fmt.Errorf("%w: %w", ErrInvalidSnapshotSchedule, err)
	}
	if err := json.Unmarshal(encoded, &parsed); err != nil {
		return CargoshipValues{}, fmt.Errorf("%w: .%s: %w", ErrInvalidSnapshotSchedule, CargoshipValuesKey, err)
	}
	return parsed, nil
}

// ParseSnapshotSchedule reads the schedule out of a package's resolved values. The second result
// is false for a package that declares no snapshot values, whose hosts are then left alone.
func ParseSnapshotSchedule(values map[string]any) (SnapshotSchedule, bool, error) {
	parsed, err := parseCargoshipValues(values)
	if err != nil {
		return SnapshotSchedule{}, true, err
	}
	if parsed.Etcd.Snapshot == nil {
		return SnapshotSchedule{}, false, nil
	}
	schedule := *parsed.Etcd.Snapshot
	if !schedule.Enabled {
		return schedule, true, nil
	}
	return schedule, true, schedule.Validate()
}

// UnknownCargoshipValues lists, sorted, the path of every key under CargoshipValuesKey that this
// version of cargoship does not recognise, such as ".cargoship.foo.bar". They are for a caller to
// warn about and carry on: a package built for a newer cargoship may set a feature this one does
// not have, and refusing it would tie every package to the binary that installs it.
func UnknownCargoshipValues(values map[string]any) []string {
	unknown := unknownKeys(values[CargoshipValuesKey], reflect.TypeFor[CargoshipValues](), "."+CargoshipValuesKey)
	sort.Strings(unknown)
	return unknown
}

// unknownKeys walks value beside the struct it decodes into, and returns the paths value holds
// that the struct has no field for. Below an unknown key nothing is listed: its path says it all.
func unknownKeys(value any, known reflect.Type, path string) []string {
	for known.Kind() == reflect.Pointer {
		known = known.Elem()
	}
	settings, ok := value.(map[string]any)
	if !ok || known.Kind() != reflect.Struct {
		return nil
	}
	fields := map[string]reflect.Type{}
	for i := range known.NumField() {
		name, _, _ := strings.Cut(known.Field(i).Tag.Get("json"), ",")
		fields[name] = known.Field(i).Type
	}

	var unknown []string
	for key, child := range settings {
		field, ok := fields[key]
		if !ok {
			unknown = append(unknown, path+"."+key)
			continue
		}
		unknown = append(unknown, unknownKeys(child, field, path+"."+key)...)
	}
	return unknown
}

// Validate refuses a schedule whose settings are not plain enough to write into a root script and
// a systemd unit. A package's own schema may be looser, or absent, so this is checked here too.
func (s SnapshotSchedule) Validate() error {
	switch {
	case !snapshotDirRegex.MatchString(s.Dir):
		return fmt.Errorf("%w: dir must be an absolute path of letters, digits, '.', '_', '-' and '/', got %q", ErrInvalidSnapshotSchedule, s.Dir)
	case s.Retention < 1:
		return fmt.Errorf("%w: retention must be at least 1, got %d", ErrInvalidSnapshotSchedule, s.Retention)
	}
	// Converting is the check: an expression that converts holds nothing but numbers and cron's own punctuation.
	if _, err := CronToCalendar(s.Schedule); err != nil {
		return fmt.Errorf("%w: schedule: %w", ErrInvalidSnapshotSchedule, err)
	}
	return nil
}
