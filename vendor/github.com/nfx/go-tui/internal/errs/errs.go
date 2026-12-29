// Copyright 2026 Serge Smertin
// SPDX-License-Identifier: MIT

// Package errs declares the sentinel errors of go-tui. The root package
// re-exports the same values, so errors.Is matches either spelling.
package errs

import (
	"errors"
)

var (
	ErrBug                 = errors.New("bug")
	ErrUseOther            = errors.New("use other")
	ErrUnsupportedPlatform = errors.New("unsupported platform")
	ErrNoTTY               = errors.New("no tty")
	ErrNoSpace             = errors.New("no space in terminal")
	ErrInvalidOption       = errors.New("invalid option")
	ErrSkip                = errors.New("skip")
)
