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
	lim, err := parse("64")
	if err != nil {
		t.Fatal(err)
	}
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

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		in      string
		want    rate.Limit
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
			in:   "1024",
			want: 1 << 20,
		},
		{
			in:      "2M",
			wantErr: true,
		},
		{
			in:      "-1",
			wantErr: true,
		},
	} {
		lim, err := parse(tc.in)
		if (err != nil) != tc.wantErr {
			t.Fatalf("parse(%q) error = %v", tc.in, err)
		}
		if got := rate.Limit(0); lim != nil {
			got = lim.Limit()
			if got != tc.want {
				t.Fatalf("parse(%q) = %v, want %v", tc.in, got, tc.want)
			}
		} else if tc.want != 0 {
			t.Fatalf("parse(%q) = unlimited, want %v", tc.in, tc.want)
		}
	}
}
