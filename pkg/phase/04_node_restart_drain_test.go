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
package phase

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/retry"
	"github.com/colonel-byte/cargoship/types/distrocfg"
)

// slowConn is a host whose drain takes a while, and ends early when its context does.
type slowConn struct {
	takes time.Duration
}

func (*slowConn) String() string                { return "kc0" }
func (*slowConn) Protocol() string              { return "fake" }
func (*slowConn) ProtocolName() string          { return "fake" }
func (*slowConn) IPAddress() string             { return "10.0.0.1" }
func (*slowConn) IsConnected() bool             { return true }
func (*slowConn) IsWindows() bool               { return false }
func (*slowConn) Connect(context.Context) error { return nil }
func (*slowConn) Disconnect()                   {}

func (c *slowConn) StartProcess(ctx context.Context, command string, _ io.Reader, _, _ io.Writer) (protocol.Waiter, error) {
	if !strings.Contains(command, " drain ") {
		return waiter(func() error { return nil }), nil
	}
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

func TestDrainIsOnlyCutOffByATimeoutThatWasSet(t *testing.T) {
	defaultTimeout := retry.DefaultTimeout
	retry.DefaultTimeout = 10 * time.Millisecond
	t.Cleanup(func() { retry.DefaultTimeout = defaultTimeout })

	drain := func(ctx context.Context, timeout time.Duration) error {
		conn := &slowConn{takes: 100 * time.Millisecond}
		p := &GenericPhase{manager: &Manager{Timeout: timeout}}
		return p.drainClusterNode(ctx, conn.host(t), &distrocfg.RKE2{}, "kw0")
	}
	require.NoError(t, drain(t.Context(), 0), "the default timeout cut off a drain, as in a reset")
	require.ErrorIs(t, drain(t.Context(), 10*time.Millisecond), context.DeadlineExceeded)

	interrupted, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	require.ErrorIs(t, drain(interrupted, 0), context.DeadlineExceeded, "Ctrl-C has to end a drain either way")
}
