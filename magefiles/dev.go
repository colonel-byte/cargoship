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
	"context"
	"fmt"
	"os"

	"github.com/colonel-byte/cargoship/magefiles/pkg/devtools/dnfpins"
	"github.com/colonel-byte/cargoship/magefiles/pkg/devtools/incusrun"
	"github.com/colonel-byte/cargoship/magefiles/pkg/devtools/microvmrun"
	"github.com/colonel-byte/cargoship/magefiles/pkg/devtools/osv"
	"github.com/colonel-byte/cargoship/magefiles/pkg/e2ewatch"
	"github.com/colonel-byte/cargoship/magefiles/pkg/util"
	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
	"github.com/oras-project/oras-go/v3/registry/remote"
	"github.com/oras-project/oras-go/v3/registry/remote/auth"
	"github.com/oras-project/oras-go/v3/registry/remote/credentials"
)

type (
	Dev mg.Namespace
)

// Clean removes build artifacts
func (Dev) Clean() error {
	return util.CleanBuild()
}

// Tidy just runs the module tidy
func (Dev) Tidy() error {
	fmt.Println("Running tidy")
	return sh.RunV(
		"go",
		"mod",
		"tidy",
	)
}

// Vendor runs the module vendor and then writes the osv-scanner overrides back into the tree it
// just recreated. See magefiles/vendor-osv.go for what those are and why they cannot live
// anywhere else; Dev.VerifyVendor is the check that they are still there.
func (d Dev) Vendor() error {
	if err := d.Tidy(); err != nil {
		return err
	}

	fmt.Println("Running vendor")

	if err := sh.RunV(
		"go",
		"mod",
		"vendor",
	); err != nil {
		return err
	}

	return d.WriteOSVOverrides()
}

// CheckTables checks that every Markdown table in the tree is padded the way the style guide
// in AGENTS.md requires, and prints the expected form of each line that is not. The root
// AGENTS.md (and CLAUDE.md, the symlink to it) are exempt.
func (Dev) CheckTables() error {
	fmt.Println("Checking markdown table padding")
	return util.CheckRepoMarkdownTables()
}

// Digest simple returns the digest of an image, mostly for testing
func (Dev) Digest(ctx context.Context) error {
	// ORAS v3 detects the native credential store by default.
	store, err := credentials.NewStoreFromDocker(credentials.StoreOptions{})
	if err != nil {
		return err
	}

	repo, err := remote.NewRepository("docker.io/library/alpine")
	if err != nil {
		return err
	}

	repo.Registry.Client = &auth.Client{CredentialFunc: remote.NewCredentialFunc(store)}

	desc, err := repo.Resolve(ctx, "latest")
	if err != nil {
		return err
	}

	fmt.Print(desc.Digest)

	return nil
}

// DnfPins queries the AlmaLinux 10 RPM repodata over HTTP and updates the pinned
// versions of packages installed via dnf/microdnf in containers/ubi/Dockerfile,
// containers/ansible/Dockerfile, and .goreleaser.yaml.
func (Dev) DnfPins(ctx context.Context) error {
	fmt.Println("Querying AlmaLinux 10 repodata for latest package versions...")
	pins, err := dnfpins.QueryLatestAlmaLinuxPackages(ctx)
	if err != nil {
		return fmt.Errorf("querying AlmaLinux packages: %w", err)
	}

	fmt.Printf("Discovered versions:\n  ansible-core:    %s\n  bash-completion: %s\n",
		pins.AnsibleCore, pins.BashCompletion)

	if err := dnfpins.UpdateDockerfileAnsiblePins(dnfpins.AnsibleDockerfilePath, pins.AnsibleCore, pins.BashCompletion); err != nil {
		return fmt.Errorf("updating %s: %w", dnfpins.AnsibleDockerfilePath, err)
	}
	fmt.Printf("Updated %s\n", dnfpins.AnsibleDockerfilePath)

	if err := dnfpins.UpdateDockerfileUbiPins(dnfpins.UbiDockerfilePath, pins.BashCompletion); err != nil {
		return fmt.Errorf("updating %s: %w", dnfpins.UbiDockerfilePath, err)
	}
	fmt.Printf("Updated %s\n", dnfpins.UbiDockerfilePath)

	if err := dnfpins.UpdateGoreleaserDnfPins(dnfpins.GoreleaserConfigPath, pins); err != nil {
		return fmt.Errorf("updating %s: %w", dnfpins.GoreleaserConfigPath, err)
	}
	fmt.Printf("Updated %s\n", dnfpins.GoreleaserConfigPath)

	return nil
}

// VMImage fetches and verifies a base image the VM fleet runs, without starting anything.
//
// `-image=all` fetches every guest the fleet knows. They are several hundred megabytes each,
// so the default is the one a fleet uses unless asked otherwise.
func (Dev) VMImage(
	ctx context.Context,
	// guest to fetch: rocky, rocky9, ubuntu, or all (default rocky)
	image *string,
) error {
	return microvmrun.Image(ctx, stringOr(image, "rocky"))
}

// VMUp brings up a local Enterprise Linux VM fleet and writes a Cluster inventory pointing
// at it, so that the phases a container cannot exercise - SELinux, fapolicyd, firewalld, the
// *-selinux RPM scriptlets - can be run against a real kernel. See docs/dev/microvm.md.
//
// Infra nodes join as workers; what makes them infra is a profile of their own, which the
// LabelNodes phase turns into a node-role.kubernetes.io/infra label.
//
// The fleet is Rocky unless asked otherwise. The two Ubuntu counts are how the branches a
// single-distribution fleet cannot reach get exercised - the APT upload phase, the ufw
// backend, and the SELinux and fapolicyd gates correctly doing nothing. An rke2
// package reaches an Ubuntu node as its tarball rather than as RPMs, and the node joins.
func (Dev) VMUp(
	ctx context.Context,
	// control-plane nodes (default 1)
	control *int,
	// worker nodes (default 2)
	worker *int,
	// infra nodes, which join as workers under an infra profile (default 0)
	infra *int,
	// Ubuntu control-plane nodes, instead of Rocky (default 0)
	ubuntuControl *int,
	// Ubuntu worker nodes, instead of Rocky (default 0)
	ubuntuWorker *int,
	// Rocky 9 worker nodes, instead of Rocky 10 (default 0)
	rocky9Worker *int,
	// engine the fleet is prepared for, k3s, rke2, upstream or k0s (default k3s)
	distro *string,
	// memory per node in MiB (default 4096)
	memory *int,
	// vCPUs per node (default 2)
	cpus *int,
) error {
	return microvmrun.Up(ctx, microvmrun.Options{
		Controllers:       intOr(control, 1),
		Workers:           intOr(worker, 2),
		Infra:             intOr(infra, 0),
		UbuntuControllers: intOr(ubuntuControl, 0),
		UbuntuWorkers:     intOr(ubuntuWorker, 0),
		Rocky9Workers:     intOr(rocky9Worker, 0),
		Distro:            stringOr(distro, "k3s"),
		MemoryMiB:         intOr(memory, 0),
		CPUs:              intOr(cpus, 0),
	})
}

// VMDown tears a VM fleet down and removes its state, leaving the cached base image.
//
// The fleet name matters when the e2e suite has been run: CARGOSHIP_E2E_BACKEND=microvm brings
// up a fleet called "e2e", which dev:vmUp's "dev" fleet does not cover. A run killed before
// its teardown leaves that one behind, and `-fleet=e2e` is how to remove it.
func (Dev) VMDown(
	// fleet to tear down (default dev)
	fleet *string,
) error {
	return microvmrun.Down(stringOr(fleet, ""))
}

// VMList prints a VM fleet's nodes and whether each is running.
func (Dev) VMList(
	// fleet to list (default dev)
	fleet *string,
) error {
	return microvmrun.List(stringOr(fleet, ""))
}

// VMShell opens a shell on one node of a VM fleet: `mage dev:vmShell kc0`.
func (Dev) VMShell(
	ctx context.Context,
	// node to connect to
	node string,
	// fleet the node belongs to (default dev)
	fleet *string,
) error {
	return microvmrun.SSH(ctx, stringOr(fleet, ""), node)
}

// IncusUp brings up a mixed-family VM fleet on an Incus daemon - the incus CLI's
// current remote, or the one named with -remote - and writes a Cluster inventory pointing at
// it. It is the fleet that is both real VMs (SELinux, fapolicyd, firewalld) and mixed OS
// families. See docs/dev/e2e-incus.md.
func (Dev) IncusUp(
	ctx context.Context,
	// Incus remote to create the fleet on (default the incus CLI's current remote)
	remote *string,
	// Rocky control-plane nodes (default 1)
	control *int,
	// Rocky worker nodes (default 1)
	worker *int,
	// Ubuntu worker nodes (default 1)
	ubuntuWorker *int,
	// memory per node in Incus syntax (default 4GiB)
	memory *string,
	// vCPUs per node (default 2)
	cpus *int,
	// Incus storage pool for the root disks (default the default profile's)
	storage *string,
) error {
	return incusrun.Up(ctx, incusrun.Options{
		Remote:        stringOr(remote, ""),
		Controllers:   intOr(control, 1),
		Workers:       intOr(worker, 1),
		UbuntuWorkers: intOr(ubuntuWorker, 1),
		Memory:        stringOr(memory, ""),
		CPUs:          intOr(cpus, 0),
		StoragePool:   stringOr(storage, ""),
	})
}

// IncusDown tears an Incus fleet down and removes its local state. The fleet name matters
// when the e2e suite has been run: CARGOSHIP_E2E_BACKEND=incus brings up the default
// "cargoship-e2e" fleet, which is also what this removes by default.
func (Dev) IncusDown(
	// Incus remote the fleet is on (default the incus CLI's current remote)
	remote *string,
	// fleet to tear down (default cargoship-e2e)
	fleet *string,
) error {
	return incusrun.Down(stringOr(fleet, ""), stringOr(remote, ""))
}

// IncusList prints an Incus fleet's instances and their states.
func (Dev) IncusList(
	// Incus remote the fleet is on (default the incus CLI's current remote)
	remote *string,
	// fleet to list (default cargoship-e2e)
	fleet *string,
) error {
	return incusrun.List(stringOr(fleet, ""), stringOr(remote, ""))
}

// E2EWatch shows how far each cluster e2e run has got, in every worktree of this repository.
func (Dev) E2EWatch(
	ctx context.Context,
	// tui, plain, json or once (default tui on a terminal, plain otherwise)
	view *string,
) error {
	return e2ewatch.Watch(ctx, stringOr(view, ""), os.Stdout)
}

// WriteOSVOverrides writes every override into vendor/.
func (Dev) WriteOSVOverrides() error {
	return osv.WriteOverrides()
}

// VerifyVendor checks that vendor/ contains all required overrides and no uncovered manifests.
func (Dev) VerifyVendor() error {
	return osv.VerifyVendor()
}

// intOr is the value of an optional mage argument, or def when it was not given. Mage passes
// an unset optional argument as a nil pointer.
func intOr(v *int, def int) int {
	if v == nil {
		return def
	}
	return *v
}

// stringOr is the string equivalent. An argument given as -distro= with nothing after it
// arrives as an empty string rather than nil, which is a typo and not a request for the
// default, so it is left to microvm.Spec.Normalize to reject.
func stringOr(v *string, def string) string {
	if v == nil {
		return def
	}
	return *v
}
