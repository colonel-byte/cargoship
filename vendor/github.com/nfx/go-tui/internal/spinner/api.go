// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package spinner

import (
	"context"
	"errors"
	"fmt"

	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/color"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/render"
	"github.com/nfx/go-tui/internal/term"
)

var longRunningNewSpinners = NewSpinners

// LongRunning shows a spinner with the provided message while cb executes.
func LongRunning(ctx context.Context, message string, cb func(context.Context) error) error {
	spinners, err := longRunningNewSpinners(ctx)
	if err != nil {
		return cb(ctx)
	}
	defer spinners.Close()
	spinner, err := spinners.Add(ctx)
	if err != nil {
		return cb(ctx)
	}
	spinner.Update(message)
	return cb(ctx)
}

func NewSpinners(ctx context.Context, opt ...option.Opt) (*Spinners, error) {
	s := newSpinners(ctx)
	started := false
	defer func() {
		if !started {
			s.cancel(nil)
			s.ticker.Stop()
		}
	}()
	err := option.Opts(opt).Apply(s)
	if err != nil {
		return nil, err
	}
	// output only: no lease, so no probe
	binding := backend.FromContext(ctx)
	var look render.Binding
	if binding != nil {
		look = s.theme.Bind(color.ProfilePlain, color.Background{})
	} else {
		look = term.Default.BindTheme(ctx, s.theme, s.out, nil)
	}
	s.rows, err = bindSpinnerSlots(s.theme.Templates.Spinner, look.Funcs)
	if err != nil {
		return nil, err
	}
	err = s.configurePresentation(ctx, binding)
	if err != nil {
		return nil, err
	}
	started = true
	go s.start(s.ctx) //nolint:contextcheck // s.ctx derives from ctx and is canceled by Close
	return s, nil
}

// configurePresentation selects terminal rendering or logged batch updates.
func (s *Spinners) configurePresentation(ctx context.Context, binding *backend.Binding) error {
	if binding != nil {
		remoteCtx, cancel := context.WithCancel(ctx)
		s.remote = binding.Backend.Writer(remoteCtx)
		s.remoteCancel = cancel
		return nil
	}
	io, err := s.makeTermIO(s.in, s.out)
	if errors.Is(err, errs.ErrNoTTY) {
		s.io = nil
		s.ticker.Stop()
		s.ticks = nil // stage changes need no animation ticks
		return nil
	} else if err != nil {
		return err
	}
	s.io = io
	err = s.io.RestoreMode()
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	return nil
}

// WithPrefixf sets the label of a spinner added with [Spinners.Add]. The label is
// formatted as in [fmt.Sprintf] and shown before the message.
func WithPrefixf(prefix string, args ...any) option.Opt {
	return option.OpT(func(cs *createSpinner) error {
		cs.prefix = fmt.Sprintf(prefix, args...)
		return nil
	})
}

// WithKeep will keep the spinner displayed after it's done.
func WithKeep() option.Opt {
	return option.OpT(func(cs *createSpinner) error {
		cs.keep = true
		return nil
	})
}

// elapsedSetter is the option target of [WithNoElapsed]: a group, for the
// spinners it adds, or one spinner being created.
type elapsedSetter interface{ setElapsed(on bool) }

func (s *Spinners) setElapsed(on bool)       { s.elapsed = on }
func (cs *createSpinner) setElapsed(on bool) { cs.elapsed = on }

// WithNoElapsed hides the time a spinner has been running on a terminal. A
// group applies it to every spinner it adds, and a spinner to itself. The time
// is on by default, and it never reaches the logs written without a terminal.
//
// Experimental: this API may change in the future.
func WithNoElapsed() option.Opt {
	return option.OpT(func(t elapsedSetter) error {
		t.setElapsed(false)
		return nil
	})
}
