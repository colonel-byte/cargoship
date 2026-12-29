// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package table

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"iter"
	"reflect"
	"strings"
	"time"
	"unicode"

	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
)

// TableIter renders rows as the iterator yields them, writing every ten.
func TableIter[T any](w io.Writer, rowTmpl string, iterator iter.Seq2[T, error], o ...option.Opt) error {
	t, err := newTable[T](w, rowTmpl, o...)
	if err != nil {
		return fmt.Errorf("table: %w", err)
	}
	for v, err := range iterator {
		if err != nil {
			return fmt.Errorf("row %d: fetch: %w", t.consumed+len(t.sortRows), err)
		}
		err = t.add(v)
		if err != nil {
			return fmt.Errorf("row %d: append: %w", t.consumed, err)
		}
	}

	return t.finish()
}

func Table[T any](w io.Writer, rowTmpl string, iterator []T, o ...option.Opt) error {
	t, err := newTable[T](w, rowTmpl, o...)
	if err != nil {
		return fmt.Errorf("table: %w", err)
	}
	for _, v := range iterator {
		err = t.add(v)
		if err != nil {
			return fmt.Errorf("row %d: append: %w", t.consumed, err)
		}
	}

	return t.finish()
}

func TableAuto[T any](w io.Writer, iterator []T, o ...option.Opt) error {
	t, err := newTable[T](w, "", o...)
	if err != nil {
		return fmt.Errorf("table: %w", err)
	}
	for _, v := range iterator {
		err = t.add(v)
		if err != nil {
			return fmt.Errorf("row %d: append: %w", t.consumed, err)
		}
	}

	return t.finish()
}

type sortColumn struct {
	meta       *fieldMetadata
	descending bool
}

// WithSortBy sorts table rows stably by the named columns.
func WithSortBy(names ...string) option.Opt {
	return option.OpT(func(t *table) error {
		if t.suppressHeaders {
			return fmt.Errorf("%w: sorting is not supported by facts", errs.ErrInvalidOption)
		}
		if len(names) == 0 {
			return fmt.Errorf("%w: at least one sort column is required", errs.ErrInvalidOption)
		}
		columns := make([]sortColumn, 0, len(names))
		for _, name := range names {
			column, err := t.sortColumn(name)
			if err != nil {
				return err
			}
			columns = append(columns, column)
		}
		t.sortCompare = func(a, b any) int {
			for _, column := range columns {
				result := t.compareColumn(column.meta.name, column.meta, a, b)
				if result != 0 {
					if column.descending {
						return -result
					}
					return result
				}
			}
			return 0
		}
		return nil
	})
}

func (t *table) sortColumn(spec string) (sortColumn, error) {
	name := strings.TrimSpace(spec)
	descending := false
	if i := strings.LastIndexFunc(name, unicode.IsSpace); i >= 0 {
		switch strings.ToLower(name[i+1:]) {
		case "asc":
			name = strings.TrimSpace(name[:i])
		case "desc":
			name = strings.TrimSpace(name[:i])
			descending = true
		}
	}
	meta, err := t.sortColumnMetadata(name)
	if err != nil {
		return sortColumn{}, err
	}
	if !t.sortableColumn(meta) {
		return sortColumn{}, fmt.Errorf(
			"%w: column %q has unsupported sort type %s",
			errs.ErrInvalidOption,
			name,
			meta.typ,
		)
	}
	return sortColumn{meta: meta, descending: descending}, nil
}

func (t *table) sortColumnMetadata(name string) (*fieldMetadata, error) {
	if name == "" {
		return nil, fmt.Errorf("%w: column name cannot be empty", errs.ErrInvalidOption)
	}
	for _, meta := range t.metadata {
		if meta.name == name {
			return meta, nil
		}
	}
	var match *fieldMetadata
	for _, meta := range t.metadata {
		if meta.header != name {
			continue
		}
		if match != nil {
			return nil, fmt.Errorf("%w: ambiguous column header %q", errs.ErrInvalidOption, name)
		}
		match = meta
	}
	if match == nil {
		return nil, fmt.Errorf("%w: unknown column %q", errs.ErrInvalidOption, name)
	}
	return match, nil
}

func (*table) sortableColumn(meta *fieldMetadata) bool {
	if meta.typ == timeType {
		return true
	}
	switch meta.kind {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Uintptr, reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func (t *table) compareColumn(name string, meta *fieldMetadata, a, b any) int {
	av, aok := t.fieldValueByPath(a, name)
	bv, bok := t.fieldValueByPath(b, name)
	if !aok || !bok {
		if aok {
			return 1
		}
		if bok {
			return -1
		}
		return 0
	}
	if meta.typ == timeType {
		at, aok := av.(time.Time)
		bt, bok := bv.(time.Time)
		if !aok || !bok {
			return 0
		}
		return at.Compare(bt)
	}
	ar, br := reflect.ValueOf(av), reflect.ValueOf(bv)
	switch meta.kind {
	case reflect.Bool:
		if ar.Bool() == br.Bool() {
			return 0
		}
		if ar.Bool() {
			return 1
		}
		return -1
	case reflect.String:
		return cmp.Compare(ar.String(), br.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return cmp.Compare(ar.Int(), br.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32,
		reflect.Uint64, reflect.Uintptr:
		return cmp.Compare(ar.Uint(), br.Uint())
	default:
		return cmp.Compare(ar.Float(), br.Float())
	}
}

func Facts[T any](w io.Writer, data T, o ...option.Opt) error {
	options := make([]option.Opt, 0, len(o)+1)
	options = append(options, option.OpT(func(t *table) error {
		t.suppressHeaders = true
		return nil
	}))
	options = append(options, o...)

	rt := reflect.TypeFor[T]()
	if rt.Kind() == reflect.Interface {
		// interface-typed input has no static schema; use the supplied value
		if any(data) == nil {
			return errors.New("facts: nil value")
		}
		rt = reflect.TypeOf(data)
	}
	t, err := newTableFor(rt, w, "", options...)
	if err != nil {
		return fmt.Errorf("facts: %w", err)
	}
	f := &facts{table: t}
	maxWidth := f.factsMaxWidth(w)
	err = f.renderFacts(data, maxWidth)
	if err != nil {
		return fmt.Errorf("facts: %w", err)
	}
	return nil
}

func WithColumnTypeFormat[T any](fn func(v T) string) option.Opt {
	return option.OpT(func(t *table) error {
		if !t.autoTemplate {
			return nil
		}
		if fn == nil {
			return errors.New("column type formatter cannot be nil")
		}
		valueType := reflect.TypeFor[T]()
		funcName := t.registerTemplateFunc("tableColumnTypeFormat", fn)
		t.ensureAutoTemplateMaps()
		t.columnTypeFormats[valueType] = funcName
		return nil
	})
}

func WithColumnFormat[T any](name string, fn func(v T) string) option.Opt {
	return option.OpT(func(t *table) error {
		if !t.autoTemplate {
			return nil
		}
		if fn == nil {
			return errors.New("column formatter cannot be nil")
		}
		meta, err := t.columnMetadata(name)
		if err != nil {
			return err
		}
		valueType := reflect.TypeFor[T]()
		if meta.typ != valueType {
			return fmt.Errorf("column %q has type %s, formatter expects %s", name, meta.typ, valueType)
		}
		funcName := t.registerTemplateFunc("tableColumnNameFormat", fn)
		t.ensureAutoTemplateMaps()
		t.columnNameFormats[name] = funcName
		return nil
	})
}

func WithColumnTemplate(name, columnTmpl string) option.Opt {
	return option.OpT(func(t *table) error {
		if !t.autoTemplate {
			return nil
		}
		_, err := t.columnMetadata(name)
		if err != nil {
			return err
		}
		if strings.TrimSpace(columnTmpl) == "" {
			return fmt.Errorf("column %q template cannot be empty", name)
		}
		t.ensureAutoTemplateMaps()
		t.columnTemplates[name] = columnTmpl
		return nil
	})
}

func WithIncludeColumns(names ...string) option.Opt {
	return option.OpT(func(t *table) error {
		if !t.autoTemplate {
			return nil
		}
		set, err := t.columnSet(names)
		if err != nil {
			return err
		}
		for name := range set {
			skipped, exists := t.skipColumns[name]
			if exists && skipped {
				return fmt.Errorf("column %q cannot be included and skipped", name)
			}
		}
		t.ensureAutoTemplateMaps()
		t.includeColumns = set
		return nil
	})
}

func WithSkipColumns(names ...string) option.Opt {
	return option.OpT(func(t *table) error {
		if !t.autoTemplate {
			return nil
		}
		set, err := t.columnSet(names)
		if err != nil {
			return err
		}
		for name := range set {
			included, exists := t.includeColumns[name]
			if exists && included {
				return fmt.Errorf("column %q cannot be included and skipped", name)
			}
		}
		t.ensureAutoTemplateMaps()
		t.skipColumns = set
		return nil
	})
}

// WithMaxWidth caps the total rendered row width and cell padding included.
func WithMaxWidth(chars int) option.Opt {
	return option.OpT(func(t *table) error {
		if chars <= 0 {
			return fmt.Errorf("%w: max width must be greater than 0", errs.ErrInvalidOption)
		}
		t.maxWidth = chars
		t.maxWidthExplicit = true
		return nil
	})
}

// WithMultilineCells renders line breaks inside cells as aligned physical rows.
func WithMultilineCells() option.Opt {
	return option.OpT(func(t *table) error {
		t.multilineCells = true
		return nil
	})
}

func WithFloat64AsPercent() option.Opt {
	return WithColumnTypeFormat(func(v float64) string {
		return percentString(v)
	})
}

func WithFloat64AsPercentPositiveColored() option.Opt {
	return option.OpT(func(t *table) error {
		return WithColumnTypeFormat(t.signedPercent)(t)
	})
}

// WithColumnGreenRedScale colors an auto-template column using a 5-step scale from green (lowest ranked values) to red
// (highest ranked values), based on unique seen-so-far values.
func WithColumnGreenRedScale(name string) option.Opt {
	return option.OpT(func(t *table) error {
		return t.setColumnScale(name, false)
	})
}

// WithColumnRedGreenScale colors an auto-template column using a 5-step scale from red (lowest ranked values) to green
// (highest ranked values), based on unique seen-so-far values.
func WithColumnRedGreenScale(name string) option.Opt {
	return option.OpT(func(t *table) error {
		return t.setColumnScale(name, true)
	})
}
