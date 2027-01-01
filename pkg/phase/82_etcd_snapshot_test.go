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

// fakeSnapshotterDistro records which hosts were asked for what, matching rke2, k3s and upstream.
type fakeSnapshotterDistro struct {
	fakeServiceDistro
	calls   []string
	failFor string
}

func (f *fakeSnapshotterDistro) SaveSnapshot(_ context.Context, h *cluster.Host, name string) (string, error) {
	f.calls = append(f.calls, "save "+name+" on "+h.Hostname)
	return "saved " + name, nil
}

func (f *fakeSnapshotterDistro) ListSnapshots(_ context.Context, h *cluster.Host) (string, error) {
	f.calls = append(f.calls, "list on "+h.Hostname)
	if h.Hostname == f.failFor {
		return "", errors.New("etcd is down")
	}
	return "listing of " + h.Hostname, nil
}

func snapshotCluster() *cluster.Cluster {
	c := &cluster.Cluster{}
	c.Spec.Hosts = cluster.Hosts{
		newServiceHost("kw0", false, true),
		newServiceHost("kc0", true, false),
		newServiceHost("kc1", true, true),
		newServiceHost("kc2", true, true),
	}
	return c
}

func snapshotOutputs(results []SnapshotResult) []string {
	var outputs []string
	for _, r := range results {
		outputs = append(outputs, r.Output)
	}
	return outputs
}

// A save goes to one controller, the first whose engine is running, and to no worker.
func TestEtcdSnapshotSavesOnTheFirstRunningController(t *testing.T) {
	ctx := context.Background()
	d := &fakeSnapshotterDistro{}
	p := &EtcdSnapshot{
		Distro: d,
		Name:   "pre-upgrade",
	}
	require.NoError(t, p.Prepare(ctx, snapshotCluster(), nil))
	require.False(t, p.Changed(), "nothing is saved until the phase has run")
	ctx, sink := WithSnapshotSink(ctx)
	require.NoError(t, p.Run(ctx))
	require.Equal(t, []string{"save pre-upgrade on kc1"}, d.calls)
	require.Equal(t, []string{"saved pre-upgrade"}, snapshotOutputs(p.Results()))
	require.Equal(t, p.Results(), sink.Results())
	require.True(t, p.Changed())
}

func TestEtcdSnapshotSaveNeedsARunningController(t *testing.T) {
	c := &cluster.Cluster{}
	c.Spec.Hosts = cluster.Hosts{newServiceHost("kc0", true, false)}
	p := &EtcdSnapshot{
		Distro: &fakeSnapshotterDistro{},
		Name:   "pre-upgrade",
	}
	require.ErrorIs(t, p.Prepare(context.Background(), c, nil), ErrNoControllers)
}

func TestEtcdSnapshotRejectsABadNameBeforeAnyHost(t *testing.T) {
	d := &fakeSnapshotterDistro{}
	p := &EtcdSnapshot{
		Distro: d,
		Name:   "a;reboot",
	}
	require.ErrorIs(t, p.Prepare(context.Background(), snapshotCluster(), nil), distrocfg.ErrInvalidSnapshotName)
	require.Empty(t, d.calls)
}

// A listing asks every controller, running or not, and one that fails does not hide the others.
func TestEtcdSnapshotListsEveryController(t *testing.T) {
	ctx := context.Background()
	d := &fakeSnapshotterDistro{failFor: "kc1"}
	p := &EtcdSnapshot{
		Distro: d,
		List:   true,
	}
	require.NoError(t, p.Prepare(ctx, snapshotCluster(), nil))
	require.ErrorContains(t, p.Run(ctx), "etcd is down")
	require.Equal(t, []string{"list on kc0", "list on kc1", "list on kc2"}, d.calls)
	require.Equal(t, []string{"listing of kc0", "listing of kc2"}, snapshotOutputs(p.Results()))
	require.False(t, p.Changed(), "a listing changes no host")
}

// An engine with no Snapshotter, which is k0s today, is refused rather than skipped.
func TestEtcdSnapshotRefusesAnEngineWithoutSnapshots(t *testing.T) {
	p := &EtcdSnapshot{
		Distro: fakeServiceDistro{},
		List:   true,
	}
	require.ErrorIs(t, p.Prepare(context.Background(), snapshotCluster(), nil), ErrSnapshotsUnsupported)
}
