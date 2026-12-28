// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package choice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/color"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/render"
	"github.com/nfx/go-tui/internal/term"
	"github.com/nfx/go-tui/internal/trie"
)

type dropdown struct {
	render.Labels
	Ctx          context.Context
	Label        string
	Items        []any
	trie         *trie.Trie
	active       []ansi.Text
	activeWidths []int
	inactive     []ansi.Text
	widths       []int
	relevant     []int
	displayed    []int
	Default      any
	HideAnswer   bool
	OneReturn    bool
	other        string

	projection

	// theme is the snapshot captured at construction. The dropdown renders
	// through it: family are the slots of the widget that
	// runs it, look is its binding to the destination, slot the bound
	// slots, label the row rendered once per run and hint the bound slot
	// rendered every frame with the count of hidden rows. A wrapper that
	// runs several dropdowns hands the binding of an earlier one on as
	// inherit, so that one invocation keeps one appearance.
	theme   *render.Compiled
	family  render.ChoiceFamily
	look    render.Binding
	inherit render.Binding
	slot    choiceSlots
	label   ansi.Text
	hint    render.BoundSlot
	// content is the projected main content of every item, and search the
	// plain text of it that filtering and ranking see.
	content []ansi.Text
	search  []string
	// rows is the height of the last frame.
	rows int

	ItemsFn func(prefix string) []any

	IterBatchSize int
	IterFn        func(any, error) bool
	iterDone      bool
	itItems       chan itPair

	selected int
	offset   int
	// moved is set once the user moves the selection with arrow keys, and
	// cleared when filtering starts over at the top of the list.
	moved    bool
	typed    []rune
	oneMatch string // see [WithDefault]
	// def is the raw default; target types it; normalize adapts it first.
	def       option.DefaultValue
	target    choiceTarget
	normalize func(any) any
	// seedIdx is the entry a typed default selects when seeded is set.
	seedIdx  int
	seeded   bool
	seedLazy bool
	// rankHint keeps the [WithDefault] value for ranking every candidate set,
	// including items that are added lazily, after oneMatch is consumed.
	rankHint string
	// longest is the widest active or inactive item seen so far.
	longest int

	in  io.Reader
	out io.Writer

	// TODO: special case for testing?..
	makeTermIO func(in io.Reader, out io.Writer) (*term.IO, error)
}

// pick runs a configured dropdown over items and shows the answer.
func (d *dropdown) pick(ctx context.Context, label string, items []any) (int, error) {
	d.Label = label
	d.Items = items
	i, err := d.dropdownIndex(ctx)
	if err != nil {
		return -1, err
	}
	if !term.Default.OutputIsTerminalFor(ctx, d.out) {
		return i, nil
	}
	err = d.themedAnswer(label, i)
	if err != nil {
		return -1, fmt.Errorf("answer: %w", err)
	}
	return i, nil
}

// dropdownIndex routes a choice through the bound backend or terminal.
func (d *dropdown) dropdownIndex(ctx context.Context) (int, error) {
	// we must always parse templates, because we may still
	// want to show the answer in the call after this one.
	err := d.parseTemplates()
	if err != nil {
		return -1, fmt.Errorf("templates: %w", err)
	}
	impl := term.Default.PromptBackendFor(ctx)
	if impl != nil {
		return d.chooseRemote(ctx, impl)
	}
	return d.selectIndex(ctx)
}

// chooseRemote projects and submits one choice without acquiring host terminal state.
func (d *dropdown) chooseRemote(ctx context.Context, impl backend.Backend) (int, error) {
	err := ctx.Err()
	if err != nil {
		return -1, err
	}
	if len(d.Items) == 0 {
		return -1, errs.ErrSkip
	}
	if d.OneReturn && len(d.Items) == 1 {
		return 0, nil
	}
	request, err := d.projectRemoteChoices(ctx)
	if err != nil {
		return -1, err
	}
	defaultIndex, err := d.remoteDefaultIndex()
	if err != nil {
		return -1, err
	}
	if hint, ok := d.def.Raw.(string); ok && defaultIndex < 0 && hint != "" {
		index, found := d.uniqueLabelPrefix(request.Choices, hint)
		if found {
			defaultIndex = index
		}
	}
	if defaultIndex >= 0 {
		request.DefaultIndex = &defaultIndex
	}
	err = ctx.Err()
	if err != nil {
		return -1, err
	}
	return d.submitRemoteChoice(ctx, impl, *request)
}

// projectRemoteChoices binds the theme and projects the backend request.
func (d *dropdown) projectRemoteChoices(ctx context.Context) (*backend.Dropdown, error) {
	d.inherit = d.theme.Bind(color.ProfilePlain, color.Background{})
	err := d.bindOnce()
	if err != nil {
		return nil, err
	}
	err = d.renderChrome()
	if err != nil {
		return nil, err
	}
	label := backend.PlainText(d.label.String())
	choices := make([]string, len(d.Items))
	details := make([]string, len(d.Items))
	if label == "" {
		label = "Choose an option"
	}
	for i, item := range d.Items {
		err := ctx.Err()
		if err != nil {
			return nil, err
		}
		content, err := d.projectContent(d.slot.value, item)
		if err != nil {
			return nil, fmt.Errorf("choice %d: %w", i, err)
		}
		choices[i] = backend.PlainText(content.String())
		detail, err := d.projectDetails(d.slot.details, item)
		if err != nil {
			return nil, fmt.Errorf("choice %d details: %w", i, err)
		}
		details[i] = backend.PlainText(detail.String())
	}
	return &backend.Dropdown{
		Label:      label,
		Choices:    choices,
		Details:    details,
		HideAnswer: d.hidesAnswer(),
	}, nil
}

// uniqueLabelPrefix returns the index of a single matching label, if present.
func (d *dropdown) uniqueLabelPrefix(labels []string, hint string) (int, bool) {
	t := trie.NewTrie()
	for i, label := range labels {
		t.Add(ansi.Text(label), i)
	}
	matches, err := trie.HintFromTrie(t)(hint)
	if err != nil {
		return 0, false
	}
	if len(matches) != 1 {
		return 0, false
	}
	return matches[0], true
}

// submitRemoteChoice validates the backend's selected source index.
func (d *dropdown) submitRemoteChoice(
	ctx context.Context,
	impl backend.Backend,
	request backend.Dropdown,
) (int, error) {
	i, err := impl.Dropdown(ctx, request)
	if err != nil {
		return -1, err
	}
	err = ctx.Err()
	if err != nil {
		return -1, err
	}
	if i < 0 || i >= len(d.Items) {
		return -1, fmt.Errorf("%w: backend index %d outside %d choices", errs.ErrBug, i, len(d.Items))
	}
	return i, nil
}

// remoteDefaultIndex resolves the configured default against the choices.
func (d *dropdown) remoteDefaultIndex() (int, error) {
	if !d.def.Set {
		return -1, nil
	}
	if !d.target.accepts(d.def.Raw) {
		if _, hint := d.def.Raw.(string); !hint {
			return -1, option.BadDefault("%T has the wrong type", d.def.Raw)
		}
		return -1, nil
	}
	matches, err := d.target.matches(d.def.Raw, d.Items)
	if err != nil {
		return -1, err
	}
	if len(matches) == 0 {
		if _, hint := d.def.Raw.(string); hint {
			return -1, nil
		}
		return -1, option.BadDefault("%T matches no entry", d.def.Raw)
	}
	i, err := uniqueMatch(matches, fmt.Sprintf("%T value", d.def.Raw))
	if err != nil {
		return -1, err
	}
	return i, nil
}

// selectIndex runs a dropdown with parsed templates and returns the original
// item index. [dropdown.run] returns a position in d.relevant instead.
func (d *dropdown) selectIndex(ctx context.Context) (int, error) {
	if len(d.Items) == 0 && d.itItems == nil && (d.other == "" || !term.OutputIsTerminal(d.out)) {
		return -1, errs.ErrSkip
	}
	if !term.Default.OutputIsTerminalFor(ctx, d.out) {
		err := ctx.Err()
		if err != nil {
			return -1, err
		}
		i, err := d.resolveAutomatic(d.Items)
		if err != nil {
			return -1, err
		}
		return i, ctx.Err()
	}
	if d.itItems == nil && d.other != "" {
		d.Items = append(slices.Clone(d.Items), otherItem{d.other})
	}
	if d.OneReturn && len(d.Items) == 1 && !d.isOther(0) {
		return 0, nil
	}
	err := d.seedDefault()
	if err != nil {
		return -1, err
	}
	j, err := d.run(ctx)
	if err != nil {
		return -1, err
	}
	i := d.relevant[j]
	if d.isOther(i) {
		return -1, errs.ErrUseOther
	}
	return i, nil
}

// resolveAutomatic picks the entry that answers without a terminal. The
// single-item shortcut of [WithOneReturn] wins over a default.
func (d *dropdown) resolveAutomatic(items []any) (int, error) {
	if d.OneReturn && len(items) == 1 {
		return 0, nil
	}
	if !d.def.Set {
		return -1, option.NoDefault(d.Label)
	}
	return d.target.resolveSingle(d.def.Raw, items, d.hintMatches(items))
}

// seedDefault makes a typed default the first and selected row of an
// interactive dropdown. String hints keep their own ranking.
func (d *dropdown) seedDefault() error {
	if !d.def.Set {
		return nil
	}
	if _, isHint := d.def.Raw.(string); isHint {
		return nil
	}
	if !d.target.accepts(d.def.Raw) {
		return option.BadDefault("%T has the wrong type", d.def.Raw)
	}
	if d.itItems != nil {
		d.seedLazy = true // the entry may arrive later
		return nil
	}
	items := d.Items
	if len(items) > 0 && d.isOther(len(items)-1) {
		items = items[:len(items)-1]
	}
	matches, err := d.target.matches(d.def.Raw, items)
	if err != nil {
		return err
	}
	i, err := uniqueMatch(matches, fmt.Sprintf("%T value", d.def.Raw))
	if err != nil {
		return err
	}
	d.seedIdx, d.seeded = i, true
	return nil
}

// seedFirst moves the seeded entry to the front of relevant.
func (d *dropdown) seedFirst(relevant []int) {
	if !d.seeded {
		return
	}
	pos := slices.Index(relevant, d.seedIdx)
	if pos > 0 {
		copy(relevant[1:pos+1], relevant[:pos])
		relevant[0] = d.seedIdx
	}
}

// newDropdown captures the workflow theme and acquires streams only for local prompts.
func newDropdown(ctx context.Context) *dropdown {
	theme := term.Default.CurrentTheme()
	impl := backend.FromContext(ctx)
	if impl != nil {
		theme = impl.Theme
	}
	d := &dropdown{
		Ctx:           ctx,
		Label:         "Select from list",
		makeTermIO:    term.MakePromptIO,
		IterBatchSize: 10,
		trie:          trie.NewTrie(),
		theme:         theme,
		family:        theme.Templates.Dropdown,
	}
	if !term.Default.BatchPresentation(ctx) {
		d.in, d.out = term.DefaultStreams(ctx)
	}
	return d
}

func (d *dropdown) isOther(i int) bool {
	if i < 0 || i >= len(d.Items) {
		return false
	}
	_, ok := d.Items[i].(otherItem)
	return ok
}

// SetHideAnswer implements [option.AnswerHider].
func (d *dropdown) SetHideAnswer() {
	d.HideAnswer = true
}

// hidesAnswer reports whether the option or the policy of the family hides the answer.
func (d *dropdown) hidesAnswer() bool { return d.HideAnswer || d.family.HideAnswer }

// implement [withPrompt] interface.
func (d *dropdown) SetDefault(v any) {
	if d.normalize != nil {
		v = d.normalize(v)
	}
	d.def = option.DefaultValue{Set: true, Raw: v}
	hint, _ := v.(string) //nolint:errcheck // not a string is no hint
	d.oneMatch = hint
	d.rankHint = hint
}

func (d *dropdown) height() int {
	return d.rows
}

// run returns the position of the chosen item in d.relevant, not its original index.
func (d *dropdown) run(ctx context.Context) (int, error) {
	io, err := d.makeTermIO(d.in, d.out)
	if err != nil {
		return -1, fmt.Errorf("raw term: %w", err)
	}
	defer io.Restore() //nolint:errcheck // we can't do much about it here
	if io.Height < 3 {
		return -1, errs.ErrNoSpace
	}
	// before the event reader starts, as binding may probe the background
	err = d.bind(d.destination(ctx, io))
	if err == nil {
		err = d.renderChrome()
	}
	if err != nil {
		return -1, err
	}
	frame := bytes.NewBuffer(make([]byte, d.height()*io.Width))
	frame.Reset()
	if d.itItems != nil {
		return d.runLazy(ctx, io, frame)
	}
	for {
		i, err := d.runRender(ctx, io, frame)
		if err != nil {
			return -1, err
		}
		if i >= 0 {
			return i, nil
		}
	}
}

func (d *dropdown) runRender(ctx context.Context, io *term.IO, frame *bytes.Buffer) (int, error) {
	err := d.render(io, frame)
	if err != nil {
		var oneMatch oneHatch
		ok := errors.As(err, &oneMatch)
		if ok {
			return int(oneMatch), nil
		}
		return -1, fmt.Errorf("render: %w", err)
	}
	_, err = frame.WriteTo(io)
	if err != nil {
		return -1, fmt.Errorf("write: %w", err)
	}
	space := d.height()
	displayed := len(d.displayed)
	select {
	case it, more := <-d.itItems:
		err := d.loadItem(io, frame, it, more, space)
		return -1, err
	case <-d.Ctx.Done():
		err = io.Clear(space, frame)
		if err != nil {
			return -1, fmt.Errorf("clear: %w", err)
		}
		_, err = frame.WriteTo(io)
		if err != nil {
			return -1, fmt.Errorf("write: %w", err)
		}
		return -1, d.Ctx.Err()
	default:
		return d.runMain(ctx, io, frame, space, displayed)
	}
}

func (d *dropdown) runMain(ctx context.Context, io *term.IO, frame *bytes.Buffer, space, displayed int) (int, error) {
	i, err := d.pressKey(ctx, io, frame, space, displayed)
	if term.IsPasteText(err) {
		// Ctrl+V or CMD+V pressed
		return -1, nil
	} else if err != nil {
		frame.WriteTo(io) //nolint:errcheck // we can't do much about it here
		return -1, err
	}
	if i < 0 {
		return -1, nil
	}
	err = d.clearFrame(io, frame, space)
	if err != nil {
		return -1, err
	}
	return i, nil
}
