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
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCronToCalendar(t *testing.T) {
	tests := []struct {
		name    string
		cron    string
		want    string
		wantErr bool
	}{
		{
			name: "the default, twice a day",
			cron: "0 */12 * * *",
			want: "*-*-* 0/12:0:00",
		},
		{
			name: "once a day",
			cron: "30 3 * * *",
			want: "*-*-* 3:30:00",
		},
		{
			name: "every fifteen minutes",
			cron: "*/15 * * * *",
			want: "*-*-* *:0/15:00",
		},
		{
			name: "a list of hours",
			cron: "0 1,13 * * *",
			want: "*-*-* 1,13:0:00",
		},
		{
			name: "a range of hours with a step",
			cron: "0 8-18/2 * * *",
			want: "*-*-* 8..18/2:0:00",
		},
		{
			name: "weekdays only",
			cron: "0 2 * * 1-5",
			want: "Mon..Fri *-*-* 2:0:00",
		},
		{
			name: "Sunday written as seven",
			cron: "0 2 * * 7",
			want: "Sun *-*-* 2:0:00",
		},
		{
			name: "the first of each quarter",
			cron: "0 0 1 1,4,7,10 *",
			want: "*-1,4,7,10-1 0:0:00",
		},
		{
			name: "extra spaces between fields",
			cron: "  0   4 * * *  ",
			want: "*-*-* 4:0:00",
		},
		{
			name: "hourly",
			cron: "@hourly",
			want: "*-*-* *:0:00",
		},
		{
			name: "daily",
			cron: "@daily",
			want: "*-*-* 0:0:00",
		},
		{
			name: "midnight, which is daily",
			cron: "@midnight",
			want: "*-*-* 0:0:00",
		},
		{
			name: "weekly is Sunday, as cron has it, and not systemd's Monday",
			cron: "@weekly",
			want: "Sun *-*-* 0:0:00",
		},
		{
			name: "monthly",
			cron: "@monthly",
			want: "*-*-1 0:0:00",
		},
		{
			name: "yearly",
			cron: "@yearly",
			want: "*-1-1 0:0:00",
		},
		{
			name: "annually, which is yearly",
			cron: "@annually",
			want: "*-1-1 0:0:00",
		},
		{
			name: "two ranges, the documented way to cross midnight",
			cron: "0 18-23,0-8 * * *",
			want: "*-*-* 18..23,0..8:0:00",
		},
		{
			name: "a list of days, the documented way to step through the week",
			cron: "0 0 * * 0,2,4,6",
			want: "Sun,Tue,Thu,Sat *-*-* 0:0:00",
		},
		{
			name:    "a step in the day of the week",
			cron:    "0 0 * * */2",
			wantErr: true,
		},
		{
			name:    "the last-day extension",
			cron:    "0 0 L * *",
			wantErr: true,
		},
		{
			name:    "a time zone prefix",
			cron:    "CRON_TZ=UTC 0 0 * * *",
			wantErr: true,
		},
		{
			name:    "an interval, which is not a time on a calendar",
			cron:    "@every 5m",
			wantErr: true,
		},
		{
			name:    "at boot",
			cron:    "@reboot",
			wantErr: true,
		},
		{
			name:    "a range that runs backwards",
			cron:    "0 18-8 * * *",
			wantErr: true,
		},
		{
			name:    "weekdays that run backwards",
			cron:    "0 0 * * 5-1",
			wantErr: true,
		},
		{
			name:    "a seconds field",
			cron:    "0 0 */12 * * *",
			wantErr: true,
		},
		{
			name:    "a month name",
			cron:    "0 0 1 JAN *",
			wantErr: true,
		},
		{
			name:    "an hour out of range",
			cron:    "0 24 * * *",
			wantErr: true,
		},
		{
			name:    "a step of zero",
			cron:    "*/0 * * * *",
			wantErr: true,
		},
		{
			name:    "a day of the month and a day of the week together",
			cron:    "0 0 1 * 1",
			wantErr: true,
		},
		{
			name:    "a second line, which would add a directive to the unit",
			cron:    "0 0 * * *\nUnit=other.service",
			wantErr: true,
		},
		{
			name:    "a shell expansion",
			cron:    "0 0 * * $(id)",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CronToCalendar(tt.cron)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrUnsupportedCron)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)

			// Where systemd is installed, it is the judge of whether the result is a calendar expression.
			analyze, err := exec.LookPath("systemd-analyze")
			if err != nil {
				return
			}
			out, err := exec.Command(analyze, "calendar", got).CombinedOutput() //nolint:gosec // a fixed binary and a value this test just built
			require.NoError(t, err, "systemd rejects %q: %s", got, out)
		})
	}
}
