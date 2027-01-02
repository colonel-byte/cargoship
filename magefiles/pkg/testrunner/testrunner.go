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

// Package testrunner implements runners for end-to-end and fuzz test suites.
package testrunner

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/colonel-byte/cargoship/magefiles/pkg/build"
	"github.com/colonel-byte/cargoship/magefiles/pkg/e2ewatch"
	"github.com/magefile/mage/sh"
)

// FIPSEnv tells the suites that the binary under test is the FIPS 140-3 variant.
const FIPSEnv = "CARGOSHIP_E2E_FIPS"

// RunE2E builds the binary the suite drives, as the FIPS variant when fips is set, then runs
// go test against pkg.
func RunE2E(fips bool, timeout string, pkg string, extra ...string) error {
	if err := build.Binary(runtime.GOOS, runtime.GOARCH, fips); err != nil {
		return err
	}
	if fips {
		if err := os.Setenv(FIPSEnv, "1"); err != nil {
			return err
		}
	}
	return RunE2ENoBuild(timeout, pkg, extra...)
}

// RunE2ENoBuild runs go test against pkg with the temporary directory configured for e2e suites.
func RunE2ENoBuild(timeout string, pkg string, extra ...string) error {
	e2eTmpDir, err := filepath.Abs(filepath.Join(build.BuildDir, "tmp"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(e2eTmpDir, 0o755); err != nil {
		return err
	}
	env := map[string]string{
		"CARGOSHIP_E2E_TMPDIR": e2eTmpDir,
		"TMPDIR":               e2eTmpDir,
	}
	args := append([]string{"test", "-timeout=" + timeout, pkg, "-count=1"}, extra...)
	// Only the cluster suite alone is recorded: -json interleaves the output of several packages.
	if !strings.Contains(pkg, "/e2e/cluster") {
		return sh.RunWithV(env, "go", append(args, "-v")...)
	}
	rec, err := e2ewatch.NewRecorder(e2ewatch.LogDir, runName(), cmp.Or(os.Getenv("CARGOSHIP_E2E_DISTRO"), "k3s"), os.Stdout)
	if err != nil {
		return err
	}
	_, err = sh.Exec(env, rec, os.Stderr, "go", append(args, "-json")...)
	rec.Close(err != nil)
	return err
}

// runName is what tells runs going at once apart: the backend, and the ID when there is one.
func runName() string {
	name := cmp.Or(os.Getenv("CARGOSHIP_E2E_BACKEND"), "bootloose")
	if id := os.Getenv("CARGOSHIP_E2E_ID"); id != "" {
		name += "-" + id
	}
	return name
}

// StopBootlooseContainers force-removes leftover bootloose containers.
func StopBootlooseContainers() error {
	ids, err := sh.Output("docker", "ps", "-aq", "--filter", "label=io.k0sproject.bootloose.owner=bootloose")
	if err != nil {
		return err
	}
	ids = strings.TrimSpace(ids)
	if ids == "" {
		return nil
	}
	fmt.Println("Removing leftover bootloose containers")
	return sh.RunV("docker", append([]string{"rm", "-fv"}, strings.Fields(ids)...)...)
}

// Unit runs go test over every package except the e2e suites under test/, which need Docker
// and runners of their own. Those are driven by Test.EndToEnd* instead.
func Unit() error {
	out, err := sh.Output("go", "list", "./...")
	if err != nil {
		return err
	}

	// test/e2e/ rather than test/: the suites under test/e2e/ have runners of their own, but
	// test/ also holds the shared harness - the root test package and test/microvm - whose unit
	// tests need no fleet and belong here. Excluding all of test/ dropped them silently, which
	// reads as a green unit job rather than as missing coverage.
	const e2ePrefix = "github.com/colonel-byte/cargoship/test/e2e/"
	var pkgs []string
	for _, pkg := range strings.Fields(out) {
		if strings.HasPrefix(pkg, e2ePrefix) {
			continue
		}
		pkgs = append(pkgs, pkg)
	}
	if len(pkgs) == 0 {
		return fmt.Errorf("go list ./... returned no packages to test")
	}

	return sh.RunV("go", append([]string{"test", "-count=1"}, pkgs...)...)
}

// Fuzz replays the fuzz seed corpus under fuzz/...
func Fuzz() error {
	return sh.RunV("go", "test", "-count=1", "./fuzz/...")
}
