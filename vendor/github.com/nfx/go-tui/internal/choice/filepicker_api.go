// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

package choice

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/nfx/go-tui/internal/errs"
	"github.com/nfx/go-tui/internal/option"
	"github.com/nfx/go-tui/internal/term"
)

func WithExtensions(exts ...string) option.Opt {
	return option.OpT(func(f *filePicker) error {
		for _, ext := range exts {
			f.extensions[strings.ToLower(ext)] = true
		}
		return nil
	})
}

func WithStartDir(dir string) option.Opt {
	return option.OpT(func(f *filePicker) error {
		f.start = dir
		return nil
	})
}

func WithIgnoreUp() option.Opt {
	return option.OpT(func(f *filePicker) error {
		f.ignoreUp = true
		return nil
	})
}

func WithIgnoreDirs() option.Opt {
	return option.OpT(func(f *filePicker) error {
		f.ignoreDirs = true
		return nil
	})
}

func WithShowHidden() option.Opt {
	return option.OpT(func(f *filePicker) error {
		f.showHidden = true
		return nil
	})
}

func FilePicker(ctx context.Context, title string, o ...option.Opt) (string, error) {
	f, d, err := newFilePicker(ctx, o...)
	if err != nil {
		return "", err
	}
	if term.Default.BatchPresentation(ctx) {
		return "", errs.ErrUnsupportedPlatform
	}
	return f.walk(ctx, title, d, o)
}

// walk follows directory selections until it resolves a file path.
func (f *filePicker) walk(ctx context.Context, title string, d *dropdown, o []option.Opt) (string, error) {
	stack := []os.DirEntry{
		&dirEntry{name: f.start, isDir: true},
	}
	terminal := term.Default.OutputIsTerminalFor(ctx, d.out)
	if !terminal && !d.canAnswer() {
		// nothing can answer, so no directory is walked
		return "", option.NoDefault(title)
	}
	visited := walked{}
	for stack[len(stack)-1].IsDir() {
		dirName := f.joinStack(stack)
		if !terminal && visited.revisits(dirName) {
			return "", option.BadDefault("walks %s again", dirName)
		}
		entries, err := f.list(dirName)
		if err != nil {
			return "", err
		}
		if d == nil {
			d, err = f.nextDropdown(ctx, o)
			if err != nil {
				return "", err
			}
		}
		entry, err := f.step(ctx, d, title, dirName, entries)
		if err != nil {
			return "", err
		}
		if !entry.IsDir() {
			path := filepath.Join(dirName, entry.Name())
			err = f.answer(ctx, d, title, path)
			if err != nil {
				return "", err
			}
			return path, nil
		}
		d = nil
		if entry.Name() == ".." {
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		stack = append(stack, entry)
	}
	return stack[len(stack)-1].Name(), nil
}
