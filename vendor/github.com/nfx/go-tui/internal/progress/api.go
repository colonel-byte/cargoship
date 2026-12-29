// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package progress

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
)

func WithFormatRate(f func(float64) string) option.Opt {
	return option.OpT(func(p *Progressbar) error {
		p.fmtRate = f
		return nil
	})
}

// WithWorkers configures the amount of parallel workers for NewParallelProgressBar
// and NewTransformProgressBar.
func WithWorkers(workers int) option.Opt {
	return option.OpT(func(p *Progressbar) error {
		if workers <= 0 {
			return fmt.Errorf("%w: workers must be greater than 0", errs.ErrInvalidOption)
		}
		p.workers = workers
		return nil
	})
}

// WithProgressItemLabel shows the active item label in slice, parallel and transform progress.
func WithProgressItemLabel() option.Opt {
	return option.OpT(func(p *Progressbar) error {
		p.itemLabels = map[int]string{}
		return nil
	})
}

// NewMaxProgressBar returns progress bar towards the max number.
func NewMaxProgressBar(ctx context.Context, label string, size int64, opts ...option.Opt) (*Progressbar, error) {
	return newStartedProgressBar(ctx, label, size, opts...)
}

// NewSliceProgressBar returns progress bar that updates as long as iterator consumed.
func NewSliceProgressBar[T any](ctx context.Context, label string, slice []T, opts ...option.Opt) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		p, err := newStartedProgressBar(ctx, label, int64(len(slice)), opts...)
		if err != nil {
			yield(zero, err)
			return
		}
		completed := false
		defer func() {
			err = p.Close()
			if err != nil && completed {
				yield(zero, err)
			}
		}()
		for i, v := range slice {
			continued := func() bool {
				if p.addLabel(i, v) {
					defer p.removeLabel(i)
				}
				return yield(v, nil)
			}()
			if !continued {
				return
			}
			p.Add(1)
		}
		completed = true
	}
}

// NewParallelProgressBar executes yield in parallel while updating progress.
// An item whose yield returns [errs.ErrSkip] advances progress without failing;
// any other error cancels the remaining items.
func NewParallelProgressBar[T any](
	ctx context.Context,
	label string,
	slice []T,
	yield func(T) error,
	opts ...option.Opt,
) error {
	return runIndexedProgressBar(ctx, label, slice, func(_ int, item T) error { return yield(item) }, opts...)
}

func runIndexedProgressBar[T any](
	ctx context.Context,
	label string,
	slice []T,
	yield func(int, T) error,
	opts ...option.Opt,
) error {
	// one bar, theme and binding for all workers; they only add to it
	p, err := newStartedProgressBar(ctx, label, int64(len(slice)), opts...)
	if err != nil {
		return err
	}
	if len(slice) == 0 {
		return p.Close()
	}
	ctx, cancel := context.WithCancelCause(p.ctx)
	runner := &parallelProgressRunner[T]{
		ctx:    ctx,
		cancel: cancel,
		p:      p,
		slice:  slice,
		yield:  yield,
		jobs:   make(chan int),
	}
	runErr := runner.run()
	closeErr := p.Close()
	if runner.firstErr == nil && closeErr != nil {
		// workers were only cancelled because rendering failed
		runErr = nil
	}
	err = errors.Join(runErr, closeErr)
	cancel(err)
	return err
}

// NewTransformProgressBar maps slice through yield in parallel while updating
// progress. Results keep the order of slice. An item whose yield returns
// [errs.ErrSkip] advances progress and is left out of the results; any other
// error returns nil results.
func NewTransformProgressBar[IN any, OUT any](
	ctx context.Context,
	label string,
	slice []IN,
	yield func(IN) (OUT, error),
	opts ...option.Opt,
) ([]OUT, error) {
	slots := make([]*OUT, len(slice))
	err := runIndexedProgressBar(ctx, label, slice, func(i int, item IN) error {
		out, err := yield(item)
		if err != nil {
			return err
		}
		slots[i] = &out
		return nil
	}, opts...)
	if err != nil {
		return nil, err
	}
	results := make([]OUT, 0, len(slots))
	for _, slot := range slots {
		if slot != nil {
			results = append(results, *slot)
		}
	}
	return results, nil
}

func NewFileProgressReader(ctx context.Context, r io.Reader, label string, o ...option.Opt) (*WrapReader, error) {
	p := newProgressbarFor(ctx)
	started := false
	defer func() {
		if !started {
			p.cancel(nil)
			p.ticker.Stop()
		}
	}()
	err := option.Opts(o).Apply(p)
	if err != nil {
		p.cancel(err)
		return nil, fmt.Errorf("apply option: %w", err)
	}
	wrap := &WrapReader{r: r, p: p}
	size, err := wrap.Size()
	if err != nil {
		return nil, fmt.Errorf("size: %w", err)
	}
	p.bytes = true
	p.showRate = true
	p.showEstimate = true
	p.maxNum = size
	p.label = ansi.Text(label)
	err = p.startFileOutput(ctx)
	if err != nil {
		return nil, err
	}
	if p.io == nil {
		started = true
		return wrap, nil
	}
	p.startedAt = p.now()
	p.redrawAt = p.startedAt
	started = true
	go p.start(p.ctx) //nolint:contextcheck // p.ctx derives from ctx and is canceled by Close
	return wrap, nil
}

func (p *Progressbar) startFileOutput(ctx context.Context) error {
	impl := backend.FromContext(ctx)
	if impl != nil && impl.Backend != nil {
		return p.startRemoteOutput(ctx, impl)
	}
	err := p.bindLook(ctx)
	if err != nil {
		return err
	}
	io, err := p.makeTermIO(p.in, p.out)
	if errors.Is(err, errs.ErrNoTTY) {
		p.io = nil
		p.ticker.Stop()
		return nil
	}
	if err != nil {
		return fmt.Errorf("make io: %w", err)
	}
	p.io = io
	err = p.io.RestoreMode()
	if err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	return nil
}
