// Copyright 2023 k0sctl authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from k0sctl:
// https://github.com/k0sproject/k0sctl
//
// Modifications Copyright 2026 colonel-byte.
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
	"testing/synctest"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/stretchr/testify/require"
)

type failingPhase struct{}

func (failingPhase) Title() string             { return "fails" }
func (failingPhase) Explanation() string       { return "" }
func (failingPhase) Run(context.Context) error { return errors.New("broken") }

// lockHeldBy is a lock whose file is removed by release, standing in for the goroutine startTicker leaves.
func lockHeldBy(release func()) *Lock {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Lock{cfs: []func(){cancel}}
	p.wg.Add(1)
	go func() {
		<-ctx.Done()
		release()
		p.wg.Done()
	}()
	return p
}

// heldLock skips the hosts Lock needs, and leaves CleanUp to the lock itself.
type heldLock struct{ *Lock }

func (heldLock) Prepare(context.Context, *cluster.Cluster, *distro.Distro) error { return nil }
func (heldLock) Run(context.Context) error                                       { return nil }

func TestFailedRunReleasesTheLock(t *testing.T) {
	released := false
	m := &Manager{Config: &cluster.Cluster{}, phases: Phases{
		heldLock{lockHeldBy(func() { released = true })},
		failingPhase{},
	}}
	require.ErrorContains(t, m.Run(t.Context()), "broken")
	require.True(t, released)
}

func TestLockCleanUpGivesUpOnAHostThatHangs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		answer := make(chan struct{})
		p := lockHeldBy(func() { <-answer })
		start := time.Now()
		p.CleanUp(t.Context())
		require.Equal(t, cleanUpTimeout, time.Since(start))
		close(answer)
	})
}
