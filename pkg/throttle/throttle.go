// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package throttle caps how fast file uploads to the fleet leave this machine.
package throttle

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sync"

	"github.com/dustin/go-humanize"
	"github.com/k0sproject/rig/v2/remotefs"
	"golang.org/x/time/rate"
)

// EnvLimit names the cap per second, shared by every host, as a size such as 512KiB, 4MiB or 1GiB.
// shortcut: an environment variable and a process-wide limiter, replace with a flag and config key if this graduates.
const EnvLimit = "CARGOSHIP_UPLOAD_LIMIT"

// chunk bounds one read, so the pause between writes stays short at low rates.
const chunk = 32 << 10

var limiter = sync.OnceValues(func() (*rate.Limiter, error) {
	bytes, err := ParseRate(os.Getenv(EnvLimit))
	if bytes == 0 {
		return nil, err
	}
	return rate.NewLimiter(rate.Limit(bytes), chunk), nil
})

// ParseRate reads a limit as bytes per second; empty or zero is unlimited, and a bare number is bytes.
func ParseRate(v string) (uint64, error) {
	if v == "" {
		return 0, nil
	}
	bytes, err := humanize.ParseBytes(v)
	if err != nil {
		return 0, fmt.Errorf("%s=%q: want a size per second such as 512KiB, 4MiB or 1GiB", EnvLimit, v)
	}
	return bytes, nil
}

// FS returns fsys with writes through CopyFrom held to the configured rate.
func FS(fsys remotefs.FS) (remotefs.FS, error) {
	lim, err := limiter()
	if lim == nil {
		return fsys, err
	}
	return limitedFS{fsys, lim}, nil
}

type limitedFS struct {
	remotefs.FS
	lim *rate.Limiter
}

func (l limitedFS) OpenFile(name string, flag int, perm fs.FileMode) (remotefs.File, error) {
	f, err := l.FS.OpenFile(name, flag, perm)
	if err != nil {
		return nil, err
	}
	return limitedFile{f, l.lim}, nil
}

type limitedFile struct {
	remotefs.File
	lim *rate.Limiter
}

func (l limitedFile) CopyFrom(src io.Reader) (int64, error) {
	return l.File.CopyFrom(reader{src, l.lim})
}

type reader struct {
	src io.Reader
	lim *rate.Limiter
}

func (r reader) Read(p []byte) (int, error) {
	n, err := r.src.Read(p[:min(len(p), r.lim.Burst())])
	if n > 0 {
		// Background: the remote command the bytes feed is what the caller's context cancels.
		if werr := r.lim.WaitN(context.Background(), n); werr != nil {
			return n, werr
		}
	}
	return n, err
}
