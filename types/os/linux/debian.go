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

package linux

import (
	"context"
	"fmt"
	"strings"

	configurer "github.com/colonel-byte/cargoship/types/os"
	rigos "github.com/k0sproject/rig/v2/os"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// OSKindDebian id
	OSKindDebian = "debian"
)

// Debian provides OS support for Debian systems
type Debian struct {
	configurer.Linux
}

var (
	_ configurer.Configurer           = (*Debian)(nil)
	_ configurer.PackageManagerWaiter = (*Debian)(nil)
)

func init() {
	configurer.RegisterOSModule(
		func(r *rigos.Release) bool {
			return r.ID == OSKindDebian
		},
		func() any {
			return &Debian{}
		},
	)
}

// aptPackageManagers are the processes that hold, or are about to take, the dpkg lock. The daemon of
// unattended-upgrades is not one: it always runs, so aptLockWait covers the upgrades it does.
var aptPackageManagers = []string{"apt", "apt-get", "dpkg"} //nolint:gochecknoglobals

const (
	// aptLockWait has apt-get wait for the dpkg lock for as long as the install may take.
	aptLockWait = "-o DPkg::Lock::Timeout=-1 "
	// dpkgUnfinished prints what an interrupted dpkg left behind, and nothing when it left nothing.
	dpkgUnfinished = "dpkg --audit; ls /var/lib/dpkg/updates"
	// dpkgFinish configures it, keeping config files as InstallPackage does.
	dpkgFinish = "DEBIAN_FRONTEND=noninteractive dpkg --force-confdef --force-confold --configure -a"
)

// finishInterruptedInstall configures the packages an install that was cut off left unpacked, which
// apt-get can otherwise refuse to work around. Failing only warns: apt-get has the last word.
func finishInterruptedInstall(ctx context.Context, h configurer.Host) {
	unfinished, err := h.Sudo().ExecOutputContext(ctx, dpkgUnfinished)
	if err != nil || strings.TrimSpace(unfinished) == "" {
		return
	}
	logger.From(ctx).Warn("an earlier install on the host was interrupted, finishing it with dpkg --configure -a", "host", h)
	if err := h.Sudo().ExecContext(ctx, dpkgFinish); err != nil {
		logger.From(ctx).Warn("failed to finish the interrupted install", "host", h, "error", err)
	}
}

// WaitForPackageManager implements configurer.PackageManagerWaiter
func (c Debian) WaitForPackageManager(ctx context.Context, h configurer.Host) error {
	return waitForPackageManager(ctx, h, aptPackageManagers)
}

// InstallPackage installs packages via apt-get, once no other package manager is running
func (c Debian) InstallPackage(ctx context.Context, h configurer.Host, s ...string) error {
	if err := c.WaitForPackageManager(ctx, h); err != nil {
		return err
	}
	finishInterruptedInstall(ctx, h)

	sudo := h.Sudo()
	if err := sudo.ExecContext(ctx, "apt-get update"); err != nil {
		return fmt.Errorf("failed to update apt cache: %w", err)
	}
	// noninteractive does not reach dpkg's own prompt, so keep a config file cargoship already wrote, as rpm does.
	if err := sudo.ExecContext(ctx, "DEBIAN_FRONTEND=noninteractive apt-get install -y -q "+aptLockWait+"-o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold "+strings.Join(s, " ")); err != nil {
		if ctx.Err() != nil {
			checkCtx, cancel := afterInterrupt(ctx)
			defer cancel()
			warnStillInstalling(checkCtx, h, aptPackageManagers)
			if unfinished, err := sudo.ExecOutputContext(checkCtx, dpkgUnfinished); err == nil && strings.TrimSpace(unfinished) != "" {
				logger.From(ctx).Warn("the interrupted install left packages unconfigured on the host, the next run finishes them", "host", h)
			}
		}
		return fmt.Errorf("failed to install packages: %w", err)
	}
	return nil
}

// UninstallPackage uninstalls packages via apt-get, including the ones cargoship put on hold itself
func (c Debian) UninstallPackage(h configurer.Host, s ...string) error {
	if err := h.Sudo().Exec("DEBIAN_FRONTEND=noninteractive apt-get remove -y -q --allow-change-held-packages " + strings.Join(s, " ")); err != nil {
		return fmt.Errorf("failed to remove packages: %w", err)
	}
	return nil
}

// PreferredFirewall reports that Debian ships ufw as its firewall front end. Ubuntu inherits it.
func (c Debian) PreferredFirewall() string {
	return configurer.FirewallUFW
}
