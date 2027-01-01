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
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrUnsupportedCron is returned for a cron expression that has no systemd calendar equivalent
// cargoship is willing to write.
var ErrUnsupportedCron = errors.New("unsupported cron expression")

// cronField describes one of the five fields of a cron expression.
type cronField struct {
	name string
	min  int
	max  int
}

var (
	cronMinute     = cronField{name: "minute", min: 0, max: 59}
	cronHour       = cronField{name: "hour", min: 0, max: 23}
	cronDayOfMonth = cronField{name: "day of month", min: 1, max: 31}
	cronMonth      = cronField{name: "month", min: 1, max: 12}
	cronDayOfWeek  = cronField{name: "day of week", min: 0, max: 7}
)

// cronMacros is each cron shorthand as the five fields it stands for. They are expanded rather
// than mapped to systemd's own shorthands, because the two disagree: cron's "@weekly" is Sunday
// at midnight and systemd's "weekly" is Monday.
var cronMacros = map[string]string{
	"@hourly":   "0 * * * *",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@weekly":   "0 0 * * 0",
	"@monthly":  "0 0 1 * *",
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
}

// cronWeekdays is systemd's name for each cron day of the week, where both 0 and 7 are Sunday.
var cronWeekdays = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

// CronToCalendar converts a five-field cron expression, such as "0 */12 * * *", into the systemd
// calendar expression a timer's OnCalendar takes. One schedule key then means the same thing on
// an engine that reads cron itself and on one cargoship schedules with a systemd timer.
//
// It accepts numbers, "*", lists, ranges and steps, and the shorthands in cronMacros. It refuses
// the rest by name: month and day names, seconds, and "@every" and "@reboot", which are not times
// on a calendar. It also refuses an expression that restricts both
// the day of the month and the day of the week. cron runs such a schedule when either matches
// and systemd only when both do, so there is no faithful conversion to offer.
func CronToCalendar(cron string) (string, error) {
	if expanded, ok := cronMacros[strings.TrimSpace(cron)]; ok {
		cron = expanded
	}
	fields := strings.Fields(cron)
	if len(fields) != 5 {
		return "", fmt.Errorf("%w: want five fields (minute hour day-of-month month day-of-week), got %d in %q", ErrUnsupportedCron, len(fields), cron)
	}
	if fields[2] != "*" && fields[4] != "*" {
		return "", fmt.Errorf("%w: %q restricts both the day of the month and the day of the week, which cron and systemd read differently", ErrUnsupportedCron, cron)
	}

	minute, err := cronMinute.calendar(fields[0])
	if err != nil {
		return "", err
	}
	hour, err := cronHour.calendar(fields[1])
	if err != nil {
		return "", err
	}
	day, err := cronDayOfMonth.calendar(fields[2])
	if err != nil {
		return "", err
	}
	month, err := cronMonth.calendar(fields[3])
	if err != nil {
		return "", err
	}
	weekday, err := cronWeekdayCalendar(fields[4])
	if err != nil {
		return "", err
	}

	calendar := fmt.Sprintf("*-%s-%s %s:%s:00", month, day, hour, minute)
	if weekday != "" {
		calendar = weekday + " " + calendar
	}
	return calendar, nil
}

// calendar converts one cron field. systemd writes a range as "a..b" and a step from the start
// of the field as "min/n", where cron writes "a-b" and "*/n"; lists are the same in both.
func (f cronField) calendar(field string) (string, error) {
	parts := strings.Split(field, ",")
	for i, part := range parts {
		span, step, hasStep := strings.Cut(part, "/")
		if hasStep {
			if n, err := strconv.Atoi(step); err != nil || n < 1 {
				return "", f.unsupported(field)
			}
		}

		switch from, to, isRange := strings.Cut(span, "-"); {
		case span == "*" && hasStep:
			span = strconv.Itoa(f.min)
		case span == "*":
		case isRange:
			if !f.holds(from) || !f.holds(to) || !ordered(from, to) {
				return "", f.unsupported(field)
			}
			span = from + ".." + to
		case !f.holds(span):
			return "", f.unsupported(field)
		}

		parts[i] = span
		if hasStep {
			parts[i] += "/" + step
		}
	}
	return strings.Join(parts, ","), nil
}

// holds reports whether value is a number inside the field's range.
func (f cronField) holds(value string) bool {
	n, err := strconv.Atoi(value)
	return err == nil && n >= f.min && n <= f.max
}

// ordered reports whether a range runs forwards, which systemd requires and cron does not check.
func ordered(from, to string) bool {
	first, _ := strconv.Atoi(from) //nolint:errcheck // holds has already parsed it
	last, _ := strconv.Atoi(to)    //nolint:errcheck // holds has already parsed it
	return first <= last
}

func (f cronField) unsupported(field string) error {
	return fmt.Errorf("%w: %s field %q must be numbers from %d to %d, with '*', ',', '-' and '/'", ErrUnsupportedCron, f.name, field, f.min, f.max)
}

// cronWeekdayCalendar converts the day-of-week field to systemd's names, or "" for every day.
// A step is refused: "every second weekday" has no systemd spelling.
func cronWeekdayCalendar(field string) (string, error) {
	if field == "*" {
		return "", nil
	}
	parts := strings.Split(field, ",")
	for i, part := range parts {
		from, to, isRange := strings.Cut(part, "-")
		if !cronDayOfWeek.holds(from) || (isRange && (!cronDayOfWeek.holds(to) || !ordered(from, to))) {
			return "", cronDayOfWeek.unsupported(field)
		}
		day, _ := strconv.Atoi(from) //nolint:errcheck // holds has already parsed it
		parts[i] = cronWeekdays[day]
		if isRange {
			last, _ := strconv.Atoi(to) //nolint:errcheck // holds has already parsed it
			parts[i] += ".." + cronWeekdays[last]
		}
	}
	return strings.Join(parts, ","), nil
}
