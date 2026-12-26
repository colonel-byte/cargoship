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

package cluster

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// Hosts is an ordered list of hosts that cargoship manages together.
type Hosts []*Host

// First returns the first host. It returns nil if there are no hosts.
func (hosts Hosts) First() *Host {
	if len(hosts) == 0 {
		return nil
	}
	return (hosts)[0]
}

// Last returns the last host. It returns nil if there are no hosts.
func (hosts Hosts) Last() *Host {
	c := len(hosts) - 1

	if c < 0 {
		return nil
	}

	return hosts[c]
}

// Find returns the first host for which filter returns true. It returns nil if no host matches.
func (hosts Hosts) Find(filter func(h *Host) bool) *Host {
	for _, h := range hosts {
		if filter(h) {
			return (h)
		}
	}
	return nil
}

// Filter returns the hosts for which filter returns true.
func (hosts Hosts) Filter(filter func(h *Host) bool) Hosts {
	result := make(Hosts, 0, len(hosts))

	for _, h := range hosts {
		if filter(h) {
			result = append(result, h)
		}
	}

	return result
}

// WithRole returns the hosts that have the given role.
func (hosts Hosts) WithRole(s string) Hosts {
	return hosts.Filter(func(h *Host) bool {
		return h.Role == s
	})
}

// Controllers returns the hosts with role controller.
func (hosts Hosts) Controllers() Hosts {
	return hosts.Filter(func(h *Host) bool { return h.IsController() })
}

// Workers returns the hosts with role worker.
func (hosts Hosts) Workers() Hosts {
	return hosts.WithRole(RoleWorker)
}

// HostGroup is a set of hosts that share the same profile.
type HostGroup struct {
	// Profile is the profile name shared by Hosts. Empty for hosts that selected no profile.
	Profile string
	// Hosts are the hosts that selected Profile, in their original relative order.
	Hosts Hosts
}

// GroupByProfile splits hosts into groups by their Profile field, preserving each host's
// relative order within its group. Groups are ordered by each profile's first appearance in
// hosts, so the result is deterministic.
func (hosts Hosts) GroupByProfile() []HostGroup {
	var groups []HostGroup
	index := make(map[string]int)

	for _, h := range hosts {
		i, ok := index[h.Profile]
		if !ok {
			i = len(groups)
			index[h.Profile] = i
			groups = append(groups, HostGroup{Profile: h.Profile})
		}
		groups[i].Hosts = append(groups[i].Hosts, h)
	}

	return groups
}

// Each runs each filter on every host, in the order given. It stops and returns the error if ctx is canceled or a filter returns an error.
func (hosts Hosts) Each(ctx context.Context, filters ...func(context.Context, *Host) error) error {
	for _, filter := range filters {
		for _, h := range hosts {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("error from context: %w", err)
			}
			if err := filter(ctx, h); err != nil {
				return err
			}
		}
	}

	return nil
}

// ParallelEach runs each filter on every host in parallel. It runs the filters in the order given, completing one filter across all hosts before it starts the next.
// A host that fails a filter gets none of the later ones, so a node that could not be drained is not stopped; the other hosts carry on.
// It collects every error and returns them combined.
func (hosts Hosts) ParallelEach(ctx context.Context, filters ...func(context.Context, *Host) error) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures []error
	failed := make([]bool, len(hosts))

	for _, filter := range filters {
		for i, h := range hosts {
			if failed[i] {
				continue
			}
			wg.Add(1)
			go func(i int, h *Host) {
				defer wg.Done()
				if err := ctx.Err(); err != nil {
					mu.Lock()
					failed[i] = true
					failures = append(failures, fmt.Errorf("error from context: %w", err))
					mu.Unlock()
					return
				}
				if err := filter(ctx, h); err != nil {
					mu.Lock()
					failed[i] = true
					failures = append(failures, fmt.Errorf("%s: %w", h.String(), err))
					mu.Unlock()
				}
			}(i, h)
		}
		wg.Wait()
	}

	if len(failures) > 0 {
		return &HostsError{failures: failures}
	}

	return nil
}

// HostsError reports the hosts a parallel run failed on. It keeps each host's error wrapped rather
// than formatted into a string, so that errors.Is and errors.As still reach what a phase returned
// -- a caller deciding an exit code, or any other caller testing for a sentinel, cannot do that
// through a flattened message.
type HostsError struct {
	failures []error
}

// Error renders one line per failing host.
func (e *HostsError) Error() string {
	parts := make([]string, 0, len(e.failures))
	for _, f := range e.failures {
		parts = append(parts, f.Error())
	}
	return fmt.Sprintf("failed on %d hosts:\n - %s", len(e.failures), strings.Join(parts, "\n - "))
}

// Unwrap exposes every host's error to errors.Is and errors.As.
func (e *HostsError) Unwrap() []error { return e.failures }

// BatchedParallelEach runs each filter on every host in parallel, in groups of batchSize hosts. It completes one group before it starts the next.
// It stops and returns the error if ctx is canceled or a group returns an error.
func (hosts Hosts) BatchedParallelEach(ctx context.Context, batchSize int, filter ...func(context.Context, *Host) error) error {
	for i := 0; i < len(hosts); i += batchSize {
		end := min(i+batchSize, len(hosts))
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("error from context: %w", err)
		}
		if err := hosts[i:end].ParallelEach(ctx, filter...); err != nil {
			return err
		}
	}

	return nil
}
