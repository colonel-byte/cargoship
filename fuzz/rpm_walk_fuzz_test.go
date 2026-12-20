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

package fuzz

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/colonel-byte/cargoship/pkg/packager/assemble"
	"github.com/stretchr/testify/require"
)

// fuzzRPM frames a gzipped cpio payload the way an RPM does: a lead, then two headers with empty stores.
func fuzzRPM(f *testing.F, cpio string) []byte {
	f.Helper()
	var rpm bytes.Buffer
	rpm.Write([]byte{0xed, 0xab, 0xee, 0xdb})
	rpm.Write(make([]byte, 92))
	for range 2 {
		rpm.Write([]byte{0x8e, 0xad, 0xe8, 0x01})
		rpm.Write(make([]byte, 12))
	}
	gz := gzip.NewWriter(&rpm)
	_, err := gz.Write([]byte(cpio))
	require.NoError(f, err)
	require.NoError(f, gz.Close())
	return rpm.Bytes()
}

// FuzzWalkRPM asserts that WalkRPM, which reads an RPM fetched from wherever a definition names,
// never panics, and never hands back a name that could leave the directory it is extracted into.
//
// A member's shasum is checked only after it is extracted, so the archive is parsed before
// anything has vouched for it.
func FuzzWalkRPM(f *testing.F) {
	// One regular file, "a" holding "hi", then the trailer.
	file := "070701" + strings.Repeat("0", 8) + "000081A4" + strings.Repeat("0", 16) + "00000001" + strings.Repeat("0", 8) + "00000002" + strings.Repeat("0", 32) + "00000002" + strings.Repeat("0", 8) + "a\x00hi\x00\x00"
	trailer := "070701" + strings.Repeat("0", 88) + "0000000B" + strings.Repeat("0", 8) + "TRAILER!!!\x00\x00\x00\x00"

	f.Add(fuzzRPM(f, file+trailer))
	f.Add(fuzzRPM(f, trailer))
	f.Add(fuzzRPM(f, file))
	f.Add(fuzzRPM(f, ""))
	f.Add([]byte{})
	f.Add([]byte{0xed, 0xab, 0xee, 0xdb})

	f.Fuzz(func(t *testing.T, data []byte) {
		// The error is not the property: nearly every input is not an RPM.
		_ = assemble.WalkRPM(context.Background(), bytes.NewReader(data), func(name string, body io.Reader) error { //nolint:errcheck
			require.False(t, strings.HasPrefix(name, "/"), "an absolute name %q", name)
			require.NotContains(t, strings.Split(name, "/"), "..", "a name %q that climbs out", name)
			_, err := io.Copy(io.Discard, io.LimitReader(body, 1<<20))
			return err
		})
	})
}
