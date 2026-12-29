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
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/types/distrocfg"
	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"
)

// kubectlDistro is a Distro whose kubectl command is the bare word and its arguments.
type kubectlDistro struct {
	fakeServiceDistro
}

func (kubectlDistro) KubectlCmdf(_ *cluster.Host, _, format string, args ...any) string {
	return "kubectl " + fmt.Sprintf(format, args...)
}

func (kubectlDistro) DesiredFiles(context.Context, *cluster.Host, cluster.RuntimeMeta, distro.Distro) (map[string]distrocfg.DesiredFile, error) {
	return nil, nil
}

// fakeKubectl is a connection that records the kubectl commands run through it and answers them.
type fakeKubectl struct {
	nodes string
	fail  string
	// notReady is a node that never reports Ready.
	notReady string
	// mu guards ran, since a phase asks about several nodes at once.
	mu  sync.Mutex
	ran []string
}

func (*fakeKubectl) String() string                { return "fake" }
func (*fakeKubectl) Protocol() string              { return "fake" }
func (*fakeKubectl) ProtocolName() string          { return "fake" }
func (*fakeKubectl) IPAddress() string             { return "10.0.0.1" }
func (*fakeKubectl) IsConnected() bool             { return true }
func (*fakeKubectl) IsWindows() bool               { return false }
func (*fakeKubectl) Connect(context.Context) error { return nil }
func (*fakeKubectl) Disconnect()                   {}
func (*fakeKubectl) Wait() error                   { return nil }

func (f *fakeKubectl) StartProcess(_ context.Context, command string, _ io.Reader, stdout, _ io.Writer) (protocol.Waiter, error) {
	_, kubectl, ok := strings.Cut(command, "kubectl ")
	if !ok {
		return f, nil
	}
	f.mu.Lock()
	f.ran = append(f.ran, kubectl)
	f.mu.Unlock()
	if f.fail != "" && strings.Contains(kubectl, f.fail) {
		return nil, errors.New("fakeKubectl: " + kubectl)
	}
	reply := ""
	switch {
	case strings.HasPrefix(kubectl, "get nodes"):
		reply = f.nodes
	case f.notReady != "" && strings.HasPrefix(kubectl, "get node ") && strings.Contains(kubectl, f.notReady):
		reply = "False"
	case strings.HasPrefix(kubectl, "get node "):
		reply = "True"
	}
	_, err := io.WriteString(stdout, reply)
	return f, err
}

// namedKubectl is the connection of one host, since node names are looked up by how a host prints.
type namedKubectl struct {
	*fakeKubectl
	name string
}

func (n *namedKubectl) String() string { return n.name }

func (f *fakeKubectl) connect(t *testing.T, h *cluster.Host) *cluster.Host {
	t.Helper()
	client, err := rig.NewClient(
		rig.WithConnection(&namedKubectl{fakeKubectl: f, name: h.Hostname}),
		rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
	)
	require.NoError(t, err)
	h.Client = client
	return h
}

// changes are the commands that ran, short of the reads.
func (f *fakeKubectl) changes() []string {
	var out []string
	for _, c := range f.ran {
		if !strings.HasPrefix(c, "get ") {
			out = append(out, strings.Trim(c, "'"))
		}
	}
	return out
}

func resumeManager(hosts ...*cluster.Host) *Manager {
	return &Manager{
		Config:    &cluster.Cluster{Spec: cluster.Spec{Hosts: hosts}},
		Timeout:   50 * time.Millisecond,
		NodeReady: NodeReady{Interval: time.Millisecond, Passes: 1},
	}
}

func TestADrainedNodeIsMarkedUntilItIsUncordoned(t *testing.T) {
	kubectl := &fakeKubectl{}
	leader := kubectl.connect(t, newServiceHost("c1", true, true))
	p := &GenericPhase{}
	p.SetManager(resumeManager(leader))

	require.NoError(t, p.drainClusterNode(t.Context(), leader, kubectlDistro{}, "w1"))
	require.Equal(t, []string{
		"annotate --overwrite node w1 cargoship.colonel-byte.dev/drained=true",
		"drain --delete-emptydir-data --ignore-daemonsets --disable-eviction w1",
	}, kubectl.changes())

	kubectl.ran = nil
	require.NoError(t, uncordonClusterNode(t.Context(), leader, kubectlDistro{}, "w1"))
	require.Equal(t, []string{
		"uncordon w1",
		"annotate node w1 cargoship.colonel-byte.dev/drained-",
	}, kubectl.changes())

	kubectl.ran = nil
	kubectl.fail = "uncordon"
	require.Error(t, uncordonClusterNode(t.Context(), leader, kubectlDistro{}, "w1"))
	require.Equal(t, []string{"uncordon w1"}, kubectl.changes(), "a node still cordoned lost its mark")
}

func TestUncordonDrained(t *testing.T) {
	// w1 was drained by cargoship, w2 cordoned by an operator, and gone is not in the config.
	kubectl := &fakeKubectl{nodes: `{"items": [
		{"metadata": {"name": "c1"}},
		{"metadata": {"name": "node-1", "annotations": {"cargoship.colonel-byte.dev/drained": "true"}},
		 "status": {"addresses": [{"address": "10.0.0.11"}]}},
		{"metadata": {"name": "w2"}, "spec": {"unschedulable": true}},
		{"metadata": {"name": "gone", "annotations": {"cargoship.colonel-byte.dev/drained": "true"}}}
	]}`}
	leader := kubectl.connect(t, newServiceHost("c1", true, true))
	w1 := newServiceHost("w1", false, true)
	w1.PrivateAddress = "10.0.0.11"
	w2 := newServiceHost("w2", false, true)

	p := &UncordonDrained{Distro: kubectlDistro{}}
	p.SetManager(resumeManager(leader, w1, w2))
	require.NoError(t, p.Prepare(t.Context(), nil, nil))
	require.NoError(t, p.Run(t.Context()))
	require.Equal(t, []string{
		"uncordon node-1",
		"annotate node node-1 cargoship.colonel-byte.dev/drained-",
	}, kubectl.changes())
}

func TestUncordonDrainedRefusesAStoppedEngine(t *testing.T) {
	kubectl := &fakeKubectl{nodes: `{"items": []}`}
	leader := kubectl.connect(t, newServiceHost("c1", true, true))
	stopped := newServiceHost("w1", false, false)
	stopped.Metadata.DistroVersion = "v1.36.0"

	p := &UncordonDrained{Distro: kubectlDistro{}}
	p.SetManager(resumeManager(leader, stopped))
	require.NoError(t, p.Prepare(t.Context(), nil, nil))
	err := p.Run(t.Context())
	require.ErrorIs(t, err, ErrEngineStopped)
	require.ErrorContains(t, err, stopped.String())
}

// startableService is a service that runs once started, unless it is broken.
type startableService struct {
	fakeServiceState
	broken  bool
	started chan string
}

func (s *startableService) ServiceIsRunning(context.Context, string) bool {
	return !s.broken && len(s.started) > 0
}

func (s *startableService) StartService(_ context.Context, service string) error {
	s.started <- service
	return nil
}

func TestStartStoppedEngines(t *testing.T) {
	// The logs of a service that does not start are saved here.
	config.CommonOptions.CachePath = t.TempDir()
	services := map[string]*startableService{}
	host := func(name string, controller, installed, broken bool) *cluster.Host {
		h := newServiceHost(name, controller, false)
		if installed {
			h.Metadata.DistroVersion = "v1.36.0"
		}
		services[name] = &startableService{
			broken:  broken,
			started: make(chan string, 1),
		}
		h.SetServices(services[name])
		return (&fakeKubectl{}).connect(t, h)
	}

	p := &StartStoppedEngines{Distro: fakeServiceDistro{}}
	p.SetManager(resumeManager(
		newServiceHost("running", true, true),
		host("controller", true, true, false),
		host("worker", false, true, false),
		host("fresh", false, false, false),
		host("broken", false, true, true),
	))
	require.NoError(t, p.Prepare(t.Context(), nil, nil))
	require.True(t, p.ShouldRun())
	require.NoError(t, p.Run(t.Context()), "a broken engine has to be left for a later phase to fix")

	require.Equal(t, "control-service", <-services["controller"].started)
	require.Equal(t, "worker-service", <-services["worker"].started)
	require.Equal(t, "worker-service", <-services["broken"].started)
	require.Empty(t, services["fresh"].started, "a host that never joined is not this phase's to start")
}

// TestStoppedEngineDoesNotHoldTheRun has an engine that never starts, under a timeout of an hour.
func TestStoppedEngineDoesNotHoldTheRun(t *testing.T) {
	config.CommonOptions.CachePath = t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		h := newServiceHost("broken", false, false)
		h.Metadata.DistroVersion = "v1.36.0"
		h.SetServices(&startableService{
			broken:  true,
			started: make(chan string, 1),
		})
		manager := resumeManager((&fakeKubectl{}).connect(t, h))
		manager.Timeout = time.Hour
		p := &StartStoppedEngines{Distro: fakeServiceDistro{}}
		p.SetManager(manager)
		require.NoError(t, p.Prepare(t.Context(), nil, nil))

		start := time.Now()
		require.NoError(t, p.Run(t.Context()))
		require.Equal(t, stoppedEngineTimeout, time.Since(start))
	})
}
