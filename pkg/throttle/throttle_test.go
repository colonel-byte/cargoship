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

package throttle

import (
	"bytes"
	"io"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestReaderHoldsRate(t *testing.T) {
	// 64 KiB/s with a 32 KiB burst: 96 KiB takes about a second past the burst.
	lim := rate.NewLimiter(64<<10, chunk)
	data := bytes.Repeat([]byte{1}, 96<<10)
	start := time.Now()
	got, err := io.ReadAll(reader{bytes.NewReader(data), lim})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("throttled read changed the bytes")
	}
	if d := time.Since(start); d < 800*time.Millisecond || d > 3*time.Second {
		t.Fatalf("96 KiB at 64 KiB/s took %s, want about 1s", d)
	}
}

func TestParseRate(t *testing.T) {
	for _, tc := range []struct {
		in      string
		want    uint64
		wantErr bool
	}{
		{
			in:   "",
			want: 0,
		},
		{
			in:   "0",
			want: 0,
		},
		{
			in:   "1KiB",
			want: 1 << 10,
		},
		{
			in:   "1MiB",
			want: 1 << 20,
		},
		{
			in:   "1Mib",
			want: 1 << 20,
		},
		{
			in:   "1GiB",
			want: 1 << 30,
		},
		{
			in:   "1.5 MiB",
			want: 3 << 19,
		},
		{
			in:   "1MB",
			want: 1000000,
		},
		{
			in:   "4096",
			want: 4096,
		},
		{
			in:      "fast",
			wantErr: true,
		},
		{
			in:      "-1MiB",
			wantErr: true,
		},
		{
			in:      "1MiB/s",
			wantErr: true,
		},
	} {
		got, err := ParseRate(tc.in)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseRate(%q) error = %v, want error %v", tc.in, err, tc.wantErr)
		}
		if got != tc.want {
			t.Fatalf("ParseRate(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestNewWithoutALimitLeavesTheFilesystemAlone(t *testing.T) {
	lim, err := New("")
	if err != nil || lim != nil {
		t.Fatalf("New(\"\") = %v, %v, want a nil limiter", lim, err)
	}
	if got := lim.FS(nil); got != nil {
		t.Fatalf("an unlimited FS wrapped its filesystem: %v", got)
	}
	if _, err := New("fast"); err == nil {
		t.Fatal("New(\"fast\") accepted a limit that is not a size")
	}
}
