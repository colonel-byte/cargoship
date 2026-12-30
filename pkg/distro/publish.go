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

package distro

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/coci"
	"github.com/colonel-byte/cargoship/pkg/images"
	"github.com/colonel-byte/cargoship/pkg/packager/layout"
	"github.com/colonel-byte/cargoship/pkg/signing"
	"github.com/oras-project/oras-go/v3/registry/remote/properties"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	oci "github.com/zarf-dev/zarf/src/pkg/oci/v2"
	"github.com/zarf-dev/zarf/src/types"
)

const defaultPublishRetries = 1

// PublishOptions are the optional parameters to publish
type PublishOptions struct {
	// OCIConcurrency configures the amount of layers to push in parallel
	OCIConcurrency int
	// Retries specifies the number of retries to use
	Retries int
	// SignBlobOptions holds all signing configuration. Use signing.DefaultSignBlobOptions() as a base.
	SignBlobOptions signing.SignBlobOptions
	CachePath       string
	IsInteractive   bool
	Registry        *properties.Reference
	types.RemoteOptions
	// Tag is an optional tag for the OCI reference separate from the package metadata.version
	Tag string
	// SkipArchTags leaves out the <tag>-<arch> tags. Negative so the zero value keeps them.
	SkipArchTags bool
	// Username and Password authenticate the push. Empty, which is the usual case for the
	// command line, reads the Docker configuration file instead.
	Username string
	Password string
	// DialContext opens the connections the push travels over, which is how it reaches a
	// registry only a cluster node can see. See pkg/tunnel and pkg/kubetunnel.
	DialContext func(ctx context.Context, network, addr string) (net.Conn, error)
	// CABundle is trusted in addition to the system roots, which is how a push reaches a
	// registry serving a certificate from a private CA. See images.ClientOptions.CABundle.
	CABundle []byte
	// ClientCertificate is presented to a registry that requires one of every client. See
	// images.ClientCertificate.
	ClientCertificate images.ClientCertificate
	// Record writes a record of the published package, so that `cargoship ls` can find it and
	// a consumer can resolve the newest version of a package without being told where it is.
	//
	// Off by default, unlike the record a mirror writes. Publishing is the older half of this
	// and a registry somebody already publishes into should not quietly gain a second artifact
	// per package on an upgrade.
	Record bool
}

// Publish used to publish a distro package to an oci registry
func Publish(ctx context.Context, disLayout *layout.DistroLayout, dst properties.Reference, opts PublishOptions) (properties.Reference, error) {
	if opts.Registry == nil {
		return properties.Reference{}, fmt.Errorf("registry must not be null")
	}

	l := logger.From(ctx)

	// disallow infinite or negative
	if opts.Retries <= 0 {
		if opts.Retries < 0 {
			return properties.Reference{}, fmt.Errorf("retries cannot be negative")
		}
		l.Debug("retries set to default", "retries", defaultPublishRetries)
		opts.Retries = defaultPublishRetries
	}
	if err := dst.ValidateRegistry(); err != nil {
		return properties.Reference{}, fmt.Errorf("invalid registry: %w", err)
	}
	if disLayout == nil {
		return properties.Reference{}, fmt.Errorf("package layout must be specified")
	}

	if err := disLayout.SignPackage(ctx, layout.SignOptions{SignBlobOptions: opts.SignBlobOptions}); err != nil {
		return properties.Reference{}, fmt.Errorf("unable to sign package: %w", err)
	}

	referenceOptions := coci.ReferenceFromMetadataOptions{
		Tag: opts.Tag,
	}
	// Build Reference for remote from registry location and pkg
	disRef, err := coci.ReferenceFromMetadataWithOptions(dst.String(), disLayout.Distro, referenceOptions)
	if err != nil {
		return properties.Reference{}, err
	}

	if err := pushToRemote(ctx, disLayout, disRef, opts); err != nil {
		return properties.Reference{}, err
	}

	if opts.Record {
		writePublishRecord(ctx, disLayout, dst, disRef, opts)
	}

	// The reference the package actually landed at, which is what a caller asked for by taking
	// a return value. This used to return the zero Reference on success, so `cargoship publish`
	// logged an empty path on every run.
	return disRef, nil
}

// writePublishRecord records a published package so that `cargoship ls` can find it, and so that
// a consumer can discover where to pull the newest version of a package from.
//
// A failure is logged and no more. The package is already pushed by the time this runs, and the
// record is advisory -- the same position the mirror record takes about itself. Turning a
// successful publish into a failed command because a secondary artifact could not be written
// would be the wrong trade, and the credential that can push a package cannot always write
// another repository beside it.
func writePublishRecord(ctx context.Context, l *layout.DistroLayout, dst, published properties.Reference, opts PublishOptions) {
	log := logger.From(ctx)

	record := MirrorRecord{
		SchemaVersion:    MirrorRecordSchemaVersion,
		Kind:             RecordKindPackage,
		Name:             l.Distro.Metadata.Name,
		Version:          l.Distro.Metadata.Version,
		Engine:           l.Distro.Spec.Type,
		Digest:           l.Digest(),
		CargoshipVersion: config.CLIVersion,
		MirroredAt:       time.Now().UTC(),
	}
	for _, arch := range l.Distro.Arches() {
		record.Arches = append(record.Arches, string(arch))
	}

	// The version is what the record is keyed on, and --tag publishes under something else
	// without changing the package's own version. Recording the tag that was actually written
	// is what keeps the record's reference pullable.
	if opts.Tag != "" {
		record.Version = opts.Tag
	}
	if record.Version == "" {
		log.Debug("not recording the publish: the package declares no version")
		return
	}

	target := strings.TrimSuffix(dst.String(), "/")
	client, plainHTTP, err := registryClient(ctx, target, MirrorOptions{
		RemoteOptions:     opts.RemoteOptions,
		Username:          opts.Username,
		Password:          opts.Password,
		DialContext:       opts.DialContext,
		CABundle:          opts.CABundle,
		ClientCertificate: opts.ClientCertificate,
	})
	if err != nil {
		log.Warn("published, but unable to record it for `cargoship ls`", "reference", published.String(), "error", err)
		return
	}
	if err := writeMirrorRecord(ctx, l, target, client, plainHTTP, record, opts.Retries); err != nil {
		log.Warn("published, but unable to record it for `cargoship ls`", "reference", published.String(), "error", err)
	}
}

// pushToRemote pushes a package to the given reference
func pushToRemote(ctx context.Context, layout *layout.DistroLayout, ref properties.Reference, opts PublishOptions) error {
	// The remote needs one platform to resolve against on read; a push writes the index entry for
	// every architecture the package covers, so any of them serves here. PushPackage rejects a
	// package that records none.
	arches := layout.Distro.Arches()
	arch := ""
	if len(arches) > 0 {
		arch = string(arches[0])
	}
	platform := coci.PlatformForArch(arch)

	cache, err := coci.GetOCICache(ctx, opts.CachePath)
	if err != nil {
		return fmt.Errorf("could not configure OCI cache: %w", err)
	}

	remoteOpts := oci.RemoteOptions{
		PlainHTTP:             opts.PlainHTTP,
		InsecureSkipTLSVerify: opts.InsecureSkipTLSVerify,
		Cache:                 cache,
	}

	// The transport half, which a push reaching a registry through a tunnel or behind a private
	// CA needs and an ordinary one does not have at all: left out entirely where nothing asks
	// for it, so zarf's own default transport still applies.
	clientOptions := images.ClientOptions{
		InsecureSkipTLSVerify: opts.InsecureSkipTLSVerify,
		CABundle:              opts.CABundle,
		ClientCertificate:     opts.ClientCertificate,
		DialContext:           opts.DialContext,
	}
	if !clientOptions.IsZero() {
		transport, err := images.Transport(clientOptions)
		if err != nil {
			return err
		}
		remoteOpts.Transport = transport
	}

	// Credentials given rather than read from the Docker configuration file, for the caller that
	// has them and nowhere to put them -- `cargoship mirror --publish --from-zarf-state` holds
	// the push credentials zarf generated and never writes them anywhere.
	remoteOpts.CredentialFunc = images.StaticCredential(ref.Registry, opts.Username, opts.Password)

	remote, err := coci.NewRemote(ctx, ref.String(), platform, remoteOpts)
	if err != nil {
		return fmt.Errorf("could not instantiate remote: %w", err)
	}

	publishOptions := coci.PublishOptions{
		OCIConcurrency: opts.OCIConcurrency,
		Retries:        opts.Retries,
		SkipArchTags:   opts.SkipArchTags,
	}

	_, err = remote.PushPackage(ctx, layout, publishOptions)
	if err != nil {
		return fmt.Errorf("could not push package: %w", err)
	}

	return nil
}
