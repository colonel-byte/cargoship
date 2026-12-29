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
package distrocfg

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
)

// slowConn is a host whose commands take a while, and end early when their context does.
type slowConn struct {
	takes   time.Duration
	started int
}

func (*slowConn) String() string                { return "kc0" }
func (*slowConn) Protocol() string              { return "fake" }
func (*slowConn) ProtocolName() string          { return "fake" }
func (*slowConn) IPAddress() string             { return "10.0.0.1" }
func (*slowConn) IsConnected() bool             { return true }
func (*slowConn) IsWindows() bool               { return false }
func (*slowConn) Connect(context.Context) error { return nil }
func (*slowConn) Disconnect()                   {}

func (c *slowConn) StartProcess(ctx context.Context, _ string, _ io.Reader, _, _ io.Writer) (protocol.Waiter, error) {
	c.started++
	return waiter(func() error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.takes):
			return nil
		}
	}), nil
}

type waiter func() error

func (w waiter) Wait() error { return w() }

func (c *slowConn) host(t *testing.T) *cluster.Host {
	t.Helper()
	client, err := rig.NewClient(
		rig.WithConnection(c),
		rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
	)
	require.NoError(t, err)
	return &cluster.Host{ClientWithConfig: rig.ClientWithConfig{Client: client}}
}

func TestKubeadmFinishesOnceStarted(t *testing.T) {
	conn := &slowConn{takes: 100 * time.Millisecond}
	host := conn.host(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()

	require.NoError(t, runKubeadm(ctx, host, "kubeadm init"), "the timeout cut off a kubeadm that had started")
	require.Error(t, ctx.Err(), "kubeadm ended before the timeout, so nothing was tested")

	require.ErrorIs(t, runKubeadm(ctx, host, "kubeadm init"), context.DeadlineExceeded)
	require.Equal(t, 1, conn.started, "kubeadm was started after the timeout")
}
