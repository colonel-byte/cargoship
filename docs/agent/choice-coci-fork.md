# Why `pkg/coci` is a fork of zarf's `zoci`, and why `pkg/oci` is not

Cargoship publishes and pulls distro packages over OCI. The client underneath that is zarf's - `pkg/coci` is a derived copy of `github.com/zarf-dev/zarf/src/pkg/zoci`, with the attribution headers on every file - and the package it sits on, `github.com/zarf-dev/zarf/src/pkg/oci/v2`, is imported rather than copied. Those two different answers for two adjacent packages are the thing this document explains, because from inside `pkg/coci` the duplication looks like something to clean up and there is nothing in the code to say what cleaning it up would cost.

## `src/pkg/zoci` cannot be imported at all

This is the load-bearing fact, and it is invisible from here.

`src/pkg/zoci/fetch.go` imports `github.com/zarf-dev/zarf/src/internal/pkgcfg`, for one call to `pkgcfg.ParseMultiDoc`. Go's internal-package rule means **any module outside `github.com/zarf-dev/zarf/src/...` fails to compile if it imports `src/pkg/zoci`**, whichever symbol it wanted. Not "links something unwanted" - fails to build. A package under `src/pkg/` that cannot be imported is effectively internal, and neither its path nor its doc comment says so.

So for `zoci` the choice was never reuse-or-fork. It was fork or reimplement, and a derived copy that keeps upstream's attribution and tracks upstream's logic is the better of those two.

## What linking it would cost even if it compiled

Worth recording, because "they fixed the internal import" is going to look like the moment to delete this package, and it is not sufficient on its own. `zoci` reaches the following through three of its imports:

| Via                       | Pulls                                                                                                                      |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `src/pkg/images`          | `docker/cli/cli/command`, `docker/cli/cli/flags`, `moby/moby/client`, `go-containerregistry` (`crane`, `daemon`, `layout`) |
| `src/pkg/packager/layout` | `sigstore/cosign/v3/pkg/cosign`                                                                                            |
| `src/pkg/utils`           | `k8s.io/api`, `k8s.io/apimachinery`, `sigs.k8s.io/yaml`, `go-containerregistry`, `cosign/pkg/oci/remote`                   |

That is the Docker CLI, the Moby client, cosign and the Kubernetes API machinery, none of it reachable from an air-gapped management node, arriving to support a package format cargoship does not write. Against the binary budget in [`AGENTS.md`](../../AGENTS.md#the-binary-has-a-size-budget) that is disqualifying on its own, independently of the internal import. No MiB figure is quoted here on purpose: the import closure is the argument, and a number measured against a build that cannot be produced would be fiction.

`src/pkg/images` is the sharpest case, and it is the one worth asking upstream about. `zoci` needs exactly two things from it - `IsIndex` and `IsManifest`, six-line media-type switches with no dependencies - and gets `docker/cli` and `moby/moby/client` with them, because Go links whole packages and `src/pkg/images/pull.go` imports those.

## `src/pkg/oci/v2` is imported

The package underneath `zoci` is the opposite case: it is imported rather than copied. It carries no custom media types, no zarf annotation keys, no `zarf.yaml`, and no zarf package types in any signature; `oci.NewRemote` takes a `ref.Reference`, a platform and an `oci.RemoteOptions` struct covering transport, TLS, plain HTTP, user agent, credentials, cache and retry policy.

Its import closure is `github.com/oras-project/oras-go/v3`, `github.com/opencontainers/image-spec`, zarf's `src/pkg/oci/ref`, `src/pkg/oci/spec`, `src/pkg/logger`, `src/pkg/helpers` and `src/pkg/pki`, and through `src/internal/format` `k8s.io/apimachinery/pkg/api/resource`. That is wider than the package it replaced, and every one of those was already linked by cargoship.

The history, because each step looked like the moment to fork it instead:

- Cargoship was on `github.com/defenseunicorns/pkg/oci` until zarf brought the same code in-tree as `src/pkg/oci` at v0.88.0. The swap was a one-line import change and dropped 2503 vendored lines. **It was not a binary win and should not be reported as one**: 39.46 MiB to 39.44 MiB with `mage build:binary`, both built in the same session, because the two packages were the same code.
- Zarf v1.2.0 deprecated `src/pkg/oci` in favour of `src/pkg/oci/v2`, which is built on ORAS v3 (`github.com/oras-project/oras-go/v3`) rather than `oras.land/oras-go/v2`. Values from the two ORAS majors are distinct Go types and their `errdef` sentinels do not match each other, so the whole tree moved to ORAS v3 with it rather than only `pkg/coci`. `oci.Modifier` and the `With*` options became `oci.RemoteOptions`, `oci.Manifest` became a plain `ocispec.Manifest` with the helpers in `src/pkg/oci/spec`, and `CopyToTarget` became `CopyLayers`, which checks every requested layer against the root manifest before copying.
- **That move cost 0.48 MiB**: 42.65 MiB to 43.13 MiB with `mage build:binary`, both built in the same session. ORAS v2 is still linked, because `src/pkg/utils/oci_artifacts.go` imports it and cargoship imports `src/pkg/utils` for `ByteFormat`, `MakeTempDir`, `ResolveCachePath` and `GetFinalExecutableCommand`. Check with `go mod why -vendor oras.land/oras-go/v2/registry`. Dropping that import is what would unlink it.

`MultiOS` and `PlatformForArch` lived in `src/pkg/oci` and moved to `src/pkg/zoci/v2`, which is no more importable than `zoci` is; `pkg/coci/common.go` defines both itself.

One exposure carried over unchanged: zarf builds its image-layer cache with `oci.NewStorage` rather than as an `oci.Store`, because a `Store` maintains an index and a concurrent `oras.Copy` writing through it races on that index. Cargoship's `pkg/images/pull.go` and `coci.GetOCICache` still construct an `oci.Store`.

## What diverges on purpose, and must survive a resync

Everything else in `pkg/coci` should stay recognisably zarf's. These are cargoship's and are not upstream bugs:

1. **`updateIndexForArches` (`pkg/coci/push.go`)** stands in for zarf's `Remote.StageIndex`. A cargoship package is fat - one set of blobs, therefore one manifest, valid for every architecture it targets - so the index lists that one manifest once per architecture. Upstream's `StageIndex` takes the single platform the remote was built with and would need one call, one index fetch and one index push per architecture. Worth requesting upstream; no issue has been filed.
2. **`fetchIndex`'s tolerance of a non-index tag (`pkg/coci/push.go`)** returns an empty index for a tag that resolves to a plain manifest, which is what a cargoship old enough to have tagged one directly left behind. Upstream errors instead, so publishing over such a tag would fail rather than migrate it. Same request as above.
3. **`SoleManifestDigest` (`pkg/coci/fetch.go`)** falls back to the one manifest in an index when the host's architecture matches none of them.
4. **`layersFromIndexChildren` and `layersFromManifestChildren` (`pkg/coci/pull.go`)** walk a multi-arch index when collecting image layers to publish. See [`choice-image-index.md`](choice-image-index.md) for why a package stores several architectures under one index.
5. **`tagArches` (`pkg/coci/push.go`)** tags the published manifest as `<tag>-<arch>`, beside the index. The index records the platform OS as `multi`, which `acceptedPlatformOS` reads as a package rather than a container image, and zarf looks for `linux` and so finds nothing in it. The extra tags give such a client a manifest to name without changing what the index says.
6. **`removeDuplicateLayers` and `copyDuplicateLayers` (`pkg/coci/pull.go`)** keep two files that hold the same bytes. They are two layers with one digest and different titles, and a distro package has them routinely: an RPM listed once per install method, a script listed once per architecture. Upstream's `spec.RemoveDuplicateDescriptors` compares digests alone, and `CopyLayers` copies each digest once, so the first function replaces the former and the second writes the files the latter leaves out.

The cargoship-specific names are deliberate too: `CargoshipConfigMediaType`, `CargoshipLayerMediaTypeBlob`, `config.DistroYAML` in `PackageAlwaysPull`, and the `layers.LayerType` set, which describes cargoship's layout rather than zarf's components-and-sboms one.

## Do not revert this to an upstream import

There is no import to revert to. `src/pkg/zoci` does not compile from here, and the fix for that upstream would not be enough by itself - see the table above. If the internal import is ever resolved, the question to ask is still whether linking `src/pkg/images`, `src/pkg/packager/layout` and `src/pkg/utils` is acceptable, and the answer is still no while those pull the Docker CLI and the Kubernetes API machinery.

When resyncing `pkg/coci` with a newer zoci, re-apply exactly the divergences listed above and take upstream's wording for everything else. The upstream asks that would narrow this fork - chiefly reusable layer helpers in zoci - have not been drafted or filed.

## Known drift inside this package

Recorded here rather than fixed, so it is not rediscovered as a surprise:

- **`AssembleLayers`'s `include` parameter does nothing.** `pkg/coci/pull.go:97-98` assigns `include = layers.GetAllLayerTypes()` and never reads it, behind a `//nolint:ineffassign,staticcheck` that silences the linter which would have caught it. The doc comment above it promises filtering that does not happen, so `MetadataLayers`, `ImageLayers`, `OSLayers` and `FileLayers` are decorative. Both call sites pass `GetAllLayerTypes()`, so no caller is wrong today.
- **Three constants are defined twice.** `CargoshipConfigMediaType` and `CargoshipLayerMediaTypeBlob` (`pkg/coci/common.go`) and `OCITimestampFormat` (`pkg/coci/push.go`) duplicate identical values in `pkg/packager/layout/oci.go:51-56`. The writer and the reader of the same format can drift apart silently.
- **Stale zarf wording.** Comments in `pkg/coci/layers/common.go` still say "Zarf cache" and "zarf.yaml" for constants describing cargoship's layout.
- **Registry-backed paths have little unit coverage.** `PullDistro`, `PushPackage` and `(*Remote).AssembleLayers` are run once, end to end, by `TestPullKeepsFilesWithTheSameContent` in `pkg/distro`. The rest is the standing Tier 3 list in [`todo-pkg-coci-registry-tests.md`](todo-pkg-coci-registry-tests.md).
