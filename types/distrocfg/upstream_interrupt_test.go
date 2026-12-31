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
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/k0sproject/rig/v2"
	"github.com/k0sproject/rig/v2/cmd"
	riglog "github.com/k0sproject/rig/v2/log"
	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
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

// kubeadmConn is a leader that answers the two commands whose output holds a join secret.
type kubeadmConn struct {
	slowConn
	riglog.LoggerInjectable
}

const (
	testJoinToken = "abcdef.0123456789abcdef"
	testCertKey   = "e6a2eb8581237ab72a4f494f30285ec12a13dd4b972954d5e5194bff2b93e33a"
)

func (*kubeadmConn) StartProcess(_ context.Context, command string, _ io.Reader, stdout, _ io.Writer) (protocol.Waiter, error) {
	var answer string
	switch {
	case strings.Contains(command, "token create"):
		answer = "kubeadm join 10.0.0.1:6443 --token " + testJoinToken + " --discovery-token-ca-cert-hash sha256:abc\n"
	case strings.Contains(command, "upload-certs"):
		answer = "[upload-certs] Using certificate key:\n" + testCertKey + "\n"
	}
	_, err := io.WriteString(stdout, answer)
	return waiter(func() error { return nil }), err
}

func TestJoinSecretsStayOutOfTheLog(t *testing.T) {
	var log bytes.Buffer
	client, err := rig.NewClient(
		rig.WithConnection(&kubeadmConn{}),
		rig.WithSudoProvider(func(r cmd.Runner) (cmd.Runner, error) { return r, nil }),
		rig.WithLogger(slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))),
	)
	require.NoError(t, err)
	leader := &cluster.Host{ClientWithConfig: rig.ClientWithConfig{Client: client}}
	files := &fakeHost{}
	joining := files.attach(&cluster.Host{
		ClientWithConfig: rig.ClientWithConfig{Client: client},
		Role:             cluster.RoleController,
	})

	require.NoError(t, newTestUpstream().bootstrapJoin(t.Context(), joining, cluster.RuntimeMeta{Leader: leader}, distro.Distro{}))
	require.Contains(t, files.files[kubeadmConfigPath], testJoinToken)
	require.Contains(t, files.files[kubeadmConfigPath], testCertKey)
	require.Contains(t, log.String(), "token create", "the commands were not logged, so nothing was tested")
	require.NotContains(t, log.String(), testJoinToken)
	require.NotContains(t, log.String(), testCertKey)

	_, _, err = parseJoinCommand("--token " + testJoinToken)
	require.Error(t, err)
	require.NotContains(t, err.Error(), testJoinToken)
}
