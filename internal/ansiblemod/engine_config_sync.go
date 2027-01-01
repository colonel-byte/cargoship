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

package ansiblemod

import (
	"context"
	"errors"
)

// engineConfigSyncParams is the cargoship_engine_config_sync module's parameter surface.
//
// The names are snake_case because that is what an operator writes in a playbook, while the
// inventory argument keeps the shape `cargoship inventory from-ansible` already reads, so one
// projection of an inventory can be fed to either without being rewritten.
//
// The optional booleans and the integer are pointers so that "the operator said nothing" is a
// different state from "the operator said false". Several of these flags default from the
// cargoship configuration file, and a module that always passed a value would quietly overrule a
// default a team had committed.
type engineConfigSyncParams struct {
	common
	verification
	staging

	// Package is the distro package to synchronise from, the positional argument of the
	// command.
	Package string `json:"package"`

	Concurrency       *int     `json:"concurrency"`
	WorkConcurrency   string   `json:"work_concurrency"`
	NodeReadyInterval string   `json:"node_ready_interval"`
	NodeReadyPasses   *int     `json:"node_ready_passes"`
	LabelNodes        *bool    `json:"label_nodes"`
	AllowDowngrade    *bool    `json:"allow_downgrade"`
	StrictValues      *bool    `json:"strict_values"`
	UpdateKubeconfig  *bool    `json:"update_kubeconfig"`
	Kubeconfig        string   `json:"kubeconfig"`
	SetCurrentContext *bool    `json:"set_current_context"`
	Values            []string `json:"values"`
	Timeout           string   `json:"timeout"`
	ReceiptPath       string   `json:"receipt_path"`

	// Key material is named by path, never by value. A module's parameters are written into the
	// arguments file Ansible leaves on disk, so a password passed by value would be a password
	// written to a file nobody chose the mode of.
	VaultPasswordFile string   `json:"vault_password_file"`
	AgeIdentityFiles  []string `json:"age_identity_file"`
}

// runEngineConfigSync converges engine configuration across the fleet described by an Ansible
// inventory.
func runEngineConfigSync(ctx context.Context, exec Exec, args *Args, resp *Response) error {
	var p engineConfigSyncParams
	if err := args.Params(&p); err != nil {
		return err
	}
	if p.Package == "" {
		return errors.New(`the "package" parameter is required: it is the distro package to synchronise from`)
	}
	if err := p.validate(); err != nil {
		return err
	}

	return runAction(ctx, exec, resp, &p.common, args.Control,
		func(inventory string) []string {
			return buildEngineConfigSyncArgs(&p, inventory, args.Control)
		},
		messages{
			done:  "synchronised engine configuration across the fleet",
			check: "check mode: reported the phases that would run against the fleet",
		})
}

// buildEngineConfigSyncArgs renders the parameters as the command line an operator would have
// typed.
func buildEngineConfigSyncArgs(p *engineConfigSyncParams, inventory string, control Control) []string {
	c := begin("engine-config-sync", []string{p.Package}, inventory, control,
		surface{confirm: true, dryRun: true})

	c.intFlag(flagConcurrency, p.Concurrency)
	c.flag(flagWorkConcurrency, p.WorkConcurrency)
	c.flag(flagNodeReadyInterval, p.NodeReadyInterval)
	c.intFlag(flagNodeReadyPasses, p.NodeReadyPasses)
	c.boolFlag(flagLabelNodes, p.LabelNodes)
	c.boolFlag(flagAllowDowngrade, p.AllowDowngrade)
	c.boolFlag(flagStrictValues, p.StrictValues)
	c.boolFlag(flagUpdateKubeConfig, p.UpdateKubeconfig)
	c.flag(flagKubeConfig, p.Kubeconfig)
	c.boolFlag(flagSetCurrentContext, p.SetCurrentContext)
	c.flag(flagVaultPasswordFile, p.VaultPasswordFile)
	c.repeated(flagAgeIdentityFile, p.AgeIdentityFiles)
	c.repeated(flagValues, p.Values)
	c.flag(flagTimeout, p.Timeout)
	c.flag(flagReceiptPath, p.ReceiptPath)
	c.staging(p.staging)
	c.verify(p.verification)
	p.finish(c, control)

	return c.args()
}
