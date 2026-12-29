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

	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	configurer "github.com/colonel-byte/cargoship/types/os"
)

// busyConfigurer is an OS whose package manager never comes free.
type busyConfigurer struct{ configurer.Configurer }

var errBusy = errors.New("another package manager is still running")

func (busyConfigurer) WaitForPackageManager(context.Context, configurer.Host) error { return errBusy }

// Draining needs a kubectl command and fakeServiceDistro has none, so reaching it panics.
func TestUpgradeWaitsForThePackageManagerBeforeTheDrain(t *testing.T) {
	manager := &Manager{Config: &cluster.Cluster{}}
	hosts := cluster.Hosts{&cluster.Host{Configurer: busyConfigurer{}}}

	controllers := &UpgradeController{}
	controllers.manager, controllers.hosts, controllers.Distro = manager, hosts, fakeServiceDistro{}
	require.ErrorIs(t, controllers.Run(t.Context()), errBusy)

	workers := &UpgradeWorkers{WorkerConcurrent: "1"}
	workers.manager, workers.hosts, workers.Distro = manager, hosts, fakeServiceDistro{}
	require.ErrorIs(t, workers.Run(t.Context()), errBusy)
}
