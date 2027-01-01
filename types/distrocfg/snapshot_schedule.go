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
	"github.com/invopop/jsonschema"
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

// ErrUnknownCargoshipValues is returned, when the operator asked for strict values, for a package
// whose values hold a key under CargoshipValuesKey this version does not recognise.
var ErrUnknownCargoshipValues = errors.New("unrecognised ." + CargoshipValuesKey + " values")

// The patterns are written once, here: Validate checks them, and JSONSchemaExtend puts the same
// strings in the generated schema a package's values are checked against.
const (
	// snapshotDirPattern keeps the directory to characters that mean nothing to a shell, since it is sourced by a root script.
	snapshotDirPattern = `^/[A-Za-z0-9._/-]+$`
	// cronFieldPattern is one cron field: a list of numbers or "*", each with an optional range and step.
	cronFieldPattern = cronItemPattern + `(,` + cronItemPattern + `)*`
	cronItemPattern  = `(\*|[0-9]{1,2})(-[0-9]{1,2})?(/[0-9]{1,2})?`
	// snapshotSchedulePattern is the shape of a schedule. CronToCalendar checks what a pattern cannot, such as each field's range.
	snapshotSchedulePattern = `^(@(hourly|daily|midnight|weekly|monthly|yearly|annually)|` + cronFieldPattern + `( ` + cronFieldPattern + `){4})$`
)

var (
	snapshotDirRegex      = regexp.MustCompile(snapshotDirPattern)
	snapshotScheduleRegex = regexp.MustCompile(snapshotSchedulePattern)
)

// Values is the part of a package's values that cargoship itself reads. Every other key belongs to the package and its templates, and cargoship does not check it.
type Values struct {
	// Cargoship is read by cargoship itself, to turn on things it does on a host. A key under it that the installing cargoship does not know is warned about and skipped, or refused when distro.strict_values is set.
	Cargoship CargoshipValues `json:"cargoship"`
}

// CargoshipValues is every key cargoship knows under the cargoship key of a package's values.
type CargoshipValues struct {
	// Etcd is what cargoship does for the cluster's etcd.
	Etcd EtcdValues `json:"etcd"`
}

// EtcdValues is the etcd features a package's values can turn on.
type EtcdValues struct {
	// Snapshot schedules etcd snapshots on the controllers. Experimental. A package that leaves it out has nothing installed and nothing removed.
	Snapshot *SnapshotSchedule `json:"snapshot"`
}

// SnapshotSchedule is the scheduled etcd snapshots a cluster asks for under cargoship.etcd.snapshot. See https://colonel-byte.github.io/cargoship/guides/etcd-snapshots.html
type SnapshotSchedule struct {
	// Enabled is whether each controller snapshots its etcd member on a schedule. Turning it off again removes the schedule and leaves the snapshots already taken.
	Enabled bool `json:"enabled"`
	// Dir is the directory on each controller the snapshots are written to, as an absolute path of letters, digits, '.', '_', '-' and '/'. Keep it off the filesystem that holds the etcd data: a full disk there stops etcd.
	Dir string `json:"dir" jsonschema:"default=/var/lib/etcd-snapshots"`
	// Schedule is when snapshots are taken, as a cron expression of five fields - minute, hour, day of month, month, day of week - or one of @hourly, @daily, @midnight, @weekly, @monthly, @yearly and @annually. Names, a seconds field and @every are refused. The pattern checks the shape; each field's range is checked at install.
	Schedule string `json:"schedule" jsonschema:"default=0 */12 * * *"`
	// Retention is how many scheduled snapshots each controller keeps. The oldest are deleted after a new one is written.
	Retention int `json:"retention" jsonschema:"minimum=1,default=5"`
}

// JSONSchemaExtend puts the patterns Validate checks into the generated schema.
func (SnapshotSchedule) JSONSchemaExtend(schema *jsonschema.Schema) {
	for name, pattern := range map[string]string{"dir": snapshotDirPattern, "schedule": snapshotSchedulePattern} {
		if property, ok := schema.Properties.Get(name); ok {
			property.Pattern = pattern
		}
	}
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

// RefuseUnknownCargoshipValues is the strict reading of UnknownCargoshipValues: an error naming
// every unrecognised path, for an operator who would rather stop than install half a package.
func RefuseUnknownCargoshipValues(values map[string]any) error {
	unknown := UnknownCargoshipValues(values)
	if len(unknown) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s: this version of cargoship does not know them, and strict values are on", ErrUnknownCargoshipValues, strings.Join(unknown, ", "))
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
	case !snapshotScheduleRegex.MatchString(s.Schedule):
		return fmt.Errorf("%w: schedule must be five cron fields of numbers, '*', ',', '-' and '/' separated by single spaces, or an @ shorthand, got %q", ErrInvalidSnapshotSchedule, s.Schedule)
	}
	// Converting is the check: an expression that converts holds nothing but numbers and cron's own punctuation.
	if _, err := CronToCalendar(s.Schedule); err != nil {
		return fmt.Errorf("%w: schedule: %w", ErrInvalidSnapshotSchedule, err)
	}
	return nil
}
