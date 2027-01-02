# Turning a cargoship package into a Zarf package

`cargoship dev zarf package ARCHIVE` writes a built Zarf package that carries a distro package into a Zarf registry, using no registry, no network and no `zarf` binary. This page is about how the conversion works and what it depends on in Zarf. For using it, see [Keeping a package through a Zarf prune](../guides/mirror-registry.md#keeping-a-package-through-a-zarf-prune).

The command is `cmd/dev_zarf_package.go`, and the conversion is `ArchiveZarfPackage` in `pkg/distro/zarf.go`.

## What is converted, and what is not

The distro package is not taken apart. It goes into the Zarf package whole, as one OCI artifact that Zarf treats as an image, and it comes out of the registry as the same package. Its node images and host files are not listed in the `zarf.yaml`, so deploying it does not put `registry.k8s.io/pause` in the Zarf registry - that is what `cargoship mirror` is for - and does not write any file to the machine running `zarf`.

```text
zarf-package-distro-NAME-ARCH-VERSION.tar.zst
├── zarf.yaml                  one component, "distro", listing the names below as images
├── checksums.txt              a digest for every file under images/
└── images/                    an OCI image layout
    ├── oci-layout
    ├── index.json             NAME:VERSION, and NAME:VERSION-ARCH per architecture
    └── blobs/sha256/
        ├── (index)            what NAME:VERSION names
        ├── (manifest)         what every NAME:VERSION-ARCH names
        ├── (config)           the distro definition as JSON
        └── (layers)           one per file in the distro package
```

## The steps

1. **Load.** `distro.Load` unpacks the archive, checks every file against its `checksums.txt`, and verifies the signature as `--verify` asks. It also computes the package's OCI manifest, the one `cargoship publish` pushes.
2. **Copy.** A `DistroLayout` is an `oras.ReadOnlyTarget`, which is how `publish` pushes one. `oras.Copy` writes it to an OCI layout on disk instead of to a registry, so the manifest digest is the one a publish of the same archive gives.
3. **Index and tag.** `writeZarfImages` adds the index a publish would build, then names the index and the manifest.
4. **Checksum.** `assemble.Checksums`, shared with `cargoship create`, writes `checksums.txt`. Its own digest becomes `build.aggregateChecksum`.
5. **Describe and compress.** `ZarfPackageFor`, shared with `dev zarf yaml`, writes the definition, to which the build data is added.

The package is unpacked in step 1 and copied in step 2, so `--tmpdir` needs about twice its unpacked size.

## Choices worth knowing before changing it

- **The index is included, which `dev zarf yaml` cannot do.** `zarf package create` refuses the `NAME:VERSION` tag because the index records the platform OS as `multi`, not `linux`. That check is in the pull. The push copies an index as it stands, so writing the layout directly gets the tag through.
- **One Zarf package holds every architecture.** All the architectures of a distro package share one manifest, so one Zarf package per architecture would repeat every byte. `metadata.architecture` is therefore the Zarf cluster's, which Zarf compares with the cluster's nodes on deploy.
- **The image host is `cargoship.local`.** Zarf replaces the host with its own registry's, so the package lands at the root of that registry. There is no option for a repository prefix.
- **Each name carries two annotations.** Zarf looks an image up by `org.opencontainers.image.ref.name` in some places and `org.opencontainers.image.base.name` in others, so `tagZarfImage` sets both.
- **The layout is written here, not by Zarf's own packager.** Those packages are not vendored, and they link Zarf's image, signing and config trees. `pkg/zarfpackage` avoids them for the same reason.
- **The timestamp is the distro package's**, so converting an archive again does not change the `zarf.yaml`.

## Reading one back

`unwrapZarf` in `pkg/packager/layout/package.go` is the inverse, and `LoadFromTar` calls it on every archive. A directory with a `zarf.yaml` and no `distro.yaml` is taken as a Zarf package: the first manifest in `images/index.json` whose config is `application/vnd.cargoship.config.v1+json` is the distro package, and each of its layers is moved to the path its title names. `LoadFromDir` then checks the result like any unpacked archive, which is why `unwrapZarf` verifies nothing itself and does not read Zarf's `checksums.txt`.

The blobs are moved, not copied, so reading a Zarf package needs no more temporary space than reading the archive it was made from. `cargoship create --zarf` is `Build`, then `ArchiveZarfPackage` in place of `Archive`.

## What it relies on in Zarf

These were read in, and tested against, Zarf 1.2.0. None is checked by a compiler, so look at them again when Zarf changes its package format.

| Relied on                                                 | Where in Zarf                                                    |
| --------------------------------------------------------- | ---------------------------------------------------------------- |
| `zarf.dev/v1beta1` definitions are read                   | `src/api/v1beta1`                                                |
| Every file is in `checksums.txt`, and there are no others | `validatePackageIntegrity`, `src/pkg/packager/layout/package.go` |
| An index is accepted as an image to push                  | `copyImage`, `src/pkg/images/push.go`                            |
| The host is replaced and the path and tag kept            | `ImageTransformHostWithoutChecksum`, `src/pkg/transform`         |
| Prune keeps the images that deployed packages list        | `src/cmd/crane.go`                                               |

Zarf also pushes each image under a `-zarf-CHECKSUM` tag for its agent. Those tags are extra and cargoship does not use them.

## Testing

`TestCargoshipDevZarfPackage` in `test/e2e/noncluster` converts a two-architecture package, repeats Zarf's checksum check, copies each listed image to an in-memory registry, and requires `cargoship pull` to return the original archive byte for byte from every tag. It does not run `zarf`, so it does not notice a change on Zarf's side:

```sh
go run ./magefiles/core build:binary
go test -count=1 -run TestCargoshipDevZarfPackage ./test/e2e/noncluster/
```

`TestCargoshipCreateZarf`, `TestCargoshipReadsZarfShapedPackage` and `TestCargoshipRefusesBrokenZarfShapedPackage`, in `23_cargoship_create_zarf_test.go` of the same suite, cover the way back: each command that loads a package archive is given a Zarf package in its place, and a Zarf package with a changed, missing or absent distro package is refused. One case runs `zarf package inspect definition` on the result and is skipped where `zarf` is not on `PATH`. `TestUnwrapZarf` in `pkg/packager/layout` covers a layer whose title or digest would leave the package.

None of those installs anything. To install a cluster from a Zarf package, run the cluster suite's apply walk with it:

```sh
CARGOSHIP_E2E_ZARF_PACKAGE=1 go run ./magefiles/core test:endToEndCluster
```

After a Zarf upgrade, check it against the real thing on a cluster you can throw away:

```sh
cargoship dev zarf package ./cargoship-NAME-ARCH-VERSION.tar.zst
zarf package inspect definition ./zarf-package-distro-NAME-ARCH-VERSION.tar.zst
zarf init --confirm
zarf package deploy ./zarf-package-distro-NAME-ARCH-VERSION.tar.zst --confirm
zarf tools registry prune --confirm
zarf tools registry ls 127.0.0.1:31999/NAME
```

The last command should still list `VERSION` and `VERSION-ARCH`. Publish a second package to the same registry before the prune, without listing it in a Zarf package: if that one is not deleted, the prune proved nothing.

With Zarf 1.2.0 this was done with a single-architecture package on an amd64 cluster. A multi-architecture package was only pushed with `zarf package mirror-resources`, and a signed package and an arm64 cluster have not been tried.
