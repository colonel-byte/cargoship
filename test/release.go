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

package test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/colonel-byte/cargoship/pkg/utils"
)

const releasesURL = "https://github.com/colonel-byte/cargoship/releases/"

// DownloadRelease puts the cargoship binary of a published release into dir and returns its path.
// version is a tag, or "latest". The archive is checked against the release's own checksums.txt.
func DownloadRelease(ctx context.Context, version, goos, arch, dir string) (string, error) {
	base := releasesURL + "download/" + version + "/"
	if version == "latest" {
		base = releasesURL + "latest/download/"
	}

	sums := filepath.Join(dir, "checksums.txt")
	if err := utils.DownloadToFile(ctx, base+"checksums.txt", sums); err != nil {
		return "", fmt.Errorf("failed to download the checksums of cargoship %s: %w", version, err)
	}
	content, err := os.ReadFile(sums) //nolint:gosec
	if err != nil {
		return "", err
	}
	name := releaseArchive(goos, arch)
	sum, err := releaseChecksum(string(content), name)
	if err != nil {
		return "", fmt.Errorf("cargoship %s: %w", version, err)
	}

	archive := filepath.Join(dir, name)
	if err := utils.DownloadToFileWithChecksum(ctx, base+name, archive, sum, name); err != nil {
		return "", fmt.Errorf("failed to download cargoship %s: %w", version, err)
	}
	if out, err := exec.CommandContext(ctx, "tar", "-xzf", archive, "-C", dir, "cargoship").CombinedOutput(); err != nil { //nolint:gosec
		return "", fmt.Errorf("failed to unpack %s: %w: %s", archive, err, out)
	}
	return filepath.Join(dir, "cargoship"), nil
}

// releaseArchive is the name .goreleaser.yaml gives the archive for a platform.
func releaseArchive(goos, arch string) string {
	if arch == "amd64" {
		arch = "x86_64"
	}
	return "cargoship_" + strings.ToUpper(goos[:1]) + goos[1:] + "_" + arch + ".tar.gz"
}

// releaseChecksum finds the digest of exactly name, since an archive's SBOM is listed beside it.
func releaseChecksum(checksums, name string) (string, error) {
	for line := range strings.Lines(checksums) {
		if fields := strings.Fields(line); len(fields) == 2 && fields[1] == name {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("checksums.txt does not list %s", name)
}
