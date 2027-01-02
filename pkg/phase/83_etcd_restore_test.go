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

package phase

import (
	"context"
	"errors"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/stretchr/testify/require"
)

// fakeRestorerDistro records what each host was asked to do, in order.
type fakeRestorerDistro struct {
	fakeServiceDistro
	calls      []string
	checkErr   error
	stopErrFor string
	restoreErr error
}

func (f *fakeRestorerDistro) CheckSnapshot(_ context.Context, h *cluster.Host, path string) error {
	f.calls = append(f.calls, "check "+path+" on "+h.Hostname)
	return f.checkErr
}

func (f *fakeRestorerDistro) StopDatastore(_ context.Context, h *cluster.Host) error {
	f.calls = append(f.calls, "stop "+h.Hostname)
	if h.Hostname == f.stopErrFor {
		return errors.New("would not stop")
	}
	return nil
}

func (f *fakeRestorerDistro) RestoreSnapshot(_ context.Context, h *cluster.Host, path string) (string, error) {
	f.calls = append(f.calls, "restore "+path+" on "+h.Hostname)
	return "restored", f.restoreErr
}

const testSnapshotPath = "/var/lib/etcd-snapshots/pre-upgrade-kc1-1.db"

func newTestRestore(d distrocfg.Distro, host string, started *[]string) *EtcdRestore {
	return &EtcdRestore{
		Distro:   d,
		Host:     host,
		Snapshot: testSnapshotPath,
		start: func(_ context.Context, h *cluster.Host) error {
			*started = append(*started, h.Hostname)
			return nil
		},
	}
}

// Every controller is stopped, one is restored and started, and no worker is touched.
func TestEtcdRestoreStopsEveryControllerAndRestoresOne(t *testing.T) {
	ctx := context.Background()
	d := &fakeRestorerDistro{}
	var started []string
	p := newTestRestore(d, "kc1", &started)

	require.NoError(t, p.Prepare(ctx, snapshotCluster(), nil))
	require.Equal(t, []string{"check " + testSnapshotPath + " on kc1"}, d.calls, "preparing only checks")
	require.False(t, p.Changed())

	ctx, sink := WithSnapshotSink(ctx)
	require.NoError(t, p.Run(ctx))
	require.Equal(t, []string{
		"check " + testSnapshotPath + " on kc1",
		"stop kc0",
		"stop kc1",
		"stop kc2",
		"restore " + testSnapshotPath + " on kc1",
	}, d.calls)
	require.Equal(t, []string{"kc1"}, started)
	require.True(t, p.Changed())
	require.Equal(t, []string{"restored"}, snapshotOutputs(p.Results()))
	require.Equal(t, p.Results(), sink.Results())
	require.Equal(t, "kc1", p.Restored().Hostname)

	var stopped []string
	for _, h := range p.Stopped() {
		stopped = append(stopped, h.Hostname)
	}
	require.Equal(t, []string{"kc0", "kc2"}, stopped)
}

func TestEtcdRestoreRefusesBeforeStoppingAnything(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		distro   distrocfg.Distro
		host     string
		snapshot string
		want     error
	}{
		{
			name:     "an engine without restore",
			distro:   fakeServiceDistro{},
			host:     "kc1",
			snapshot: testSnapshotPath,
			want:     ErrRestoreUnsupported,
		},
		{
			name:     "a path that is not safe for a shell",
			distro:   &fakeRestorerDistro{},
			host:     "kc1",
			snapshot: "/var/lib/a.db;reboot",
			want:     distrocfg.ErrInvalidSnapshotPath,
		},
		{
			name:     "a host that is not in the configuration",
			distro:   &fakeRestorerDistro{},
			host:     "kc9",
			snapshot: testSnapshotPath,
			want:     ErrRestoreHost,
		},
		{
			name:     "a worker",
			distro:   &fakeRestorerDistro{},
			host:     "kw0",
			snapshot: testSnapshotPath,
			want:     ErrRestoreHost,
		},
		{
			name:     "no host named",
			distro:   &fakeRestorerDistro{},
			host:     "",
			snapshot: testSnapshotPath,
			want:     ErrRestoreHost,
		},
		{
			name: "a snapshot the controller does not hold",
			distro: &fakeRestorerDistro{
				checkErr: distrocfg.ErrNoSnapshotFile,
			},
			host:     "kc1",
			snapshot: testSnapshotPath,
			want:     distrocfg.ErrNoSnapshotFile,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var started []string
			p := newTestRestore(tt.distro, tt.host, &started)
			p.Snapshot = tt.snapshot
			require.ErrorIs(t, p.Prepare(ctx, snapshotCluster(), nil), tt.want)
			require.False(t, p.Changed())
			if d, ok := tt.distro.(*fakeRestorerDistro); ok {
				for _, call := range d.calls {
					require.Contains(t, call, "check ", "only a check may run before a refusal")
				}
			}
		})
	}
}

// A failure once etcd is stopped says the cluster is down, and does not go on to the next step.
func TestEtcdRestoreSaysTheClusterIsDownWhenItFailsPartWay(t *testing.T) {
	ctx := context.Background()

	d := &fakeRestorerDistro{stopErrFor: "kc1"}
	var started []string
	p := newTestRestore(d, "kc2", &started)
	require.NoError(t, p.Prepare(ctx, snapshotCluster(), nil))
	err := p.Run(ctx)
	require.ErrorIs(t, err, ErrRestoreInterrupted)
	require.Equal(t, []string{"check " + testSnapshotPath + " on kc2", "stop kc0", "stop kc1"}, d.calls)
	require.True(t, p.Changed())
	require.Empty(t, started)

	d = &fakeRestorerDistro{restoreErr: errors.New("etcdutl failed")}
	p = newTestRestore(d, "kc2", &started)
	require.NoError(t, p.Prepare(ctx, snapshotCluster(), nil))
	err = p.Run(ctx)
	require.ErrorIs(t, err, ErrRestoreInterrupted)
	require.ErrorContains(t, err, "etcdutl failed")
	require.Equal(t, []string{"restored"}, snapshotOutputs(p.Results()), "the engine's output is kept for a failed restore")
	require.Empty(t, started)
}
