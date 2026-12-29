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

// Package incusrun is the presentation half of the Dev Incus targets: it drives test/incus
// and formats what that package returns for a terminal. It is separate from test/incus for
// the same reason microvmrun is separate from test/microvm -- the e2e cluster suite imports
// that package and wants the fleet, not a status table.
package incusrun

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/colonel-byte/cargoship/test/incus"
)

// Options is what dev:incusUp was asked for, after its flag defaults have been applied.
type Options struct {
	// Remote is the Incus remote to create the fleet on. Empty means the CLI's current remote.
	Remote string
	// Controllers and Workers are how many Rocky nodes of each role to create.
	Controllers int
	Workers     int
	// UbuntuWorkers run Ubuntu instead of Rocky.
	UbuntuWorkers int
	// CPUs and Memory are per node; zero and empty mean the package defaults.
	CPUs   int
	Memory string
	// StoragePool is the Incus storage pool for the root disks. Empty means the default profile's.
	StoragePool string
}

// Up brings up a fleet and prints what to do with it.
func Up(ctx context.Context, opts Options) error {
	fmt.Printf("Bringing up %d control-plane, %d worker, %d Ubuntu worker node(s)\n",
		opts.Controllers, opts.Workers, opts.UbuntuWorkers)

	fleet, err := incus.Up(ctx, incus.Spec{
		Remote:        opts.Remote,
		Controllers:   opts.Controllers,
		Workers:       opts.Workers,
		UbuntuWorkers: opts.UbuntuWorkers,
		CPUs:          opts.CPUs,
		Memory:        opts.Memory,
		StoragePool:   opts.StoragePool,
	})
	if err != nil {
		return err
	}

	if err := printStatus(fleet.Name, fleet.Remote); err != nil {
		return err
	}
	fmt.Printf("\nInventory: %s\n", fleet.InventoryPath())
	fmt.Printf("Point cargoship at it with:\n  cargoship apply --config %s <package>\n", fleet.InventoryPath())
	fmt.Printf("Take it away with:\n  mage dev:incusDown\n")
	return nil
}

// Down tears a fleet down. An empty fleet name means the default one.
func Down(fleet, remote string) error {
	fmt.Println("Tearing down the Incus fleet")
	if err := incus.Down(fleet, remote, ""); err != nil {
		return err
	}
	fmt.Println("Done; nothing of it is left")
	return nil
}

// List prints a fleet's instances and their states.
func List(fleet, remote string) error {
	return printStatus(fleet, remote)
}

// printStatus writes the status table.
func printStatus(fleet, remote string) error {
	statuses, err := incus.List(fleet, remote)
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "INSTANCE\tSTATE")
	for _, s := range statuses {
		fmt.Fprintf(w, "%s\t%s\n", s.Name, s.State)
	}
	return w.Flush()
}
