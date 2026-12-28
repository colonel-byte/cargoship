// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package progress

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/color"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/render"
	"github.com/nfx/go-tui/internal/term"
)

// newProgressbar initializes progress updates without taking ownership of terminal mode.
func newProgressbar(ctx context.Context) *Progressbar {
	p := newProgressbarWithoutStreams(ctx)
	p.in, p.out = term.DefaultStreams(ctx)
	return p
}

// newProgressbarFor avoids acquiring host streams for batch workflows.
func newProgressbarFor(ctx context.Context) *Progressbar {
	if term.Default.BatchPresentation(ctx) {
		return newProgressbarWithoutStreams(ctx)
	}
	return newProgressbar(ctx)
}

// newProgressbarWithoutStreams initializes progress state without terminal IO.
func newProgressbarWithoutStreams(ctx context.Context) *Progressbar {
	ctx, cancel := context.WithCancelCause(ctx)
	theme := term.Default.CurrentTheme()
	ticker := time.NewTicker(theme.Source.Progress.Interval)
	return &Progressbar{
		ctx:        ctx,
		theme:      theme,
		ticker:     ticker,
		ticks:      ticker.C,
		cancel:     cancel,
		makeTermIO: term.MakeOutputIO,
		increments: make(chan int64),
		stopped:    make(chan struct{}),
		now:        time.Now,
		workers:    runtimeNumCPU(),
	}
}

// newStartedProgressBar starts a bar, rendering through the captured theme.
func newStartedProgressBar(ctx context.Context, label string, size int64, o ...option.Opt) (*Progressbar, error) {
	p := newProgressbarFor(ctx)
	err := option.Opts(o).Apply(p)
	if err != nil {
		p.cancel(err)
		return nil, fmt.Errorf("apply option: %w", err)
	}
	p.showRate = true
	p.showEstimate = true
	p.maxNum = size
	p.label = ansi.Text(label)
	impl := backend.FromContext(ctx)
	if impl != nil && impl.Backend != nil {
		err := p.startRemoteOutput(ctx, impl)
		if err != nil {
			p.cancel(err)
			return nil, err
		}
		return p, nil
	}
	if term.Default.BatchPresentation(ctx) {
		p.ticker.Stop()
		p.ticks = nil
		return p, nil
	}
	err = p.startTerminal(ctx)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// startTerminal binds the progress display and starts its renderer when a terminal is available.
func (p *Progressbar) startTerminal(ctx context.Context) error {
	err := p.bindLook(ctx)
	if err != nil {
		p.cancel(err)
		p.ticker.Stop()
		return err
	}
	p.io, err = p.makeTermIO(p.in, p.out)
	if errors.Is(err, errs.ErrNoTTY) {
		return nil // logs milestones instead, see [Progressbar.logProgress]
	}
	if err != nil {
		p.cancel(err)
		return fmt.Errorf("make io: %w", err)
	}
	err = p.io.RestoreMode()
	if err != nil {
		p.cancel(err)
		return fmt.Errorf("restore: %w", err)
	}
	p.startedAt = p.now()
	p.redrawAt = p.startedAt
	go p.start(p.ctx) //nolint:contextcheck // p.ctx derives from ctx and is canceled by Close
	return nil
}

type Progressbar struct {
	ctx context.Context
	in  io.Reader
	out io.Writer
	progressState
	label        ansi.Text
	increments   chan int64
	stopped      chan struct{}
	cancel       context.CancelCauseFunc
	io           *term.IO
	remote       func(string)
	remoteCancel context.CancelFunc
	makeTermIO   func(io.Reader, io.Writer) (*term.IO, error)
	ticker       *time.Ticker
	ticks        <-chan time.Time
	now          func() time.Time
	err          error
	rendered     bool
	// rowWidths are the columns of every row of the last written frame.
	rowWidths     []int
	workers       int
	activeMu      sync.Mutex
	labels        render.Labels
	itemLabels    map[int]string
	labelsStopped bool

	// logMu guards the milestones logged without a terminal, which parallel
	// workers reach concurrently.
	logMu         sync.Mutex
	logged        int64
	loggedPercent int

	// theme is captured with the bar; look binds it to the destination.
	theme *render.Compiled
	look  *progressLook
}

func (p *Progressbar) addLabel(index int, item any) bool {
	if p.itemLabels == nil || p.io == nil || p.ctx.Err() != nil {
		return false
	}
	select {
	case <-p.stopped:
		return false
	default:
	}
	label := p.labels.ItemLabel(item)
	label = ansi.Text(label).OneLine()
	if strings.TrimSpace(p.labels.PlainText(ansi.Text(label))) == "" {
		return false
	}
	p.activeMu.Lock()
	defer p.activeMu.Unlock()
	if p.labelsStopped {
		return false
	}
	p.itemLabels[index] = label
	return true
}

func (p *Progressbar) removeLabel(index int) {
	p.activeMu.Lock()
	delete(p.itemLabels, index)
	p.activeMu.Unlock()
}

func (p *Progressbar) activeLabel() string {
	p.activeMu.Lock()
	defer p.activeMu.Unlock()
	index := -1
	var label string
	for candidateIndex, candidateLabel := range p.itemLabels {
		if index < 0 || candidateIndex < index {
			index, label = candidateIndex, candidateLabel
		}
	}
	return label
}

func (p *Progressbar) Add(num int64) {
	if p.remote != nil {
		select {
		case <-p.ctx.Done():
		case <-p.stopped:
		case p.increments <- num:
		}
		return
	}
	if p.io == nil {
		if p.ctx.Err() == nil {
			p.logProgress(num, false)
		}
		return
	}
	select {
	case <-p.ctx.Done():
		return
	case <-p.stopped: // renderer exited, nobody receives increments anymore
		return
	case p.increments <- num:
	}
}

func (p *Progressbar) startRemoteOutput(ctx context.Context, binding *backend.Binding) error {
	if binding.Theme != nil {
		p.theme = binding.Theme
	}
	look := p.theme.Bind(color.ProfilePlain, color.Background{})
	var err error
	p.look, err = p.bind(look)
	if err != nil {
		return err
	}
	p.ticker.Stop()
	p.ticker = time.NewTicker(p.theme.Source.Progress.Interval)
	p.ticks = p.ticker.C
	regionCtx, cancel := context.WithCancel(ctx)
	p.remoteCancel = cancel
	p.remote = binding.Backend.Writer(regionCtx)
	p.startedAt, p.redrawAt = p.now(), p.now()
	p.stopped = make(chan struct{})
	go p.startRemote()
	return nil
}

func (p *Progressbar) Close() error {
	if p.remote != nil {
		p.cancel(nil)
		if p.stopped != nil {
			<-p.stopped
		}
		return p.err
	}
	if p.io == nil {
		if p.ctx != nil && p.ctx.Err() == nil {
			p.logProgress(0, true)
		}
		if p.cancel != nil {
			p.cancel(nil)
		}
		if p.ticker != nil {
			p.ticker.Stop()
		}
		return nil // most likely no TTY
	}
	p.cancel(nil) // p.err is owned by the renderer until it closes p.stopped
	if p.stopped != nil {
		<-p.stopped
	}
	return p.err
}

// logProgress reports the latest decile reached without a terminal, without
// replaying skipped milestones. An empty bar is complete at its end; a bar
// that ends early does not report the rest as done.
func (p *Progressbar) logProgress(n int64, end bool) {
	p.logMu.Lock()
	defer p.logMu.Unlock()
	p.logged += n
	percent := 0
	if p.maxNum > 0 {
		percent = int(min(100, float64(p.logged)/float64(p.maxNum)*100)) / 10 * 10
	} else if p.maxNum == 0 && p.logged == 0 && end {
		percent = 100
	}
	if percent <= p.loggedPercent {
		return
	}
	p.loggedPercent = percent
	if p.bytes {
		slog.Default().InfoContext(p.ctx, "file progress",
			"label", p.label.String(),
			"percent", percent,
			"read", p.logged,
			"size", p.maxNum,
		)
		return
	}
	slog.Default().InfoContext(p.ctx, "progress",
		"label", p.label.String(),
		"percent", percent,
		"done", p.logged,
		"total", p.maxNum,
	)
}

// effectiveWorkers returns a bounded worker count for the current task.
func (p *Progressbar) effectiveWorkers(total int) int {
	if total <= 0 {
		return 0
	}
	workers := p.workers
	if workers <= 0 {
		workers = 1
	}
	if workers > total {
		return total
	}
	return workers
}

func (p *Progressbar) start(ctx context.Context) {
	defer func() {
		// p.err is published to Close by closing p.stopped
		if err := p.stop(); err != nil {
			p.err = errors.Join(p.err, err)
		}
		if p.err != nil {
			// nobody receives from p.increments anymore, so unblock Add callers
			p.cancel(p.err)
		}
		if p.stopped != nil {
			close(p.stopped)
		}
	}()
	frame := bytes.NewBuffer(make([]byte, 2*p.io.Width))
	frame.Reset()
	for {
		select {
		case <-ctx.Done():
			err := ctx.Err()
			if err != nil && !errors.Is(err, context.Canceled) {
				p.err = err
			}
			return
		case num := <-p.increments:
			p.currentNum += num
		case <-p.ticks:
			done := p.tick(frame)
			if done {
				return
			}
		case <-p.io.OnResize:
			if p.tick(frame) {
				return
			}
		}
	}
}

// startRemote samples the same progress state used by terminal rendering and
// replaces one backend region. Delivery remains the backend's responsibility.
func (p *Progressbar) startRemote() {
	defer close(p.stopped)
	defer p.ticker.Stop()
	defer p.remoteCancel()
	defer func() {
		if p.err != nil {
			p.cancel(p.err)
		}
	}()
	p.remoteFrame()
	for p.err == nil {
		select {
		case <-p.ctx.Done():
			p.err = context.Cause(p.ctx)
			if errors.Is(p.err, context.Canceled) {
				p.err = nil
			}
			p.remoteFrame()
			return
		case n := <-p.increments:
			p.currentNum += n
			if p.isDone() {
				p.remoteFrame()
				return
			}
		case <-p.ticks:
			p.remoteFrame()
		}
	}
}

func (p *Progressbar) remoteFrame() {
	rows, err := p.rows(72, 0, p.now())
	if err != nil {
		p.err = fmt.Errorf("render remote progress: %w", err)
		return
	}
	var out strings.Builder
	for i, row := range rows {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(backend.PlainText(row.String()))
	}
	p.remote(out.String())
}

// tick refreshes geometry, composes the rows of the bar from one snapshot
// and writes them, replacing the previous frame, at once.
func (p *Progressbar) tick(frame *bytes.Buffer) bool {
	p.io.RefreshSize()
	// reserve one column to avoid the terminal's autowrap column
	height := p.io.Height
	if p.io.Vp == nil && height > 1 {
		// the newline after the last row moves the cursor to a row of its
		// own, which would scroll the first row off a terminal without it
		height--
	}
	rows, err := p.rows(p.io.Width-1, height, p.now())
	if err != nil {
		p.err = fmt.Errorf("redraw: %w", err)
		return true
	}
	if p.rendered {
		if err := p.io.Clear(p.linesToClear(p.io.Width), frame); err != nil {
			p.err = fmt.Errorf("clear: %w", err)
		}
	}
	widths := make([]int, len(rows))
	out := make(ansi.Text, 0, 2*max(p.io.Width, 4)*len(rows))
	for i, row := range rows {
		out = append(out, '\r')
		out = append(out, row...)
		out = append(out, '\n')
		widths[i] = row.Width()
	}
	out = append(out, '\r')
	if err := p.flushLine(frame, out); err != nil {
		p.err = fmt.Errorf("redraw: %w", err)
		return true
	}
	p.rendered = true
	p.rowWidths = widths
	return p.isDone()
}

// linesToClear counts the terminal rows of the last frame at width, which
// rewraps rows wider than a narrowed terminal.
func (p *Progressbar) linesToClear(width int) int {
	lines := 0
	for _, w := range p.rowWidths {
		if width <= 0 || w <= 0 {
			lines++
			continue
		}
		lines += (w + width - 1) / width
	}
	return max(lines, 1)
}

func (p *Progressbar) flushLine(frame *bytes.Buffer, line ansi.Text) error {
	if _, err := frame.Write(line); err != nil {
		return err
	}
	_, err := frame.WriteTo(p.io)
	return err
}

func (p *Progressbar) stop() error {
	p.activeMu.Lock()
	p.labelsStopped = true
	clear(p.itemLabels)
	p.activeMu.Unlock()
	if p.rendered {
		p.io.RefreshSize()
		err := p.io.Clear(p.linesToClear(p.io.Width), p.io)
		if err != nil {
			return fmt.Errorf("clear: %w", err)
		}
	}
	p.ticker.Stop()
	err := p.io.Restore()
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	return nil
}
