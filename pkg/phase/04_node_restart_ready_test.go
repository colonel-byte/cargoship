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

package phase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNodeReadyWait(t *testing.T) {
	cases := map[string]struct {
		answers    []bool
		passes     int
		wantChecks int
	}{
		"one pass takes the first Ready": {
			answers:    []bool{true},
			passes:     1,
			wantChecks: 1,
		},
		"a node that drops out starts the count again": {
			answers:    []bool{true, true, false, true, true, true},
			passes:     3,
			wantChecks: 6,
		},
		"zero passes means the default": {
			answers:    []bool{true, true, true},
			wantChecks: DefaultNodeReadyPasses,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			checks := 0
			r := NodeReady{Interval: time.Millisecond, Passes: tc.passes}
			require.NoError(t, r.wait(t.Context(), func() error {
				checks++
				if !tc.answers[checks-1] {
					return errors.New("node not ready")
				}
				return nil
			}))
			require.Equal(t, tc.wantChecks, checks)
		})
	}
}

func TestNodeReadyWaitStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	notReady := errors.New("node not ready")

	err := NodeReady{Interval: time.Millisecond, Passes: 2}.wait(ctx, func() error { return notReady })
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.ErrorIs(t, err, notReady)
}
