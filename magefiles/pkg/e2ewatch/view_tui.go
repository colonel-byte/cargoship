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
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nfx/go-tui"
)

// tuiRun is a run's row, with its counts and last log line nested under it.
type tuiRun struct {
	step, counts, last *tui.Spinner
}

// tuiView draws a tree of spinners per run. go-tui has no scrolling, panes or key handling to build on.
func tuiView(ctx context.Context, out *os.File) (draw, func(), error) {
	group, err := tui.NewSpinners(ctx, tui.WithNoElapsed())
	if err != nil {
		return nil, nil, err
	}
	rows := map[string]*tuiRun{}
	final := ""
	show := func(runs []*Run, now time.Time) error {
		final = render(runs, now, 0)
		for _, r := range runs {
			row := rows[r.title()]
			if row == nil {
				if row, err = newTUIRun(ctx, group, r.title()); err != nil {
					return err
				}
				rows[r.title()] = row
			}
			row.counts.Update(r.counts())
			row.last.Update(r.last(now))
			row.step.Updatef("%s   %s", r.Step(), r.elapsed(now))
			if r.Ended {
				if err := row.step.Close(); err != nil {
					return err
				}
			}
		}
		return nil
	}
	stop := func() {
		// Closing the group erases its rows, even the kept ones.
		group.Close()
		_, _ = fmt.Fprintln(out, final)
	}
	return show, stop, nil
}

func newTUIRun(ctx context.Context, group *tui.Spinners, title string) (*tuiRun, error) {
	step, err := group.Add(ctx, tui.WithPrefixf("%s", title), tui.WithKeep())
	if err != nil {
		return nil, err
	}
	counts, err := step.Add(ctx, tui.WithKeep())
	if err != nil {
		return nil, err
	}
	last, err := step.Add(ctx, tui.WithPrefixf("last"), tui.WithKeep())
	if err != nil {
		return nil, err
	}
	return &tuiRun{step: step, counts: counts, last: last}, nil
}
