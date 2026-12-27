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
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/stretchr/testify/require"
)

func TestHostsWithRuntimeLeavesOutTheUnbootstrapped(t *testing.T) {
	joined := newServiceHost("joined", false, false)
	fresh := newServiceHost("fresh", false, false)
	hosts := cluster.Hosts{joined, fresh}

	bootstrapper := &fakeBootstrapperDistro{bootstrapped: map[string]bool{"joined": true}}
	require.Equal(t, cluster.Hosts{joined}, hostsWithRuntime(hosts, bootstrapper))
	require.Equal(t, hosts, hostsWithRuntime(hosts, fakeServiceDistro{}))
}
