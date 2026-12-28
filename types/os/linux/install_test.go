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

package linux

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/k0sproject/rig/v2/protocol"
	"github.com/stretchr/testify/require"

	configurer "github.com/colonel-byte/cargoship/types/os"
)

// hungConn is a host whose commands only end when their context does.
type hungConn struct{}

func (hungConn) String() string                { return "kc0" }
func (hungConn) Protocol() string              { return "fake" }
func (hungConn) ProtocolName() string          { return "fake" }
func (hungConn) IPAddress() string             { return "10.0.0.1" }
func (hungConn) IsConnected() bool             { return true }
func (hungConn) IsWindows() bool               { return false }
func (hungConn) Connect(context.Context) error { return nil }
func (hungConn) Disconnect()                   {}

func (hungConn) StartProcess(ctx context.Context, _ string, _ io.Reader, _, _ io.Writer) (protocol.Waiter, error) {
	return hungProcess{ctx: ctx}, nil
}

type hungProcess struct {
	ctx context.Context //nolint:containedctx // Wait takes no context
}

func (p hungProcess) Wait() error {
	select {
	case <-p.ctx.Done():
		return p.ctx.Err()
	case <-time.After(5 * time.Second):
		return nil
	}
}

func TestInstallPackageStopsWithItsContext(t *testing.T) {
	for name, c := range map[string]interface {
		InstallPackage(context.Context, configurer.Host, ...string) error
	}{
		"alpine":          &Alpine{},
		"archlinux":       Archlinux{},
		"debian":          Debian{},
		"enterpriselinux": &EnterpriseLinux{},
		"slackware":       &Slackware{},
		"sles":            SLES{},
	} {
		t.Run(name, func(t *testing.T) {
			// Only the checks before an install answer, so that it is the install that hangs.
			conn := &scriptedConn{replies: []reply{
				{
					contains: "/proc/",
					outputs:  []string{""},
				},
				{
					contains: "dpkg --audit",
					outputs:  []string{""},
				},
				{
					contains: "",
					hangs:    true,
				},
			}}
			client := conn.client(t)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
			defer cancel()
			require.ErrorIs(t, c.InstallPackage(ctx, client, "pkg"), context.DeadlineExceeded)
		})
	}
}
