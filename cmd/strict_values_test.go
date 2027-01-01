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

package cmd

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	clusterapi "github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// TestStrictValuesFlagFollowsTheConfig holds every command that loads a package to the same
// seam: it registers --strict-values, and the flag's default is distro.strict_values.
func TestStrictValuesFlagFollowsTheConfig(t *testing.T) {
	original := resolvedConfig.DistroOpts.StrictValues
	t.Cleanup(func() { resolvedConfig.DistroOpts.StrictValues = original })

	for _, tc := range []struct {
		name    string
		command func() *cobra.Command
	}{
		{
			name:    "apply",
			command: newInstallApplyCommand,
		},
		{
			name:    "dev apply",
			command: newDevApplyCommand,
		},
		{
			name:    "prepare",
			command: newInstallPrepareCommand,
		},
		{
			name:    "engine-config-sync",
			command: newInstallEngineConfigSyncCommand,
		},
	} {
		for _, configured := range []bool{true, false} {
			t.Run(tc.name+" with the config at "+strconv.FormatBool(configured), func(t *testing.T) {
				resolvedConfig.DistroOpts.StrictValues = configured

				flag := tc.command().Flags().Lookup(InstallStrictValues)
				require.NotNil(t, flag, "the command loads a package, so it takes --%s", InstallStrictValues)
				require.Equal(t, strconv.FormatBool(configured), flag.DefValue)
			})
		}
	}
}

// TestManagerFromLayoutStrictValues is the other half of that seam, the one path those commands
// share to the manager: the option refuses an unknown cargoship key, and off, the package loads.
func TestManagerFromLayoutStrictValues(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "values.yaml"), []byte("cargoship:\n  foo: true\n"), 0o600))
	pkg := distro.Distro{}
	pkg.Spec.Type = "k3s"
	pkg.Spec.Values.Files = []string{"values.yaml"}

	_, err := managerFromLayout(context.Background(), clusterapi.Cluster{}, layout.NewDistroLayout(dir, pkg), InstallCommon{strictValues: true})
	require.ErrorIs(t, err, distrocfg.ErrUnknownCargoshipValues)
	require.ErrorContains(t, err, ".cargoship.foo")
	require.Equal(t, ExitInvalidInput, ExitCode(err))

	manager, err := managerFromLayout(context.Background(), clusterapi.Cluster{}, layout.NewDistroLayout(dir, pkg), InstallCommon{})
	require.NoError(t, err)
	require.Contains(t, manager.Values, "cargoship")
}
