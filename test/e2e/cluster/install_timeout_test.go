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

package cluster

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/zarf-dev/zarf/src/pkg/logger"

	apicluster "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/test/incus"
)

// installTimeoutEnvVar turns TestInstallTimeout on. It is off by default because it downloads
// hundreds of packages to test one thing.
const installTimeoutEnvVar = "CARGOSHIP_E2E_INSTALL_TIMEOUT"

// installCase is how one package manager is asked to install a lot, and what it says about itself.
type installCase struct {
	packages string
	// download fetches the packages, so that the interrupt lands on the install and not on a mirror.
	download string
	// count prints how many packages the host has, unfinished ones included.
	count string
	// running prints the package manager's processes.
	running string
	// broken prints what the package database holds that is not whole, and nothing when it is.
	broken string
	// interrupted and resumed are what the log says after the interrupt, and during the second install.
	interrupted string
	resumed     string
}

var installCases = map[string]installCase{ //nolint:gochecknoglobals
	"rocky": {
		packages: "gcc gcc-c++ git make cmake ruby perl php nodejs golang rust java-21-openjdk-devel mariadb-server postgresql-server httpd podman vim-enhanced python3-devel autoconf automake libtool",
		download: "dnf install -y --downloadonly ",
		count:    "rpm -qa | wc -l",
		running:  "pgrep -ax dnf || true",
		broken:   "dnf -q check 2>&1 || true",
		// rpm ignores the interrupt once its transaction has begun.
		interrupted: "is still running on the host",
		resumed:     "waiting for it before installing",
	},
	"ubuntu": {
		packages: "build-essential git cmake ruby perl php nodejs golang rustc default-jdk-headless mariadb-server postgresql apache2 podman imagemagick vim python3-dev autoconf automake libtool",
		download: "apt-get update -q && DEBIAN_FRONTEND=noninteractive apt-get install -y -q --download-only ",
		count:    "dpkg-query -W -f '${db:Status-Abbrev}\\n' | grep -c '^i[^n]'",
		running:  "pgrep -ax 'apt-get|dpkg' || true",
		broken:   "dpkg --audit",
		// apt-get stops, and leaves packages unpacked.
		interrupted: "left packages unconfigured",
		resumed:     "finishing it with dpkg --configure -a",
	},
}

// TestInstallTimeout interrupts a large package install while packages are landing, the way a phase's
// timeout does, and holds the host to being one a second run can finish the install on.
//
// The interrupt waits for the install rather than for a clock, since how long one takes to get going
// depends on the machine. A deadline and a cancel reach the command the same way.
func TestInstallTimeout(t *testing.T) {
	if on, err := strconv.ParseBool(os.Getenv(installTimeoutEnvVar)); err != nil || !on {
		t.Skipf("set %s=1 to interrupt a large package install on two Incus containers", installTimeoutEnvVar)
	}
	t.Setenv("SSH_KNOWN_HOSTS", "")

	fleet, err := incus.Up(t.Context(), incus.Spec{
		Fleet:         withRunID("cargoship-install"),
		Remote:        os.Getenv(incusRemoteEnvVar),
		StoragePool:   os.Getenv(storagePoolEnvVar),
		Controllers:   1,
		UbuntuWorkers: 1,
		Containers:    true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, incus.Down(fleet.Name, fleet.Remote, fleet.Dir)) })

	inv := incus.Inventory(fleet)
	ctx, err := phaseCtx(t.Context())
	require.NoError(t, err)
	manager := &phase.Manager{Config: &inv}
	manager.SetPhases(phase.Phases{&phase.Connect{}, &phase.DetectOS{}})
	require.NoError(t, manager.Run(ctx))
	t.Cleanup(func() { disconnectAll(inv.Spec.Hosts) })

	for i, host := range inv.Spec.Hosts {
		osID := fleet.Nodes[i].OSID
		t.Run(osID, func(t *testing.T) {
			t.Parallel()
			interruptInstall(ctx, t, host, installCases[osID])
		})
	}
}

func interruptInstall(ctx context.Context, t *testing.T, host *apicluster.Host, c installCase) {
	t.Helper()
	ask := func(command string) string {
		out, err := host.SudoExecOutput(command)
		require.NoError(t, err)
		return strings.TrimSpace(out)
	}
	count := func() int {
		n, err := strconv.Atoi(ask(c.count))
		require.NoError(t, err)
		return n
	}

	var logs bytes.Buffer
	ctx = logger.WithContext(ctx, slog.New(slog.NewTextHandler(&logs, nil)))

	require.NoError(t, host.SudoExec(c.download+c.packages))
	before := count()

	installCtx, interrupt := context.WithCancel(ctx)
	defer interrupt()
	installed := make(chan error, 1)
	go func() { installed <- host.Configurer.InstallPackage(installCtx, host, c.packages) }()
	require.Eventually(t, func() bool { return count() >= before+50 }, 5*time.Minute, time.Second, "the install never got going")

	interrupted := time.Now()
	interrupt()
	err := <-installed
	require.ErrorIs(t, err, context.Canceled)
	require.Less(t, time.Since(interrupted), 30*time.Second, "the interrupt did not end the wait for the install")
	t.Logf("%d packages before, %d at the interrupt, still running: %q", before, count(), ask(c.running))
	require.Contains(t, logs.String(), c.interrupted)

	// At once, as an operator would: InstallPackage is what has to cope with what the first one left.
	logs.Reset()
	again := time.Now()
	require.NoError(t, host.Configurer.InstallPackage(ctx, host, c.packages), "a second run could not finish the install")
	t.Logf("the second install took %s, %d packages", time.Since(again).Round(time.Second), count())
	require.Contains(t, logs.String(), c.resumed)
	require.Empty(t, ask(c.broken))
}
