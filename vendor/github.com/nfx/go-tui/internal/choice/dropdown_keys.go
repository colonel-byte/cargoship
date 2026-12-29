// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package choice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/nfx/go-tui/internal/ansi"
	"github.com/nfx/go-tui/internal/term"
	"github.com/nfx/go-tui/internal/trie"
)

// hintMatches looks up prefix hints in the labels of items without drawing them.
func (d *dropdown) hintMatches(items []any) func(string) ([]int, error) {
	return func(hint string) ([]int, error) {
		t := trie.NewTrie()
		for i, item := range items {
			label, err := d.searchText(item)
			if err != nil {
				return nil, err
			}
			t.Add(label, i)
		}
		return trie.HintFromTrie(t)(hint)
	}
}

// searchText returns searchable item content without theme decoration.
func (d *dropdown) searchText(item any) (ansi.Text, error) {
	err := d.bindOnce()
	if err != nil {
		return nil, err
	}
	return d.projectContent(d.slot.value, item)
}

// setItem renders and indexes item at i.
func (d *dropdown) setItem(i int, item any) error {
	search, err := d.renderStates(i, item)
	if err != nil {
		return err
	}
	d.trie.Add(search, i)
	d.activeWidths[i] = d.active[i].Width()
	d.widths[i] = d.inactive[i].Width()
	d.longest = max(d.longest, d.widths[i], d.activeWidths[i])
	return nil
}

func (d *dropdown) loadItem(io *term.IO, frame *bytes.Buffer, it itPair, more bool, space int) error {
	if !more {
		d.iterDone = true
		d.itItems = nil
		return nil
	}
	if it.err != nil {
		errs := []error{it.err}
		err := io.Clear(space, frame)
		if err != nil {
			errs = append(errs, fmt.Errorf("clear: %w", err))
		}
		_, err = frame.WriteTo(io)
		if err != nil {
			errs = append(errs, fmt.Errorf("write: %w", err))
		}
		return errors.Join(errs...)
	}
	err := d.addItem(io.Height, it.item)
	if err != nil {
		return err
	}
	var errs []error
	err = io.Clear(space, frame)
	if err != nil {
		errs = append(errs, fmt.Errorf("clear: %w", err))
	}
	_, err = frame.WriteTo(io)
	if err != nil {
		errs = append(errs, fmt.Errorf("write: %w", err))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// addItem appends an item and refreshes derived state. Until the user moves
// the selection, it stays on the first row, which is the best-ranked item.
func (d *dropdown) addItem(height int, item any) error {
	var current = -1 // original index of the item the user moved to
	if pos := d.offset + d.selected; d.moved && pos >= 0 && pos < len(d.relevant) {
		current = d.relevant[pos]
	}
	d.Items = append(d.Items, item)
	d.active = append(d.active, nil)
	d.activeWidths = append(d.activeWidths, 0)
	d.inactive = append(d.inactive, nil)
	d.widths = append(d.widths, 0)
	d.content = append(d.content, nil)
	d.search = append(d.search, "")
	err := d.setItem(len(d.Items)-1, item)
	if err != nil {
		return fmt.Errorf("set item: %w", err)
	}
	if d.seedLazy && !d.seeded && !d.isOther(len(d.Items)-1) {
		matches, err := d.target.matches(d.def.Raw, []any{item})
		d.seeded = err == nil && len(matches) == 1
		d.seedIdx = len(d.Items) - 1
	}
	d.relevant = d.matching(string(d.typed))
	capacity := max(1, height/2)
	if pos := slices.Index(d.relevant, current); current >= 0 && pos >= 0 {
		// ranking may reorder rows, keep the user on the same item
		d.offset = min(d.offset, pos)
		if pos-d.offset >= capacity {
			d.offset = pos - capacity + 1
		}
		d.selected = pos - d.offset
	}
	d.displayed = d.relevant[min(d.offset, len(d.relevant)):]
	d.displayed = d.displayed[:min(len(d.displayed), capacity)]
	return nil
}

// matching returns relevant item indexes for the prefix, ranked by
// the [WithDefault] hint when there is one.
func (d *dropdown) matching(prefix string) []int {
	relevant := d.trie.Prefix(prefix)
	if d.rankHint != "" {
		d.rankByLevenstein(relevant, d.rankHint)
	}
	d.seedFirst(relevant)
	return relevant
}

// pressKeyRune updates dropdown state for an already-read key. It returns the
// position in relevant that the key confirms, or -1 to keep the dropdown open.
func (d *dropdown) pressKeyRune(io *term.IO, key rune, displayed, space int) int {
	switch key {
	case '↑':
		d.pressUp(displayed)
		return -1
	case '↓':
		d.pressDown(displayed)
		return -1
	case term.KeyEscape, term.KeyIgnored:
		return -1
	case term.KeyEnter:
		pos := d.offset + d.selected
		if pos < 0 || pos >= len(d.relevant) {
			return -1
		}
		return pos
	case 0x7f: // backspace
		next := []rune(string(d.typed))
		if len(next) > 0 {
			next = next[:len(next)-1]
		}
		return d.filterKey(io, string(next), displayed, space)
	default:
		return d.filterKey(io, string(d.typed)+string(key), displayed, space)
	}
}

// filterKey replaces the filter text. It returns 0 when a single match can
// answer right away, and -1 otherwise.
func (d *dropdown) filterKey(io *term.IO, text string, displayed, space int) int {
	if d.filterWith(text, displayed, space, io.Height/2) {
		return 0
	}
	return -1
}

// pressKey applies the next key, or clears the frame on resize so the caller
// redraws with the new geometry.
func (d *dropdown) pressKey(
	ctx context.Context,
	tio *term.IO,
	frame *bytes.Buffer,
	space, displayed int,
) (i int, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	keys := tio.ReadEvents(ctx, nil)
	var ev term.KeyEvent
	select {
	case e, ok := <-keys:
		tio.AwaitReader()
		if !ok {
			return -1, d.Ctx.Err()
		}
		ev = e
	case <-tio.OnResize:
		cancel()
		// an unreceived key stays with the input for the next read
		tio.AwaitReader()
		return -1, tio.Clear(space, frame)
	}
	if ev.Err != nil {
		return -1, ev.Err
	}
	err = tio.Clear(space, frame)
	if err != nil {
		return -1, err
	}
	i = d.pressKeyRune(tio, ev.Key, displayed, space)
	if i >= 0 {
		// the caller clears the frame once, so a second clear would erase rows above it
		frame.Reset()
		return i, nil
	}
	return -1, nil
}

// clearFrame removes the last render without drawing a new frame.
func (d *dropdown) clearFrame(io *term.IO, frame *bytes.Buffer, space int) error {
	if space < 1 {
		return nil
	}
	if io.Vp != nil && io.Vp.FixedHeight {
		err := io.Clear(space, io)
		if err != nil {
			return fmt.Errorf("clear: %w", err)
		}
		return nil
	}
	err := io.Clear(space, frame)
	if err != nil {
		return fmt.Errorf("clear: %w", err)
	}
	_, err = frame.WriteTo(io)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

func (d *dropdown) pressUp(displayed int) {
	d.moved = true
	if d.offset > 0 && d.selected == 0 { // page up
		d.offset--
		d.displayed = d.relevant[d.offset : d.offset+displayed]
	} else if d.selected > 0 {
		d.selected--
	}
}

func (d *dropdown) pressDown(displayed int) {
	d.moved = true
	if d.offset+displayed < len(d.relevant) { // page down
		d.offset++
		d.displayed = d.relevant[d.offset : d.offset+displayed]
	} else if d.selected < displayed-1 {
		d.selected++
	}
}

func (d *dropdown) pressBackspace(io *term.IO) {
	if len(d.typed) == 0 {
		return
	}
	d.typed = d.typed[:len(d.typed)-1]
	d.relevant = d.matching(string(d.typed))
	d.displayed = d.relevant[:min(len(d.relevant), io.Height/2)]
	d.selected = 0
	d.offset = 0
	d.moved = false
}

// filterWith replaces the current filter text and refreshes matching rows.
func (d *dropdown) filterWith(text string, displayed, space, height int) bool {
	prevTyped := string(d.typed)
	prevRelevant := d.relevant
	d.typed = []rune(text)
	d.relevant = d.matching(text)
	if d.OneReturn && len(d.relevant) == 1 && !d.isOther(d.relevant[0]) {
		return true
	}
	if len(d.relevant) == 0 {
		d.typed = []rune(prevTyped)
		d.relevant = prevRelevant
		return false
	}
	limit := min(len(d.relevant), displayed, space)
	if utf8.RuneCountInString(text) < utf8.RuneCountInString(prevTyped) {
		limit = min(len(d.relevant), height)
	}
	d.displayed = d.relevant[:limit]
	d.selected = 0
	d.offset = 0
	d.moved = false
	return false
}

func (d *dropdown) pressAny(key rune, displayed, space int) bool {
	d.typed = append(d.typed, key)
	d.relevant = d.matching(string(d.typed))
	if d.OneReturn && len(d.relevant) == 1 && !d.isOther(d.relevant[0]) {
		return true
	}
	if len(d.relevant) == 0 {
		d.typed = d.typed[:len(d.typed)-1]
		d.relevant = d.matching(string(d.typed))
		return false
	}
	d.displayed = d.relevant[:min(len(d.relevant), displayed, space)]
	d.selected = 0
	d.offset = 0
	d.moved = false
	return false
}
