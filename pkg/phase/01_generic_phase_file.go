// Copyright 2023 k0sctl authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from k0sctl:
// https://github.com/k0sproject/k0sctl
//
// Modifications Copyright 2026 colonel-byte.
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

package phase

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/pkg/throttle"
	"github.com/k0sproject/rig/v2/remotefs"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

func (p *GenericPhase) ensureDir(ctx context.Context, h *cluster.Host, dir, perm, owner string) error {
	logger.From(ctx).Debug("ensuring directory exists", "host", h, "dir", dir)
	// Not FileExist: that is test -f, false for every directory.
	created := !pathExists(h, dir)
	if created {
		targetPerm := perm
		if targetPerm == "" {
			targetPerm = "0755"
		}
		// The topmost directory about to be made, so relabelUploads covers the whole new chain.
		top := dir
		for parent := path.Dir(top); parent != top && !pathExists(h, parent); parent = path.Dir(top) {
			top = parent
		}
		h.Metadata.CreatedDirs = append(h.Metadata.CreatedDirs, top)

		err := p.Wet(func() error {
			mode := fs.FileMode(0o755)
			if v, perr := strconv.ParseUint(targetPerm, 8, 32); perr == nil {
				mode = fs.FileMode(v)
			}
			return h.Sudo().FS().MkdirAll(dir, mode)
		})
		if err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	if owner != "" {
		err := p.Wet(func() error {
			return h.Sudo().FS().Chown(dir, owner)
		})
		if err != nil {
			return err
		}
	}

	// A directory the package said nothing about and did not create is left as it is. Several
	// of these are the engine's own -- /var/lib/rancher/<engine>/agent goes on to hold kubelet
	// kubeconfigs and client CA material -- and chmodding them to the 0755 default on every
	// apply loosened whatever mode the engine had chosen.
	if perm == "" {
		if !created {
			return nil
		}
		perm = "0755"
	}

	return p.Wet(func() error {
		return chmodWithString(h, dir, perm)
	})
}

func (p *GenericPhase) uploadFiles(ctx context.Context, h *cluster.Host, files []v1alpha1.File) error {
	for i, f := range files {
		logger.From(ctx).Debug("file", "num", i+1, "count", len(files))
		if err := p.uploadFile(ctx, h, &f); err != nil {
			logger.From(ctx).Warn("failed to upload", "file", f, "host", h)
		}
	}

	return nil
}

func (p *GenericPhase) uploadFile(ctx context.Context, h *cluster.Host, f *v1alpha1.File) error {
	logger.From(ctx).Info("uploading", "host", h, "file", f)
	owner := f.Owner()

	if err := p.ensureDir(ctx, h, path.Dir(f.Target), f.DirPermString, owner); err != nil {
		return err
	}
	if f.TargetIsDir {
		if err := p.ensureDir(ctx, h, f.Target, f.DirPermString, owner); err != nil {
			return err
		}
	}
	src := path.Join(f.Base, f.LocalSource.Path)

	target := f.Target
	if f.TargetIsDir {
		target = filepath.Join(f.Target, filepath.Base(f.LocalSource.Path))
	}

	if h.FileChanged(src, target) {
		err := p.Wet(func() error {
			stat, err := os.Stat(src)
			if err != nil {
				return fmt.Errorf("failed to stat local file %s: %w", src, err)
			}
			perm := stat.Mode()
			if f.LocalSource.PermMode != "" {
				if v, perr := strconv.ParseUint(f.LocalSource.PermMode, 8, 32); perr == nil {
					perm = fs.FileMode(v)
				}
			}
			fsys, err := throttle.FS(h.Sudo().FS())
			if err != nil {
				return err
			}
			err = remotefs.Upload(fsys, path.Join(f.Base, f.LocalSource.Path), target, remotefs.WithPermissions(perm))
			if err != nil {
				return err
			}
			return h.Touch(target, time.Unix(0, 0))
		})
		if err != nil {
			return err
		}
	} else {
		logger.From(ctx).Info("file already exists and hasn't been changed, skipping upload", "host", h, "file", target)
	}

	// f.Target may be a temporary staging path for executable files (see stageTempPath); the
	// manifest should record where the file actually ends up, which OriginalTarget holds
	// whenever staging is used.
	manifestPath := target
	if f.OriginalTarget != "" {
		manifestPath = f.OriginalTarget
	}
	p.recordManifestEntry(ctx, h, f.Category, manifestPath)

	modTime := time.Unix(0, 0)
	if err := p.applyFileMetadata(ctx, h, f.Target, owner, f.LocalSource.PermMode, &modTime); err != nil {
		return err
	}

	// Linked to the final path, so a link to a staged file resolves once the install moves it.
	for _, link := range f.Symlinks {
		if err := p.linkFile(ctx, h, link, manifestPath, f.Category); err != nil {
			return err
		}
	}

	return nil
}

// linkFile points link at target on h, and records it so a relabel and an uninstall both find it.
func (p *GenericPhase) linkFile(ctx context.Context, h *cluster.Host, link, target, category string) error {
	// Checked again here because a package can be built by something other than cargoship.
	if err := v1alpha1.ValidateSymlink(link, target); err != nil {
		return err
	}
	if err := p.ensureDir(ctx, h, path.Dir(link), "", ""); err != nil {
		return err
	}

	logger.From(ctx).Info("linking", "host", h, "link", link, "target", target)
	if err := p.Wet(func() error {
		return h.SudoExec(symlinkCommand(link, target))
	}); err != nil {
		return fmt.Errorf("failed to link %s to %s: %w", link, target, err)
	}
	p.recordManifestEntry(ctx, h, category, link)

	return nil
}

// symlinkCommand replaces a symlink at link and refuses anything else, so no real file is lost.
func symlinkCommand(link, target string) string {
	l := shellQuote(link)
	return fmt.Sprintf("if [ -e %s ] && [ ! -L %s ]; then echo %s exists and is not a symlink >&2; exit 1; fi; ln -sfn %s %s", l, l, l, shellQuote(target), l)
}

func (p *GenericPhase) uploadData(ctx context.Context, h *cluster.Host, f *v1alpha1.File) error {
	logger.From(ctx).Info("uploading inline data", "host", h)
	dest := f.Target

	owner := f.Owner()

	if err := p.ensureDir(ctx, h, path.Dir(dest), f.DirPermString, owner); err != nil {
		return err
	}

	err := p.Wet(func() error {
		fileMode, err := strconv.ParseUint(f.PermString, 8, 32)
		if err != nil {
			logger.From(ctx).Warn("got an", "error", err)
		}
		remoteFile, err := h.Sudo().FS().OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(fileMode))
		if err != nil {
			return err
		}

		defer func() {
			if err := remoteFile.Close(); err != nil {
				logger.From(ctx).Warn("failed to close remote file", "host", h, "destination", dest, "error", err)
			}
		}()

		_, err = fmt.Fprint(remoteFile, f.Data)

		return err
	})
	if err != nil {
		return err
	}

	category := f.Category
	if category == "" {
		category = "data"
	}
	p.recordManifestEntry(ctx, h, category, dest)

	return p.applyFileMetadata(ctx, h, dest, owner, "", nil)
}

func (p *GenericPhase) applyFileMetadata(ctx context.Context, h *cluster.Host, dest, owner, perm string, timestamp *time.Time) error {
	if owner != "" {
		logger.From(ctx).Debug("setting owner", "host", h, "owner", owner, "destination", dest)
		err := h.Sudo().FS().Chown(dest, owner)
		if err != nil {
			return err
		}
	}

	if perm != "" {
		logger.From(ctx).Debug("setting permissions", "host", h, "permission", perm, "destination", dest)
		err := chmodWithString(h, dest, perm)
		if err != nil {
			return err
		}
	}

	if timestamp != nil {
		logger.From(ctx).Debug("setting touching", "host", h, "destination", dest)
		err := h.Touch(dest, *timestamp)
		if err != nil {
			return fmt.Errorf("failed to touch %s: %w", dest, err)
		}
	}
	return nil
}

func chmodWithString(h *cluster.Host, path, perm string) error {
	mode, err := strconv.ParseUint(perm, 8, 32)
	if err != nil {
		return fmt.Errorf("invalid file mode %q: %w", perm, err)
	}
	return chmodWithMode(h, path, fs.FileMode(mode))
}

func chmodWithMode(h *cluster.Host, path string, mode fs.FileMode) error {
	return h.Sudo().FS().Chmod(path, mode)
}

// stageTempPath returns a temp file path for the engine files on the host,
// preserving the .exe extension on Windows so the file remains executable.
func stageTempPath(isWin bool, bin string) string {
	ts := strconv.FormatInt(time.Now().UnixNano(), 10)
	if isWin {
		if ext := filepath.Ext(bin); strings.EqualFold(ext, ".exe") {
			return strings.TrimSuffix(bin, ext) + ".tmp." + ts + ext
		}
	}
	return bin + ".tmp." + ts
}
