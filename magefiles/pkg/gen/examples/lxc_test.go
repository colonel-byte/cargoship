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

package examples

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/colonel-byte/cargoship/internal/cfg"
	"github.com/colonel-byte/cargoship/pkg/distrogen"
	"github.com/colonel-byte/cargoship/pkg/helmvalues"
	"github.com/stretchr/testify/require"
)

// Hardening added to the shared rke2 template later has to stay out of the LXC flavor, and a
// host-wide sysctl in it fails the apply.
func TestLXCFlavorCarriesNoHardening(t *testing.T) {
	spec, err := exampleDistroByName("rke2")
	require.NoError(t, err)

	var flavor exampleFlavor
	for _, f := range spec.flavors {
		if f.lxc {
			flavor = f
		}
	}
	require.True(t, flavor.lxc, "no LXC flavor is declared")

	v, err := newExampleVersion("v1.37.4+rke2r1", spec, flavor, emptyShasums())
	require.NoError(t, err)

	digest := strings.Repeat("a", 64)
	rendered, err := distrogen.Render(
		[]distrogen.File{{Template: filepath.Join(repoRoot, spec.template), Name: "distro.yaml"}},
		v,
		helmvalues.WithFuncs(template.FuncMap{
			"sha256":       func(string) string { return digest },
			"sha256member": func(string, string) string { return digest },
		}),
	)
	require.NoError(t, err)
	require.Len(t, rendered, 1)

	dis, err := cfg.Parse(context.Background(), rendered[0].Content)
	require.NoError(t, err)

	engine := dis.Spec.Config.Engine
	require.NotContains(t, engine, "audit")
	require.NotContains(t, engine, "podSecurity")
	config := engine.DigMapping("config")
	for _, key := range []string{
		"profile",
		"protect-kernel-defaults",
		"selinux",
		"kube-apiserver-arg",
		"kube-controller-manager-arg",
		"kube-scheduler-arg",
	} {
		require.NotContains(t, config, key)
	}

	require.Empty(t, dis.Spec.Config.OS.FAPolicyd)
	require.True(t, dis.Spec.Config.OS.SELinux.IsZero())
	require.NotEmpty(t, dis.Spec.Config.OS.Files)
	for _, f := range dis.Spec.Config.OS.Files {
		require.Equal(t, "binary", f.Selector.Package, "the rke2 RPMs require rke2-selinux")
	}
	require.NotEmpty(t, dis.Spec.Config.OS.Sysctl)
	for key := range dis.Spec.Config.OS.Sysctl {
		require.Regexp(t, `^net\.ipv[46]\.`, key, "not writable from inside a container")
	}
}
