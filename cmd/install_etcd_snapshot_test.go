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
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/pkg/phase"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

// TestEtcdSnapshotRefusesBeforeConnecting covers the two refusals that must cost no connection:
// the config here is an empty file, so reaching the loader would fail with a different error.
func TestEtcdSnapshotRefusesBeforeConnecting(t *testing.T) {
	config := filepath.Join(t.TempDir(), "cluster.yaml")
	require.NoError(t, os.WriteFile(config, nil, 0o600))

	tests := []struct {
		name    string
		opts    installEtcdSnapshotOptions
		wantErr error
	}{
		{
			name: "k0s save",
			opts: installEtcdSnapshotOptions{
				distro: "k0s",
				name:   "pre-upgrade",
			},
			wantErr: phase.ErrSnapshotsUnsupported,
		},
		{
			name: "k0s ls",
			opts: installEtcdSnapshotOptions{
				distro: "k0s",
				list:   true,
			},
			wantErr: phase.ErrSnapshotsUnsupported,
		},
		{
			name: "a name that would reach a shell",
			opts: installEtcdSnapshotOptions{
				distro: "rke2",
				name:   "pre upgrade; reboot",
			},
			wantErr: distrocfg.ErrInvalidSnapshotName,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.config = config
			var out bytes.Buffer
			err := tt.opts.run(context.Background(), &out)
			require.ErrorIs(t, err, tt.wantErr)
			require.Empty(t, out.String())
		})
	}
}

// TestEtcdSnapshotCommandShape pins what the owner decided: two subcommands, a --name that
// defaults, and no --confirm on either.
func TestEtcdSnapshotCommandShape(t *testing.T) {
	save := newInstallEtcdSnapshotSaveCommand()
	require.Equal(t, "on-demand", save.Flags().Lookup(InstallSnapshotName).DefValue)
	require.Nil(t, save.Flags().Lookup(InstallConfirm))

	ls := newInstallEtcdSnapshotLsCommand()
	require.Nil(t, ls.Flags().Lookup(InstallSnapshotName))
	require.Nil(t, ls.Flags().Lookup(InstallConfirm))

	var names []string
	for _, sub := range newInstallEtcdSnapshotCommand().Commands() {
		names = append(names, sub.Name())
	}
	require.Equal(t, []string{"ls", "save"}, names)
	require.Equal(t, []string{"etcd"}, newInstallEtcdSnapshotCommand().Aliases, "`cargoship etcd save` is the short form")
}

func TestPrintSnapshotResults(t *testing.T) {
	var out bytes.Buffer
	printSnapshotResults(&out, []phase.SnapshotResult{
		{
			Host:   "kc0",
			Output: "a.db\nb.db\n",
		},
		{
			Host:   "kc1",
			Output: "",
		},
	})
	require.Equal(t, "==> kc0 <==\na.db\nb.db\n\n==> kc1 <==\n\n\n", out.String())
}
