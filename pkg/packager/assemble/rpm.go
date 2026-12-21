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
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/mholt/archives"

	"github.com/colonel-byte/cargoship/pkg/helpers"
)

var (
	rpmLeadMagic   = []byte{0xed, 0xab, 0xee, 0xdb}
	rpmHeaderMagic = []byte{0x8e, 0xad, 0xe8, 0x01}
)

const (
	rpmLeadSize    = 96
	cpioHeaderSize = 110
	cpioTrailer    = "TRAILER!!!"
	cpioTypeMask   = 0o170000
	cpioRegular    = 0o100000
	// cpioMaxName is PATH_MAX: a header naming a longer path is corrupt, and would otherwise size an allocation.
	cpioMaxName = 4096
)

// isRPM reports whether an archive is an RPM, going by its name like every other format here.
func isRPM(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".rpm")
}

// rpmMemberName is a payload path as extractPath spells it: relative, with no leading "./".
func rpmMemberName(name string) string {
	return strings.TrimPrefix(path.Clean("/"+name), "/")
}

// extractRPM writes the wanted regular files of an RPM's payload under dir.
func extractRPM(ctx context.Context, rpmPath, dir string, members []string) (err error) {
	f, err := os.Open(rpmPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()

	wanted := map[string]bool{}
	for _, m := range members {
		wanted[rpmMemberName(m)] = false
	}
	if err := WalkRPM(ctx, bufio.NewReader(f), func(name string, body io.Reader) error {
		if _, ok := wanted[name]; !ok {
			return nil
		}
		if err := root.MkdirAll(path.Dir(name), helpers.ReadExecuteAllWriteUser); err != nil {
			return err
		}
		out, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, helpers.ReadAllWriteUser)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, body)
		wanted[name] = err == nil
		return errors.Join(err, out.Close())
	}); err != nil {
		return err
	}
	for name, found := range wanted {
		if !found {
			return fmt.Errorf("%s is not a regular file in the package", name)
		}
	}
	return nil
}

// WalkRPM calls fn for every regular file in an RPM's payload, named as extractPath spells it.
//
// An RPM is a 96-byte lead, a signature header, a main header and then the payload, which is a
// compressed cpio archive in the "newc" format. Nothing here reads the headers beyond their
// lengths, and no scriptlet is ever run. fn need not drain body.
func WalkRPM(ctx context.Context, r io.Reader, fn func(name string, body io.Reader) error) error {
	payload, err := rpmPayload(ctx, r)
	if err != nil {
		return err
	}
	return walkCPIO(payload, func(name string, mode uint64, body io.Reader) error {
		if mode&cpioTypeMask != cpioRegular {
			return nil
		}
		return fn(rpmMemberName(name), body)
	})
}

// rpmPayload skips the lead and both headers and returns the decompressed payload.
func rpmPayload(ctx context.Context, r io.Reader) (io.Reader, error) {
	lead := make([]byte, rpmLeadSize)
	if _, err := io.ReadFull(r, lead); err != nil || !bytes.HasPrefix(lead, rpmLeadMagic) {
		return nil, errors.New("not an RPM package")
	}
	// Only the signature header is padded, to the 8-byte boundary the main header starts on.
	for _, padded := range []bool{true, false} {
		if err := skipRPMHeader(r, padded); err != nil {
			return nil, err
		}
	}
	format, stream, err := archives.Identify(ctx, "", r)
	if err != nil {
		return nil, fmt.Errorf("unsupported RPM payload compression: %w", err)
	}
	decompressor, ok := format.(archives.Decompressor)
	if !ok {
		return nil, fmt.Errorf("unsupported RPM payload format %T", format)
	}
	return decompressor.OpenReader(stream)
}

// skipRPMHeader reads past one header structure: 16 bytes of preamble, an index and a data store.
func skipRPMHeader(r io.Reader, padded bool) error {
	preamble := make([]byte, 16)
	if _, err := io.ReadFull(r, preamble); err != nil || !bytes.HasPrefix(preamble, rpmHeaderMagic) {
		return errors.New("malformed RPM header")
	}
	size := int64(binary.BigEndian.Uint32(preamble[8:12]))*16 + int64(binary.BigEndian.Uint32(preamble[12:16]))
	if padded {
		size += (8 - size%8) % 8
	}
	_, err := io.CopyN(io.Discard, r, size)
	return err
}

// walkCPIO calls fn for every entry of a newc cpio stream. fn need not drain body.
//
// RPM writes a set of hard links as entries sharing an inode, every one empty but the last, which
// carries the data. Each name is given that data, so a link read by name is never an empty file.
func walkCPIO(r io.Reader, fn func(name string, mode uint64, body io.Reader) error) error {
	// links is the names of each inode's hard links that came without data, still waiting for it.
	links := map[uint64][]string{}
	header := make([]byte, cpioHeaderSize)
	for {
		if _, err := io.ReadFull(r, header); err != nil {
			return fmt.Errorf("reading cpio header: %w", err)
		}
		// 070701 is newc and 070702 is newc with a checksum; a payload over 4 GiB uses another format.
		if magic := string(header[:6]); magic != "070701" && magic != "070702" {
			return fmt.Errorf("unsupported cpio format %q", magic)
		}
		// Thirteen 8-digit hex fields follow the magic: inode, mode, uid, gid, nlink, mtime, filesize, four device numbers, namesize, check.
		field := func(i int) (uint64, error) {
			return strconv.ParseUint(string(header[6+8*i:14+8*i]), 16, 32)
		}
		inode, errInode := field(0)
		mode, errMode := field(1)
		nlink, errLink := field(4)
		size, errSize := field(6)
		nameSize, errName := field(11)
		if err := errors.Join(errInode, errMode, errLink, errSize, errName); err != nil {
			return fmt.Errorf("malformed cpio header: %w", err)
		}
		if nameSize > cpioMaxName {
			return fmt.Errorf("malformed cpio header: a name of %d bytes", nameSize)
		}

		// The name is padded so the header and name together end on a 4-byte boundary.
		name := make([]byte, nameSize+(4-(cpioHeaderSize+nameSize)%4)%4)
		if _, err := io.ReadFull(r, name); err != nil {
			return fmt.Errorf("reading cpio name: %w", err)
		}
		entry := string(bytes.TrimRight(name[:nameSize], "\x00"))
		if entry == cpioTrailer {
			// Links whose data never came are empty files that happen to be linked.
			for _, inode := range slices.Sorted(maps.Keys(links)) {
				for _, link := range links[inode] {
					if err := fn(link, cpioRegular, strings.NewReader("")); err != nil {
						return err
					}
				}
			}
			return nil
		}

		linked := mode&cpioTypeMask == cpioRegular && nlink > 1
		if linked && size == 0 {
			links[inode] = append(links[inode], entry)
			continue
		}

		body := io.LimitReader(r, int64(size))
		if earlier := links[inode]; linked && len(earlier) > 0 {
			delete(links, inode)
			if err := fanOut(body, append(earlier, entry), func(link string, data io.Reader) error {
				return fn(link, mode, data)
			}); err != nil {
				return err
			}
		} else if err := fn(entry, mode, body); err != nil {
			return err
		}
		// Whatever fn left unread, then the padding that ends the data on a 4-byte boundary.
		if _, err := io.Copy(io.Discard, body); err != nil {
			return err
		}
		if _, err := io.CopyN(io.Discard, r, int64((4-size%4)%4)); err != nil {
			return err
		}
	}
}

// fanOut hands the one body to fn once per name, from a temporary file, since a stream reads once.
func fanOut(body io.Reader, names []string, fn func(name string, data io.Reader) error) (err error) {
	spool, err := os.CreateTemp("", "cargoship-rpm-link-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, spool.Close(), os.Remove(spool.Name())) }()

	if _, err := io.Copy(spool, body); err != nil {
		return err
	}
	for _, name := range names {
		if _, err := spool.Seek(0, io.SeekStart); err != nil {
			return err
		}
		if err := fn(name, spool); err != nil {
			return err
		}
	}
	return nil
}
