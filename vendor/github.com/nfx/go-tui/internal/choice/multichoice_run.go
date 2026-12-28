// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package choice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/color"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/term"
)

// handleKey changes state only; returning true confirms the checked collection.
func (m *multichoice) handleKey(key rune) bool {
	switch key {
	case term.KeyEnter:
		return !m.loading
	case '↑', '↓':
		m.manualFocus = true
		pos := m.offset + m.active
		if key == '↑' && pos > 0 {
			m.active--
		}
		if key == '↓' && pos+1 < len(m.relevant) {
			m.active++
		}
	case ' ':
		i := m.focused()
		if i < 0 {
			return false
		}
		if m.selected[i] {
			m.toggled[i] = true
			m.selected[i] = false
			m.count--
		} else {
			m.toggled[i] = true
			m.selected[i] = true
			m.count++
		}
	case 0x7f, 0x08:
		clusters := ansi.Text(m.typed).Clusters()
		if len(clusters) > 0 {
			runes := []rune(m.typed)
			m.filter(string(runes[:clusters[len(clusters)-1].Start]))
		}
	case term.KeyEscape:
		if m.typed != "" {
			m.filter("")
		}
	default:
		if !unicode.IsControl(key) && key != '←' && key != '→' {
			m.filter(m.typed + string(key))
		}
	}
	return false
}

// paste appends filter text without interpreting pasted controls as prompt actions.
func (m *multichoice) paste(payload []byte) {
	clean := strings.Map(func(r rune) rune {
		switch r {
		case '\r', '\n', '\t':
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, string(payload))
	m.filter(m.typed + clean)
}

// startProducer bounds queued arrivals and lets cancellation unblock publication.
func (m *multichoice) startProducer(ctx context.Context) <-chan itPair {
	if m.producer == nil {
		return nil
	}
	ch := make(chan itPair, 16)
	go func() {
		defer close(ch)
		if ctx.Err() != nil {
			return
		}
		m.producer(func(item any, err error) bool {
			if ctx.Err() != nil {
				return false
			}
			select {
			case <-ctx.Done():
				return false
			case ch <- itPair{item, err}:
				return err == nil
			}
		})
	}()
	return ch
}

// finishLoading resolves the final default and requires a newly arrived Enter to confirm.
func (m *multichoice) finishLoading() error {
	m.loading = false
	if len(m.Items) == 0 {
		return errs.ErrSkip
	}
	err := m.resolveDefault()
	if err != nil {
		return err
	}
	m.readyOrder = term.NextInputOrder()
	return nil
}

// addBatch coalesces queued arrivals into one frame. Limit each batch to the
// queue capacity plus the first arrival so keys and cancellation get a turn
// even when the producer continuously refills the queue.
func (m *multichoice) addBatch(arrivals <-chan itPair, pair itPair, more bool) (bool, error) {
	for n := 0; ; n++ {
		if !more {
			return true, m.finishLoading()
		}
		if pair.err != nil {
			return false, fmt.Errorf("producer: %w", pair.err)
		}
		if err := m.addItem(pair.item); err != nil {
			return false, err
		}
		if n == cap(arrivals) {
			return false, nil
		}
		select {
		case pair, more = <-arrivals:
		default:
			return false, nil
		}
	}
}

// run emits an answer only after successful interaction and cleanup.
func (m *multichoice) run(ctx context.Context, o ...option.Opt) error {
	err := m.prepare(o)
	if err != nil {
		return err
	}
	impl := term.Default.PromptBackendFor(ctx)
	if impl != nil {
		return m.runBackend(ctx, impl)
	}
	if m.in == nil || m.out == nil {
		in, out := term.DefaultStreams(ctx)
		if m.in == nil {
			m.in = in
		}
		if m.out == nil {
			m.out = out
		}
	}
	if !term.Default.OutputIsTerminalFor(ctx, m.out) {
		return m.answerFromDefault(ctx) // an automatic answer prints nothing
	}
	err = m.interact(ctx)
	if err != nil {
		return err
	}
	err = ctx.Err()
	if err != nil {
		return err
	}
	return m.showAnswer()
}

// runBackend binds the same projections and defaults used by terminal prompts before dispatch.
func (m *multichoice) runBackend(ctx context.Context, impl backend.Backend) error {
	if m.loading {
		return errs.ErrUnsupportedPlatform
	}
	binding := backend.FromContext(ctx)
	if binding != nil && binding.Theme != nil {
		m.theme = binding.Theme
	}
	m.look = m.theme.Bind(color.ProfilePlain, color.Background{})
	err := m.bind(m.look)
	if err != nil {
		return err
	}
	err = m.resolveDefault()
	if err != nil {
		return err
	}
	label, _, err := chromeChoiceFamily(m.theme.Templates.Multichoice.ChoiceFamily, m.look.Funcs, m.Label)
	if err != nil {
		return err
	}
	choices := make([]string, len(m.content))
	details := make([]string, len(m.content))
	for i := range choices {
		choices[i] = backend.PlainText(m.content[i].String())
		err = m.drawItem(i)
		if err != nil {
			return err
		}
		details[i] = backend.PlainText(m.details[i].String())
	}
	selected, err := impl.Multichoice(ctx, backend.Multichoice{
		Label:          backend.PlainText(label.String()),
		Choices:        choices,
		Details:        details,
		DefaultIndexes: m.indices(),
	})
	if err != nil {
		return err
	}
	err = ctx.Err()
	if err != nil {
		return err
	}
	clear(m.selected)
	m.count = 0
	for _, index := range selected {
		if index < 0 || index >= len(m.selected) || m.selected[index] {
			return fmt.Errorf("%w: multichoice backend index %d outside %d choices or duplicated",
				errs.ErrBug, index, len(m.selected))
		}
		m.selected[index] = true
		m.count++
	}
	return nil
}

// interact owns terminal modes and frame cleanup, preserving both interaction and cleanup errors.
func (m *multichoice) interact(parent context.Context) (resultErr error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	if m.in == nil || m.out == nil {
		in, out := term.DefaultStreams(parent)
		if m.in == nil {
			m.in = in
		}
		if m.out == nil {
			m.out = out
		}
	}
	tio, err := m.makeTermIO(m.in, m.out)
	if err != nil {
		return fmt.Errorf("raw term: %w", err)
	}
	tio.SplitKeys = true
	tio.BracketedPaste = true
	space := 0
	pasteMode := false
	defer func() {
		cancel()
		tio.AwaitReader()
		if err := m.clearMultichoiceFrame(tio, space); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("clear: %w", err))
		}
		if pasteMode {
			if err := m.setPasteMode(tio, false); err != nil {
				resultErr = errors.Join(resultErr, fmt.Errorf("paste mode: %w", err))
			}
		}
		if err := tio.Restore(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("restore: %w", err))
		}
	}()
	// before the event reader starts, as binding may probe the background
	if err := m.bindRun(ctx, tio); err != nil {
		return err
	}
	var frame bytes.Buffer
	if err := m.render(tio, &frame); err != nil {
		return fmt.Errorf("render: %w", err)
	}
	if m.interactiveInput(tio) {
		pasteMode = true
		if err := m.setPasteMode(tio, true); err != nil {
			return fmt.Errorf("paste mode: %w", err)
		}
	}
	space = bytes.Count(frame.Bytes(), []byte{'\n'})
	if err := m.writeMultichoiceFrame(tio, &frame); err != nil {
		return fmt.Errorf("frame write: %w", err)
	}
	return m.readLoop(ctx, tio, &frame, &space)
}

// readLoop is the sole owner of item, focus, and checked state.
func (m *multichoice) readLoop(ctx context.Context, tio *term.IO, frame *bytes.Buffer, space *int) error {
	arrivals := m.startProducer(ctx)
	keys := tio.ReadEvents(ctx, nil)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tio.OnResize:
		case pair, ok := <-arrivals:
			exhausted, err := m.addBatch(arrivals, pair, ok)
			if err != nil {
				return err
			}
			if exhausted {
				arrivals = nil
			}
		case ev, ok := <-keys:
			if !ok {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return io.EOF
			}
			done, err := m.acceptEvent(tio, ev)
			if err != nil || done {
				return err
			}
			keys = tio.ReadEvents(ctx, nil)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := m.redraw(tio, frame, space); err != nil {
			return err
		}
	}
}

// acceptEvent separates paste from keys and ignores Enter received before loading finished.
func (m *multichoice) acceptEvent(tio *term.IO, ev term.KeyEvent) (bool, error) {
	switch {
	case ev.Bracketed:
		m.paste(ev.Paste)
	case term.IsPasteText(ev.Err):
		tio.ReplayKeys(ev)
	case ev.Err != nil:
		return false, fmt.Errorf("input: %w", ev.Err)
	case ev.Key == term.KeyEnter && m.readyOrder != 0 && ev.ReadOrder < m.readyOrder:
		return false, nil
	default:
		return m.handleKey(ev.Key), nil
	}
	return false, nil
}

// redraw replaces the prior frame and tracks its new height for cleanup.
func (m *multichoice) redraw(tio *term.IO, frame *bytes.Buffer, space *int) error {
	frame.Reset()
	if *space > 0 {
		if err := tio.Clear(*space, frame); err != nil {
			return fmt.Errorf("clear: %w", err)
		}
	}
	start := frame.Len()
	if err := m.render(tio, frame); err != nil {
		return fmt.Errorf("render: %w", err)
	}
	*space = bytes.Count(frame.Bytes()[start:], []byte{'\n'})
	if err := m.writeMultichoiceFrame(tio, frame); err != nil {
		return fmt.Errorf("frame write: %w", err)
	}
	return nil
}

// interactiveInput limits terminal paste-mode changes to interactive readers.
func (m *multichoice) interactiveInput(t *term.IO) bool {
	in, ok := t.In.(term.Descriptor)
	return ok && term.InputChecker(int(in.Fd()))
}

// setPasteMode flushes terminal mode changes before reading or restoring.
func (m *multichoice) setPasteMode(t *term.IO, enabled bool) error {
	mode := "\x1b[?2004l"
	if enabled {
		mode = "\x1b[?2004h"
	}
	n, err := io.WriteString(t.Out, mode)
	if err == nil && n != len(mode) {
		err = io.ErrShortWrite
	}
	if err == nil && t.Cio != nil {
		err = t.Cio.Flush()
	}
	return err
}
