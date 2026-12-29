// Copyright 2021 zarf authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from zarf:
// https://github.com/zarf-dev/zarf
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

package config

import (
	"cmp"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/colonel-byte/cargoship/types"
)

const (
	// UnsetCLIVersion is an unset version for when building locally
	UnsetCLIVersion = "unset-development-only"
	// UnsetCLICommit is the initial commit of this repo, short, for when building locally
	UnsetCLICommit = "7918478d"
)

var (
	// CLIVersion is the version of the cli
	CLIVersion = UnsetCLIVersion
	// CLICommit is the commit this build was created at
	CLICommit = UnsetCLICommit
	// CLIArch is the computer architecture of the device executing the CLI commands
	CLIArch string
	// CommonOptions is the distro config
	CommonOptions types.DistroConfig
	// DefaultCachePath the default cache directory
	DefaultCachePath = filepath.Join("~", ".cargoship-cache")
)

// GetArch returns the arch based on a priority list with options for overriding.
func GetArch(archs ...string) string {
	// List of architecture overrides.
	priority := append([]string{CLIArch}, archs...)

	// Find the first architecture that is specified.
	for _, arch := range priority {
		if arch != "" {
			return arch
		}
	}

	return runtime.GOARCH
}

// GetAbsCachePath gets the absolute cache path for images and git repos.
func GetAbsCachePath() (string, error) {
	return GetAbsHomePath(CommonOptions.CachePath)
}

// GetAbsLogsPath gets the absolute directory the debug and service logs are saved in. The default cache
// is used when none is set, which is the case in a program that uses the phases as a library.
func GetAbsLogsPath() (string, error) {
	cacheDir, err := GetAbsHomePath(cmp.Or(CommonOptions.CachePath, DefaultCachePath))
	if err != nil {
		return "", err
	}
	return filepath.Join(cacheDir, "logs"), nil
}

// GetAbsHomePath replaces a leading ~ with the absolute path to the running user's home dir.
//
// Only a bare "~" or a "~" followed by a path separator is expanded. The "~user/..." form a shell
// also understands is deliberately left alone: this resolves the home directory of the running user
// and nobody else's, so expanding "~other/key" would produce "/home/me/other/key" -- a path that
// may well exist and hold the wrong file.
func GetAbsHomePath(path string) (string, error) {
	rest, ok := strings.CutPrefix(path, "~")
	if !ok || (rest != "" && !os.IsPathSeparator(rest[0])) {
		return path, nil
	}

	homePath, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homePath, rest), nil
}
