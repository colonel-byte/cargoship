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

// Package coci contains functions for interacting with Cargoship packages stored in OCI registries, derived from github.com/zarf-dev/src/pkg/zoci.
package coci

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/colonel-byte/cargoship/pkg/coci/layers"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/oras-project/oras-go/v3/content"
	ociDirectory "github.com/oras-project/oras-go/v3/content/oci"
	"github.com/zarf-dev/zarf/src/config"
	"github.com/zarf-dev/zarf/src/pkg/oci/ref"
	oci "github.com/zarf-dev/zarf/src/pkg/oci/v2"
)

const (
	// CargoshipConfigMediaType is the media type for the manifest config
	CargoshipConfigMediaType = "application/vnd.cargoship.config.v1+json"
	// CargoshipLayerMediaTypeBlob is the media type for all Zarf layers due to the range of possible content
	CargoshipLayerMediaTypeBlob = "application/vnd.cargoship.layer.v1.blob"
	// CargoshipMirrorConfigMediaType is the media type of the config blob on the record a mirror
	// writes about itself. It is what classifies that artifact, so it is what a reader matches on
	// rather than trusting the repository name it was found under.
	CargoshipMirrorConfigMediaType = "application/vnd.cargoship.mirror.v1+json"
	// MultiOS is the OS a package manifest is published under, matching zarf's zoci.
	MultiOS = "multi"
	// DefaultConcurrency is the default concurrency used for operations
	DefaultConcurrency = 6
	//DefaultRetries is the default number of retries for operations
	DefaultRetries = 1
)

const (
	defaultDelayTime    = 500 * time.Millisecond
	defaultMaxDelayTime = 8 * time.Second
)

// PublishOptions contains options for the publish operation
type PublishOptions struct {
	// Retries is the number of times to retry a failed operation
	Retries int
	// OCIConcurrency configures the amount of layers to push in parallel
	OCIConcurrency int
	// Tag allows for overriding the destination reference
	Tag string
	// SkipArchTags leaves out the <tag>-<arch> tags. Negative so the zero value keeps them.
	SkipArchTags bool
}

// Remote is a wrapper around the Oras remote repository with cargoship specific functions
type Remote struct {
	*oci.Remote
}

// PlatformForArch returns the OCI platform a package for arch is published under.
func PlatformForArch(arch string) ocispec.Platform {
	return ocispec.Platform{OS: MultiOS, Architecture: arch}
}

// NewRemote returns an oras remote repository client and context for the given url
// with cargoship opination embedded
func NewRemote(ctx context.Context, url string, platform ocispec.Platform, opts oci.RemoteOptions) (*Remote, error) {
	parsed, err := ref.Parse(url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse OCI reference %q: %w", url, err)
	}
	if opts.UserAgent == "" {
		opts.UserAgent = "cargoship/" + config.CLIVersion
	}
	remote, err := oci.NewRemote(ctx, parsed, platform, opts)
	if err != nil {
		return nil, err
	}
	return &Remote{remote}, nil
}

// GetOCICache opens the layer cache under a Cargoship cachePath, for oci.RemoteOptions.Cache
func GetOCICache(ctx context.Context, cachePath string) (content.Storage, error) {
	return ociDirectory.NewWithContext(ctx, filepath.Join(cachePath, layers.ImageCacheDirectory))
}
