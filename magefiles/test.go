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

//go:build mage
// +build mage

package main

import (
	"os"

	"github.com/colonel-byte/cargoship/magefiles/pkg/testrunner"
	"github.com/magefile/mage/mg"
)

type (
	Test mg.Namespace
)

// EndToEnd runs the whole e2e suite: both the cluster and non-cluster groups.
func (Test) EndToEnd() error {
	if err := testrunner.StopBootlooseContainers(); err != nil {
		return err
	}
	return testrunner.RunE2E(false, "1h", "github.com/colonel-byte/cargoship/test/e2e/...")
}

// EndToEndNonCluster runs the group that needs no cluster: misc and package command groups.
func (Test) EndToEndNonCluster(
	// run against the FIPS 140-3 variant of the binary (defaults to false, the stock-crypto binary)
	fips *bool,
) error {
	return testrunner.RunE2E(fips != nil && *fips, "30m", "github.com/colonel-byte/cargoship/test/e2e/noncluster/...", "-short")
}

// EndToEndCluster runs the full install-command-group suite.
func (Test) EndToEndCluster() error {
	if err := testrunner.StopBootlooseContainers(); err != nil {
		return err
	}
	return testrunner.RunE2ENoBuild("1h", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// EndToEndClusterStage runs the cluster suite stopping at the pre-engine staging boundary.
func (Test) EndToEndClusterStage() error {
	if err := testrunner.StopBootlooseContainers(); err != nil {
		return err
	}
	if err := os.Setenv("CARGOSHIP_E2E_STAGE_ONLY", "1"); err != nil {
		return err
	}
	return testrunner.RunE2ENoBuild("30m", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// EndToEndClusterVM runs the cluster suite against local virtual machines instead of
// containers, which is the only way the SELinux, fapolicyd and firewalld phases are exercised
// as the paths they are rather than as gates that correctly do nothing. Needs KVM; see
// docs/dev/microvm.md. It does not replace EndToEndCluster, whose OS mix covers the
// family-routed branches a single-distribution fleet never reaches.
func (Test) EndToEndClusterVM() error {
	if err := os.Setenv("CARGOSHIP_E2E_BACKEND", "microvm"); err != nil {
		return err
	}
	// rke2 by default, which installs its policy from the rke2-selinux RPM. The k3s examples
	// work on an Enterprise Linux host too: they load the k3s policy module out of the
	// k3s-selinux RPM through spec.config.os.selinux.modules, so CARGOSHIP_E2E_DISTRO=k3s
	// walks the binary install and is the run that exercises a sourced module end to end.
	//
	// An explicit CARGOSHIP_E2E_DISTRO still wins, so this is reproducible on demand.
	if os.Getenv("CARGOSHIP_E2E_DISTRO") == "" {
		if err := os.Setenv("CARGOSHIP_E2E_DISTRO", "rke2"); err != nil {
			return err
		}
	}
	return testrunner.RunE2ENoBuild("1h", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// EndToEndClusterIncus runs the cluster suite against virtual machines on an Incus daemon,
// the incus CLI's current remote or the one named by INCUS_REMOTE. The fleet is mixed-family real VMs, so the SELinux,
// fapolicyd and firewalld paths run for real on hosts that also exercise the dnf/apt and
// firewalld/ufw splits. See docs/dev/e2e-incus.md.
func (Test) EndToEndClusterIncus() error {
	if err := os.Setenv("CARGOSHIP_E2E_BACKEND", "incus"); err != nil {
		return err
	}
	// An explicit CARGOSHIP_E2E_DISTRO still wins.
	if os.Getenv("CARGOSHIP_E2E_DISTRO") == "" {
		if err := os.Setenv("CARGOSHIP_E2E_DISTRO", "k3s"); err != nil {
			return err
		}
	}
	return testrunner.RunE2ENoBuild("3h", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// EndToEndClusterLXC runs the cluster suite against system containers on an Incus daemon, for a change
// that needs a cluster and nothing a virtual machine adds: no SELinux, fapolicyd, firewall or reboot is
// covered. See docs/dev/e2e-incus.md.
func (Test) EndToEndClusterLXC() error {
	for key, value := range map[string]string{
		"CARGOSHIP_E2E_BACKEND":    "incus",
		"CARGOSHIP_E2E_CONTAINERS": "1",
		"CARGOSHIP_E2E_DISTRO":     "rke2",
	} {
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return testrunner.RunE2ENoBuild("2h", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// EndToEndClusterInventory runs the cluster suite against hosts that already exist, named by
// the Cluster document at the given path. Nothing is provisioned and nothing is torn down:
// it changes those hosts and does not change them back. See docs/dev/e2e-external-inventory.md.
func (Test) EndToEndClusterInventory(
	// path to a Cluster document naming the hosts to run against
	inventory string,
) error {
	if err := os.Setenv("CARGOSHIP_E2E_BACKEND", "inventory"); err != nil {
		return err
	}
	if err := os.Setenv("CARGOSHIP_E2E_INVENTORY", inventory); err != nil {
		return err
	}
	return testrunner.RunE2ENoBuild("2h", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// EndToEndClusterDryRun runs only the dry-run walk, which reports over nodes with nothing on
// them and asserts it left them that way. It starts no engine, so it runs against the smaller
// staging cluster and is the fastest way to exercise --dry-run against real hosts.
func (Test) EndToEndClusterDryRun() error {
	if err := testrunner.StopBootlooseContainers(); err != nil {
		return err
	}
	if err := os.Setenv("CARGOSHIP_E2E_STAGE_ONLY", "1"); err != nil {
		return err
	}
	return testrunner.RunE2ENoBuild(
		"30m",
		"github.com/colonel-byte/cargoship/test/e2e/cluster/...",
		"-run", "TestClusterPhases/dryrun",
	)
}

// CleanCluster removes containers left behind by bootloose.
func (Test) CleanCluster() error {
	return testrunner.StopBootlooseContainers()
}

// EndToEndClusterUpgrade runs the cluster suite with the upgrade walk turned on.
func (Test) EndToEndClusterUpgrade() error {
	if err := testrunner.StopBootlooseContainers(); err != nil {
		return err
	}
	if err := os.Setenv("CARGOSHIP_E2E_UPGRADE", "1"); err != nil {
		return err
	}
	return testrunner.RunE2ENoBuild("3h", "github.com/colonel-byte/cargoship/test/e2e/cluster/...")
}

// Unit runs every test suite but the e2e groups, which have runners of their own.
func (Test) Unit() error {
	return testrunner.Unit()
}

// Fuzz replays the fuzz seed corpus.
func (Test) Fuzz() error {
	return testrunner.Fuzz()
}
