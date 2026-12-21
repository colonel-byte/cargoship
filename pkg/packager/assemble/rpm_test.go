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

package assemble

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"
)

// cpioEntry writes one newc entry, padded the way the format requires.
func cpioEntry(buf *bytes.Buffer, name string, mode uint32, body string) {
	fields := make([]uint32, 13)
	fields[1] = mode
	fields[6] = uint32(len(body))
	fields[11] = uint32(len(name) + 1)
	buf.WriteString("070701")
	for _, f := range fields {
		fmt.Fprintf(buf, "%08X", f)
	}
	buf.WriteString(name + "\x00")
	buf.Write(make([]byte, (4-buf.Len()%4)%4))
	buf.WriteString(body)
	buf.Write(make([]byte, (4-buf.Len()%4)%4))
}

// rpmHeader writes a header structure with one index entry and a data store of the given size.
func rpmHeader(buf *bytes.Buffer, store int, padded bool) {
	buf.Write(rpmHeaderMagic)
	buf.Write(make([]byte, 4))
	buf.Write(binary.BigEndian.AppendUint32(nil, 1))
	buf.Write(binary.BigEndian.AppendUint32(nil, uint32(store)))
	size := 16 + store
	if padded {
		size += (8 - size%8) % 8
	}
	buf.Write(make([]byte, size))
}

// testRPM builds a file with an RPM's framing around a compressed cpio payload.
func testRPM(t *testing.T, compress func(*testing.T, *bytes.Buffer, []byte)) string {
	t.Helper()
	var payload bytes.Buffer
	cpioEntry(&payload, "./usr/share/selinux/packages", 0o040755, "")
	cpioEntry(&payload, "./usr/share/selinux/packages/k3s.pp", 0o100600, "policy")
	cpioEntry(&payload, "./usr/share/doc/README", 0o100644, "readme\n")
	cpioEntry(&payload, cpioTrailer, 0, "")

	var rpm bytes.Buffer
	rpm.Write(rpmLeadMagic)
	rpm.Write(make([]byte, rpmLeadSize-len(rpmLeadMagic)))
	rpmHeader(&rpm, 5, true)
	rpmHeader(&rpm, 7, false)
	compress(t, &rpm, payload.Bytes())

	path := filepath.Join(t.TempDir(), "policy.noarch.rpm")
	require.NoError(t, os.WriteFile(path, rpm.Bytes(), 0o600))
	return path
}

func TestExtractRPM(t *testing.T) {
	compressors := map[string]func(*testing.T, *bytes.Buffer, []byte){
		"gzip": func(t *testing.T, out *bytes.Buffer, payload []byte) {
			w := gzip.NewWriter(out)
			_, err := w.Write(payload)
			require.NoError(t, err)
			require.NoError(t, w.Close())
		},
		"zstd": func(t *testing.T, out *bytes.Buffer, payload []byte) {
			w, err := zstd.NewWriter(out)
			require.NoError(t, err)
			_, err = w.Write(payload)
			require.NoError(t, err)
			require.NoError(t, w.Close())
		},
	}
	tests := []struct {
		name    string
		member  string
		want    string
		wantErr string
	}{
		{
			name:   "relative path",
			member: "usr/share/selinux/packages/k3s.pp",
			want:   "policy",
		},
		{
			name:   "path as the payload spells it",
			member: "./usr/share/doc/README",
			want:   "readme\n",
		},
		{
			name:    "missing member",
			member:  "usr/share/selinux/packages/rke2.pp",
			wantErr: "is not a regular file in the package",
		},
		{
			name:    "directory",
			member:  "usr/share/selinux/packages",
			wantErr: "is not a regular file in the package",
		},
	}
	for compression, compress := range compressors {
		for _, tt := range tests {
			t.Run(compression+"/"+tt.name, func(t *testing.T) {
				dir := t.TempDir()
				err := extractRPM(t.Context(), testRPM(t, compress), dir, []string{tt.member})
				if tt.wantErr != "" {
					require.ErrorContains(t, err, tt.wantErr)
					return
				}
				require.NoError(t, err)
				got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(tt.member)))
				require.NoError(t, err)
				require.Equal(t, tt.want, string(got))
			})
		}
	}
}

func TestExtractRPMRejectsOtherFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not.rpm")
	require.NoError(t, os.WriteFile(path, bytes.Repeat([]byte("x"), 200), 0o600))
	require.ErrorContains(t, extractRPM(t.Context(), path, t.TempDir(), []string{"a"}), "not an RPM package")
}

// cpioLink writes one entry of a hard-link set: RPM gives every link the inode and leaves all but the last empty.
func cpioLink(buf *bytes.Buffer, name string, inode uint32, body string) {
	start := buf.Len()
	cpioEntry(buf, name, 0o100644, body)
	header := buf.Bytes()[start:]
	copy(header[6:14], fmt.Sprintf("%08X", inode))
	copy(header[6+8*4:14+8*4], fmt.Sprintf("%08X", 2))
}

func TestWalkCPIOGivesEveryHardLinkTheData(t *testing.T) {
	var payload bytes.Buffer
	cpioLink(&payload, "./usr/bin/first", 7, "")
	cpioEntry(&payload, "./usr/bin/other", 0o100644, "other")
	cpioLink(&payload, "./usr/bin/second", 7, "shared")
	cpioLink(&payload, "./usr/bin/empty", 9, "")
	cpioEntry(&payload, cpioTrailer, 0, "")

	got := map[string]string{}
	require.NoError(t, walkCPIO(&payload, func(name string, _ uint64, body io.Reader) error {
		b, err := io.ReadAll(body)
		got[name] = string(b)
		return err
	}))
	require.Equal(t, map[string]string{
		"./usr/bin/first":  "shared",
		"./usr/bin/other":  "other",
		"./usr/bin/second": "shared",
		"./usr/bin/empty":  "",
	}, got)
}

func TestWalkCPIORefusesAnOversizedName(t *testing.T) {
	var payload bytes.Buffer
	cpioEntry(&payload, "./usr/bin/tool", 0o100644, "tool")
	copy(payload.Bytes()[6+8*11:14+8*11], "FFFFFFFF")

	err := walkCPIO(&payload, func(string, uint64, io.Reader) error { return nil })
	require.ErrorContains(t, err, "malformed cpio header")
}
