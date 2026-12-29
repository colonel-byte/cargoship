// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

// Package backend contains the transport-neutral prompt protocol shared
// by go-tui widgets and its public API.
package backend

import (
	"bytes"
	"context"
	"strings"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/render"
	"github.com/nfx/go-tui/theme"
)

// Backend handles one complete choice or text prompt. Widgets validate their
// options and caller context before dispatch. Unsupported widget kinds return
// ErrUnsupportedPlatform before opening host input or starting host selection.
// Reader calls accept serially, stops after acceptance, and completes all
// calls before returning. Writer returns a nonblocking replacement function;
// the widget makes a final replacement before canceling the region context.
type Backend interface {
	Theme() theme.Theme
	Writer(ctx context.Context) func(string)
	Dropdown(ctx context.Context, req Dropdown) (int, error)
	Multichoice(ctx context.Context, req Multichoice) ([]int, error)
	Reader(ctx context.Context, req Input, accept func(context.Context, Answer) bool) error
}

// Multichoice describes choices in their stable widget order.
type Multichoice struct {
	Label          string
	Choices        []string
	Details        []string
	DefaultIndexes []int
}

// Dropdown describes choices in their stable widget order.
type Dropdown struct {
	Label   string
	Choices []string
	Details []string
	// DefaultIndex is a suggested selection; nil means there is no unique hint.
	DefaultIndex *int
	HideAnswer   bool
}

// Input describes a text prompt without exposing its default value.
type Input struct {
	Label      string
	HasDefault bool
	HideAnswer bool
	// RetryText is the themed generic rejection message. Nil lets a backend
	// choose its own message; an empty value asks it to reissue only the prompt.
	RetryText *string
}

// Answer is one submitted value. UseDefault selects the configured
// default without sending it through the remote transport.
type Answer struct {
	Text       string
	UseDefault bool
}

type bindingKey struct{}

// Binding is the resolved, immutable workflow configuration.
type Binding struct {
	Backend Backend
	Theme   *render.Compiled
}

// FromContext returns the resolved workflow binding, if present.
func FromContext(ctx context.Context) *Binding {
	value, ok := ctx.Value(bindingKey{}).(*Binding)
	if !ok {
		return nil
	}
	return value
}

// WithBackend validates and snapshots the backend theme for a workflow.
func WithBackend(ctx context.Context, impl Backend) (context.Context, error) {
	if impl == nil {
		return ctx, nil
	}
	compiled, err := render.Compile(impl.Theme())
	if err != nil {
		return nil, err
	}
	return context.WithValue(ctx, bindingKey{}, &Binding{Backend: impl, Theme: compiled}), nil
}

// PlainText removes terminal styling and controls while preserving visible
// Unicode and line breaks for text transports.
func PlainText(value string) string {
	var out strings.Builder
	for seg := range ansi.Text(value).Segments() {
		switch {
		case seg.IsText():
			out.Write(seg.Text)
		case seg.IsInvalid:
			out.WriteRune('\uFFFD')
		case seg.IsControl && bytes.ContainsAny(seg.Text, "\r\n"):
			out.WriteByte('\n')
		}
	}
	return out.String()
}
