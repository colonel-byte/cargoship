// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package choice

import (
	"context"
	"fmt"
	"iter"
	"reflect"
	"sort"

	"github.com/nfx/go-tui/internal/backend"
	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/term"
)

type mapKV[K comparable, V any] struct {
	Key   K
	Value V
}

// mapKey projects the key of a map entry that the map widgets built.
func mapKey[K comparable, V any](item any) any {
	kv, _ := item.(mapKV[K, V]) //nolint:errcheck // the widget only holds its own entries
	return kv.Key
}

// mapValue projects the value of a map entry that the map widgets built.
func mapValue[K comparable, V any](item any) any {
	kv, _ := item.(mapKV[K, V]) //nolint:errcheck // the widget only holds its own entries
	return kv.Value
}

func DropdownKV[K comparable, V any](
	ctx context.Context,
	label string,
	items map[K]V,
	opts ...option.Opt,
) (K, V, error) {
	var zeroK K
	var zeroV V
	kvs := make([]mapKV[K, V], 0, len(items))
	for k, v := range items {
		kvs = append(kvs, mapKV[K, V]{k, v})
	}
	sort.Slice(kvs, func(i, j int) bool {
		// sort by key, use fmt to convert to string
		return fmt.Sprintf("%v", kvs[i].Key) < fmt.Sprintf("%v", kvs[j].Key)
	})
	// the theme presents the entries, projected to their keys
	opts = append([]option.Opt{WithTemplate("(label .Key)")}, opts...)
	anyKVs := make([]any, len(kvs))
	for i, kv := range kvs {
		anyKVs[i] = kv
	}
	target := choiceTarget{
		typ:  reflect.TypeFor[K](),
		proj: mapKey[K, V],
	}
	i, err := pickIndex(ctx, label, anyKVs, target, opts)
	if err != nil {
		return zeroK, zeroV, err
	}
	return kvs[i].Key, kvs[i].Value, nil
}

func Dropdown[T any](ctx context.Context, label string, items []T, opts ...option.Opt) (T, error) {
	var zero T
	// apparently, there's no other non-reflective way around
	anyItems := make([]any, len(items))
	for i, v := range items {
		anyItems[i] = v
	}
	i, err := pickIndex(ctx, label, anyItems, targetOf[T](), opts)
	if err != nil {
		return zero, err
	}
	// we know i is valid
	return items[i], nil
}

func DropdownLazy[V any](ctx context.Context, label string, itemFn iter.Seq2[V, error], o ...option.Opt) (V, error) {
	var zero V
	if itemFn == nil {
		return zero, errs.ErrInvalidOption
	}
	d := newDropdown(ctx)
	d.Label = label
	d.target = targetOf[V]()
	err := option.Opts(o).Apply(d)
	if err != nil {
		return zero, err
	}
	// validate everything that can fail before the producer starts
	err = d.parseTemplates()
	if err != nil {
		return zero, fmt.Errorf("templates: %w", err)
	}
	err = ctx.Err()
	if err != nil {
		return zero, err
	}
	// The producer belongs to this call and stops on every return path.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	d.Ctx = ctx
	seq := iter.Seq2[any, error](func(yield func(any, error) bool) {
		for value, err := range itemFn {
			if !yield(value, err) {
				return
			}
		}
	})
	terminal := term.Default.OutputIsTerminalFor(ctx, d.out)
	var index int
	impl := term.Default.PromptBackendFor(ctx)
	if impl != nil {
		index, err = d.selectLazyRemote(ctx, seq, impl)
	} else if terminal {
		d.startLazyProducer(ctx, seq)
		index, err = d.selectIndex(ctx)
	} else {
		index, err = d.answerLazyFromDefault(ctx, seq)
	}
	if err != nil {
		return zero, err
	}
	if terminal {
		err = d.themedAnswer(label, index)
		if err != nil {
			return zero, fmt.Errorf("answer: %w", err)
		}
	}
	item := d.Items[index]
	value, ok := item.(V)
	if !ok && item != nil {
		return zero, fmt.Errorf("%w: expected %T, got %T", errs.ErrBug, zero, item)
	}
	return value, nil
}

// selectLazyRemote collects a finite source before dispatching its choices.
func (d *dropdown) selectLazyRemote(
	ctx context.Context,
	source iter.Seq2[any, error],
	impl backend.Backend,
) (int, error) {
	d.startLazyProducer(ctx, source)
	for {
		select {
		case <-ctx.Done():
			return -1, ctx.Err()
		case item, ok := <-d.itItems:
			if !ok {
				err := ctx.Err()
				if err != nil {
					return -1, err
				}
				if len(d.Items) == 0 {
					return -1, errs.ErrSkip
				}
				return d.chooseRemote(ctx, impl)
			}
			if item.err != nil {
				return -1, item.err
			}
			if len(d.Items) >= 10000 {
				return -1, fmt.Errorf("%w: lazy choice limit 10000 reached", errs.ErrBug)
			}
			d.Items = append(d.Items, item.item)
		}
	}
}

func DropdownIndex(ctx context.Context, label string, items []any, o ...option.Opt) (int, error) {
	return pickIndex(ctx, label, items, choiceTarget{}, o)
}

// pickIndex runs a dropdown whose typed defaults have the type of target.
func pickIndex(ctx context.Context, label string, items []any, target choiceTarget, o []option.Opt) (int, error) {
	d := newDropdown(ctx)
	d.target = target
	err := option.Opts(o).Apply(d)
	if err != nil {
		return -1, err
	}
	return d.pick(ctx, label, items)
}
