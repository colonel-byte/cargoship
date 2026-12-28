// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package prompt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/color"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/render"
	"github.com/nfx/go-tui/internal/term"
)

type input struct {
	ctx context.Context
	in  io.Reader
	out io.Writer

	Label      string
	HideAnswer bool
	Password   bool

	// theme is the snapshot captured at construction. The prompt renders
	// through it, and run binds it to the destination: look holds the
	// binding, label the label rendered once with it, answer and feedback the
	// bound slots of the prompt family.
	theme            *render.Compiled
	look             render.Binding
	label, hint      ansi.Text
	answer, feedback render.BoundSlot
	// numeric selects the Number slots of the theme.
	numeric bool
	// keys are the bindings beyond editing that the hint row describes.
	keys []render.Hint

	def option.DefaultValue
	// rules validate the confirmed text in order; the first error rejects it.
	rules []func(context.Context, string) error
	// rejection is the message of the last rejected confirmation.
	rejection string
	// adjust optionally steps on Up/Down; errors become rejections.
	adjust func(key rune) error

	// rows is the height of the last drawn frame: the input and optional
	// feedback, below a guided label. caretRow is the row of the caret in it.
	rows     int
	caretRow int
	typed    string
	cursor   int

	// TODO: special case for testing?..
	makeTermIO func(in io.Reader, out io.Writer) (*term.IO, error)
}

// SetHideAnswer implements [option.AnswerHider].
func (i *input) SetHideAnswer() {
	i.HideAnswer = true
}

// hidesAnswer reports whether the answer is retained no more: a password never
// is, and the others follow the theme policy of their family or the option.
func (i *input) hidesAnswer() bool {
	src := &i.theme.Source
	switch {
	case i.Password:
		return true
	case i.numeric:
		return i.HideAnswer || src.Number.HideAnswer
	}
	return i.HideAnswer || src.Input.HideAnswer
}

// implement [withPrompt] interface.
func (i *input) SetDefault(d any) {
	i.def = option.DefaultValue{Set: true, Raw: d}
	i.typed = fmt.Sprint(d)
	i.cursor = utf8.RuneCountInString(i.typed)
}

// newInput captures the workflow theme and acquires streams for local prompts.
func newInput(ctx context.Context, label string) *input {
	compiled := term.Default.CurrentTheme()
	binding := backend.FromContext(ctx)
	if binding != nil {
		compiled = binding.Theme
	}
	i := &input{
		ctx:        ctx,
		Label:      label,
		theme:      compiled,
		makeTermIO: term.MakePromptIO,
	}
	if binding == nil {
		i.in, i.out = term.DefaultStreams(ctx)
	}
	return i
}

func (i *input) read(ctx context.Context, o ...option.Opt) (string, error) {
	err := option.Opts(o).Apply(i)
	if err != nil {
		return "", err
	}
	binding := backend.FromContext(ctx)
	if binding != nil {
		if i.Password {
			return "", errs.ErrUnsupportedPlatform
		}
		return i.readFromBackend(ctx, binding.Backend)
	}
	if i.in == nil || i.out == nil {
		i.in, i.out = term.DefaultStreams(ctx)
	}
	if !term.Default.OutputIsTerminalFor(ctx, i.out) {
		return i.answerFromDefault(ctx)
	}
	out, err := i.run(ctx)
	if err != nil {
		return "", err
	}
	err = i.showAnswer()
	if err != nil {
		return "", err
	}
	return out, nil
}

// readFromBackend accepts only the exact candidate approved by widget validation.
func (i *input) readFromBackend(ctx context.Context, impl backend.Backend) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", err
	}
	var acceptedValue string
	accepted := false
	request, err := i.backendPresentation()
	if err != nil {
		return "", err
	}
	err = impl.Reader(ctx, *request, func(ctx context.Context, answer backend.Answer) bool {
		accepted = false
		value := answer.Text
		if answer.UseDefault {
			if !i.def.Set {
				return false
			}
			value = i.typed
		}
		err := i.validate(ctx, value)
		if err != nil {
			return false
		}
		acceptedValue = value
		accepted = true
		return true
	})
	if err != nil {
		return "", err
	}
	err = ctx.Err()
	if err != nil {
		return "", err
	}
	if !accepted {
		return "", fmt.Errorf("%w: text backend completed without accepted input", errs.ErrBug)
	}
	return acceptedValue, nil
}

// backendPresentation renders the input label and generic validation feedback.
func (i *input) backendPresentation() (*backend.Input, error) {
	look := i.theme.Bind(color.ProfilePlain, color.Background{})
	slots := i.slots()
	label, err := slots.Label.Bind(look.Funcs)
	if err != nil {
		return nil, err
	}
	text, err := label.Render(render.LabelView{Label: ansi.Text(i.Label).String()})
	if err != nil {
		return nil, err
	}
	request := &backend.Input{
		Label:      backend.PlainText(text.String()),
		HasDefault: i.def.Set,
		HideAnswer: i.hidesAnswer(),
	}
	if slots.Feedback == nil {
		return request, nil
	}
	feedback, err := slots.Feedback.Bind(look.Funcs)
	if err != nil {
		return nil, err
	}
	message, err := feedback.Render(render.FeedbackView{Message: "That answer was not accepted."})
	if err != nil {
		return nil, err
	}
	value := backend.PlainText(message.String())
	request.RetryText = &value
	return request, nil
}

// answerFromDefault answers without a terminal: it reads no input and prints
// nothing. The default goes through the rules once, and a rejection is an error.
func (i *input) answerFromDefault(ctx context.Context) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", err
	}
	if !i.def.Set {
		return "", option.NoDefault(i.Label)
	}
	err = i.validate(ctx, i.typed)
	cerr := ctx.Err()
	if cerr != nil {
		return "", cerr
	}
	if err != nil {
		// the text itself stays out of the error, it may be a secret
		return "", option.BadDefault("is rejected: %w", err)
	}
	return i.typed, nil
}

// validate applies prompt rules once, in their configured order.
func (i *input) validate(ctx context.Context, value string) error {
	if len(i.rules) == 0 {
		return nil
	}
	for _, rule := range i.rules {
		err := ctx.Err()
		if err != nil {
			return err
		}
		err = rule(ctx, value)
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (i *input) showAnswer() error {
	if i.hidesAnswer() {
		return nil
	}
	var buf bytes.Buffer
	err := i.themedAnswer(&buf)
	if err != nil {
		return fmt.Errorf("answer: %w", err)
	}
	_, err = buf.WriteTo(i.out)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

// run renders the prompt and stops its key reader before restoring the terminal.
func (p *input) run(ctx context.Context) (string, error) {
	io, err := p.makeTermIO(p.in, p.out)
	if err != nil {
		return "", err
	}
	defer io.Restore() //nolint:errcheck
	// before the key reader starts, as it may probe the background
	err = p.bind(ctx, io)
	if err != nil {
		return "", err
	}
	frame := &bytes.Buffer{}
	// Cancel the key reader on return; an outstanding wrapper read is
	// retained for the next prompt on this input (see termIO.startRead).
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	permits := make(chan struct{}, 1)
	// without a paste boundary, buffered bytes are keys typed together
	io.SplitKeys = true
	keys := io.ReadEvents(runCtx, permits)
	defer func() {
		cancel()
		io.AwaitReader()
	}()
	// authorize the first read. Only a consumed key authorizes the next one,
	// so neither a resize nor a confirmation lets the reader run ahead.
	permits <- struct{}{}
	for {
		err = p.render(io, frame)
		if err != nil {
			return "", errors.Join(err, p.clear(io))
		}
		done, consumed, err := p.handleNextEvent(ctx, io, keys)
		if err != nil {
			return "", err
		}
		if done {
			return p.typed, p.clear(io)
		}
		if consumed {
			// the reader took the previous permit before sending the key,
			// so the slot is free and this send does not block.
			permits <- struct{}{}
		}
	}
}

// handleNextEvent waits for the next key or resize and applies the key to the input state.
// It reports whether a key was consumed from keys.
func (p *input) handleNextEvent(
	ctx context.Context,
	tio *term.IO,
	keys <-chan term.KeyEvent,
) (done, consumed bool, err error) {
	select {
	case <-p.ctx.Done():
		return false, false, errors.Join(p.ctx.Err(), p.clear(tio))
	case ev, ok := <-keys:
		if !ok && p.ctx.Err() != nil {
			// the reader closed keys because of the cancellation
			return false, false, errors.Join(p.ctx.Err(), p.clear(tio))
		}
		// key press handlers has to be limited to state updates, not writes to the buffer.
		done, err := p.handleKeyEvent(ctx, ev, ok)
		if err != nil { // e.g., Ctrl+C or Ctrl+D
			return false, ok, errors.Join(err, p.clear(tio))
		}
		return done, ok, nil
	case <-tio.OnResize:
		// resize triggers a re-render with updated geometry
		return false, false, nil
	}
}

func (p *input) handleKeyEvent(ctx context.Context, ev term.KeyEvent, ok bool) (bool, error) {
	if !ok {
		return false, fmt.Errorf("read: %w", io.EOF)
	}
	if term.IsPasteText(ev.Err) {
		// a read started by another widget may report buffered keys as a paste
		return p.handleBufferedKeys(ctx, ev.Paste)
	} else if ev.Err != nil {
		// Ctrl+C or Ctrl+D will result in an error like io.EOF
		return false, fmt.Errorf("read: %w", ev.Err)
	}
	switch ev.Key {
	case '←':
		p.pressLeft()
		return false, nil
	case '→':
		p.pressRight()
		return false, nil
	case '↑', '↓':
		if p.adjust != nil {
			p.reject(p.adjust(ev.Key))
		}
		return false, nil
	case term.KeyEnter:
		return p.confirmInput(), nil
	case 0x7f: // backspace
		p.deleteBeforeCursor()
		return false, nil
	case term.KeyEscape, term.KeyIgnored: // ignore other special keys
		return false, nil
	}
	p.insertAtCursor(string(ev.Key))
	return false, nil
}

// handleBufferedKeys applies keys returned together by one read in order, so
// that Enter or backspace keep their meaning. A paste cannot be told apart from
// them, as there is no paste boundary. Keys after a confirming Enter are dropped.
func (p *input) handleBufferedKeys(ctx context.Context, buf []byte) (bool, error) {
	decoder := &term.IO{In: bytes.NewReader(nil), Pending: buf, SplitKeys: true}
	for len(decoder.Pending) > 0 {
		key, _, err := decoder.ReadRuneCtx(ctx)
		done, err := p.handleKeyEvent(ctx, term.KeyEvent{Key: key, Err: err}, true)
		if done || err != nil {
			return done, err
		}
	}
	return false, nil
}

// setText replaces the text and moves the cursor to cursor. A nil cursor is
// derived from the change in text length. Rejection feedback is cleared only
// when the text changes.
func (p *input) setText(text string, cursor *int) {
	prevLen := utf8.RuneCountInString(p.typed)
	prevCursor := p.cursor
	if text != p.typed {
		p.rejection = ""
	}
	p.typed = text
	nextLen := utf8.RuneCountInString(p.typed)
	if cursor != nil {
		p.cursor = min(max(*cursor, 0), nextLen)
		return
	}
	switch {
	case prevLen+1 == nextLen:
		if prevCursor < nextLen {
			p.cursor = prevCursor + 1
		} else {
			p.cursor = nextLen
		}
	case prevLen == nextLen+1:
		if prevCursor > 0 {
			p.cursor = prevCursor - 1
		} else {
			p.cursor = 0
		}
	default:
		p.cursor = nextLen
	}
}

// confirmInput accepts the typed text when every rule passes. A rejection keeps
// the text and shows the reason; cancellation is reported by the event loop.
func (p *input) confirmInput() bool {
	err := p.validate(p.ctx, p.typed)
	if err != nil {
		if p.ctx.Err() != nil {
			return false
		}
		p.reject(err)
		return false
	}
	p.rejection = ""
	return true
}

// reject records non-nil errors, hiding custom messages for passwords.
func (p *input) reject(err error) {
	if err == nil {
		return
	}
	p.rejection = err.Error()
	var rule ruleError
	if p.rejection == "" || p.Password && !errors.As(err, &rule) {
		p.rejection = "Invalid value"
	}
}
