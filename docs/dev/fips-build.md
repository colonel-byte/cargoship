# Network Isolation and FIPS 140-3 Builds

This document describes two build-time hardening measures: CI builds that cannot reach the network, and Go's native FIPS 140-3 crypto module.

## Network-Disconnected Builds

All build inputs (dependencies, `go.sum` checksums) are already vendored into `vendor/`, so a build should never need to reach the network. To make sure any accidental network access (a stray module fetch, a sumdb lookup, a toolchain auto-download) fails fast instead of silently succeeding or masking a vendoring mistake, the CI build and test steps set:

*   `GOFLAGS=-mod=vendor` - forces the build to resolve packages from `vendor/` instead of the module cache.
*   `GOPROXY=off` - disables the module proxy outright.
*   `GOSUMDB=off` - disables checksum database lookups.
*   `GOTOOLCHAIN=local` - disables Go's automatic toolchain download/switch, which would otherwise fetch a newer toolchain over the network if `go.mod` requests one.

This is not true container-level network isolation; it's a Go-toolchain-level guarantee that the build itself can't depend on the network, which is the part that actually matters for reproducibility.

Applied in the build and test steps of `e2e.yaml`, `e2e-cluster.yaml`, `unit-tests.yaml`, `codeql.yaml` and `refresh-examples.yaml` under `.github/workflows/`. `mage build:binary` and the GoReleaser builds do not set them.

## FIPS 140-3 Crypto Module

Go 1.24+ ships a native FIPS 140-3 validated crypto module, controlled by the `GOFIPS140` build-time environment variable (see the [upstream docs](https://go.dev/doc/security/fips140)). The FIPS builds set:

```
GOFIPS140=latest
```

which compiles in the latest available FIPS 140-3 module and defaults `GODEBUG=fips140=on` at runtime, restricting the binary's crypto operations to FIPS-approved algorithms and modes.

This was chosen over the older, Google-internal `GOEXPERIMENT=boringcrypto` mechanism:

*   `GOEXPERIMENT=boringcrypto` requires `CGO_ENABLED=1` and links against a prebuilt BoringSSL object file that only ships for `linux/amd64` and `linux/arm64` - it can't be used for the `darwin` and `riscv64` targets Cargoship also builds for.
*   It's explicitly documented upstream as unsupported outside Google, with no compatibility guarantees between Go versions.
*   `GOFIPS140` is native (no cgo, no C toolchain needed, no prebuilt platform-specific blob), works identically across every OS/arch Cargoship targets, and is the path Go's own documentation now recommends.

`GOFIPS140=latest` is opt-in for the development build, and set unconditionally in the CI e2e build and in the FIPS half of the release build:

| Build path         | File                                        | Notes                                                   |
| :----------------- | :------------------------------------------ | :------------------------------------------------------ |
| Dev-box host build | `magefiles/pkg/build/build.go` (`Binary`)   | Off by default; `mage build:binary -fips=true` sets it. |
| CI e2e build       | `.github/workflows/e2e.yaml`                | Set alongside the network-isolation env vars above.     |
| Release build      | `.goreleaser.yaml` (`cargoship-fips` build) | Set alongside the existing `CGO_ENABLED=0`.             |

### Release artifacts: FIPS and non-FIPS

Releases ship every target twice, from two GoReleaser build definitions that are identical except for `GOFIPS140`. A Windows archive is a `.zip` in both variants:

| Variant      | Build id         | Archive                             | Package          |
| :----------- | :--------------- | :---------------------------------- | :--------------- |
| Stock crypto | `cargoship`      | `cargoship_<Os>_<Arch>.tar.gz`      | `cargoship`      |
| FIPS 140-3   | `cargoship-fips` | `cargoship_fips_<Os>_<Arch>.tar.gz` | `cargoship-fips` |

Both install the binary as `cargoship`, so the two packages declare `provides: cargoship` and conflict with each other - only one can be installed at a time. Use the verification steps below to confirm which variant an artifact is.

Container images are paired the same way for two of the four image flavours. The static and UBI images ([see the goreleaser doc](goreleaser.md#container-images)) ship in both crypto variants; the `cargoship-deb` and `cargoship-ansible` images are stock-crypto only. So a release publishes these four manifests, the static pair on `ghcr.io/colonel-byte/cargoship` and the UBI pair on `ghcr.io/colonel-byte/cargoship-ubi`:

| Variant      | Static image           | UBI image                  |
| :----------- | :--------------------- | :------------------------- |
| Stock crypto | `cargoship:<tag>`      | `cargoship-ubi:<tag>`      |
| FIPS 140-3   | `cargoship:<tag>-fips` | `cargoship-ubi:<tag>-fips` |

The two halves of a pair share one Dockerfile and differ only in which build artifact GoReleaser feeds them - the FIPS binary installs under the same name and path, so entrypoint, user, `$HOME`, and `/workspace` are identical across all four. Picking the FIPS variant is a pure tag swap.

The packages match as well: the `cargoship-fips` rpm lays down the same `colonel_byte.cargoship` Ansible collection and shell completions as the stock `cargoship` rpm, so the FIPS UBI image has both.

### Verifying a binary was built with FIPS 140-3 enabled

**1. Build metadata (`go version -m`)** - the fastest check. Confirms `GOFIPS140` was set at compile time and that `fips140=on` is the binary's default `GODEBUG`:

```sh
$ mage build:binary -fips=true
$ go version -m build/cargoship_linux_amd64 | grep -i fips
	build	DefaultGODEBUG=fips140=on
	build	GOFIPS140=latest
```

**2. Runtime enforcement (`GODEBUG=fips140=only`)** - the strongest check. `only` makes the runtime refuse any crypto operation that isn't FIPS-approved, instead of just defaulting to FIPS-approved algorithms (`on`, the binary's default). Running the binary this way and having it work normally shows its actual crypto usage stays within the FIPS-approved set:

```sh
$ GODEBUG=fips140=only ./build/cargoship_linux_amd64 version
unset-development-only
```

`version` does no crypto, so on its own it shows only that the module's self-tests pass. A command that reaches a non-approved primitive is refused with an error naming `FIPS 140-only mode`. In cargoship that is all of age and nothing else that has been tried: its keys are X25519, alone or in a post-quantum hybrid, and its payload cipher is ChaCha20-Poly1305, so `vault keygen` and age encryption and decryption fail under `only` with any kind of key, while Ansible Vault passwords and cosign signing and verification keep working. The [age guide](../guides/age-encryption.md#age-and-fips-140-3) says what an operator should do about it. They still work in the binary's default `on` mode, where the FIPS variant runs the same non-approved age primitives the stock one does.

### Verifying a container image was built FIPS-enabled

The image adds no FIPS machinery of its own - it carries the binary verified above, so these checks are the same checks reached through the image. Examples use the snapshot tags a local `--snapshot` run produces (`:<tag>-fips-amd64`); against a real release, drop the `-amd64` platform suffix and use the published tag.

**1. The `fips140` label** - the cheapest triage, and the only check that works without pulling layers or running anything:

```sh
$ docker image inspect ghcr.io/colonel-byte/cargoship:<tag>-fips \
    --format '{{ index .Config.Labels "io.github.colonel-byte.cargoship.fips140" }}'
true
```

Set from `.goreleaser.yaml` on all six images, `"true"` on the two FIPS entries and `"false"` on the four stock ones. It is stated on both sides on purpose: a missing label is ambiguous between a stock image and one built before the variants existed, so treat absence as "unknown", not "no".

Being a label, it records what the release config *claimed*, not what the binary *is*. It is a routing signal for scanners and admission policy; use checks 2-4 when you need the actual property.

**2. Runtime enforcement (`GODEBUG=fips140=only`)** - the strongest check, and the one to reach for first, since it needs nothing but `docker run`. As with the bare binary, `only` makes the runtime refuse any crypto operation outside the FIPS-approved set, so a clean run is real evidence:

```sh
$ docker run --rm -e GODEBUG=fips140=only ghcr.io/colonel-byte/cargoship:<tag>-fips version
<version>
```

A stock image under the same variable does not necessarily fail on `version` alone - it fails once it reaches a non-approved primitive. Exercise a code path that actually does crypto for a conclusive negative.

**3. Build metadata of the shipped binary (`go version -m`)** - proves `GOFIPS140` was set at compile time for the binary that is genuinely inside the image. Neither image has a shell, `go`, or (for the static one) any way to introspect itself, so copy the binary out and inspect it on the host. Note the two variants keep the binary at different paths, per the packaging difference described in the [goreleaser doc](goreleaser.md#rpm-variant):

```sh
$ cid=$(docker create ghcr.io/colonel-byte/cargoship:<tag>-fips)   # static: /usr/local/bin
$ docker cp "$cid:/usr/local/bin/cargoship" /tmp/from-image && docker rm "$cid"
$ go version -m /tmp/from-image | grep -i fips
	build	DefaultGODEBUG=fips140=on
	build	GOFIPS140=latest
```

```sh
$ cid=$(docker create ghcr.io/colonel-byte/cargoship-ubi:<tag>-fips)   # UBI: /usr/bin
$ docker cp "$cid:/usr/bin/cargoship" /tmp/from-ubi-image && docker rm "$cid"
$ go version -m /tmp/from-ubi-image | grep -i fips
	build	DefaultGODEBUG=fips140=on
	build	GOFIPS140=latest
```

Run against a stock image, `grep` matches nothing - that empty result is the expected negative, and is what distinguishes the pair.

**4. The installed package (UBI only)** - the UBI image installs the rpm rather than copying the binary, so the rpm database names the variant directly:

```sh
$ docker run --rm --entrypoint rpm ghcr.io/colonel-byte/cargoship-ubi:<tag>-fips -q cargoship-fips
cargoship-fips-<version>-1.x86_64
```

The stock image answers to `-q cargoship` instead. Since the two packages conflict, exactly one of the two queries succeeds on any given image, which makes this an unambiguous variant check on its own.

**Cross-checking image against archive.** The [binary identity](goreleaser.md#binary-identity) property holds per variant: GoReleaser compiles each variant once and reuses that artifact for its archive, its packages, and both of its images. So the FIPS binary is byte-identical in all three places, and a signature verified against the FIPS archive transitively covers the FIPS images:

```sh
$ sha256sum dist/cargoship-fips_linux_amd64_v1/cargoship /tmp/from-image /tmp/from-ubi-image
f1c536bbfc8657a46e6579f64308a06dee26436c345d807e7f3d6baa7c57a04f  dist/cargoship-fips_linux_amd64_v1/cargoship
f1c536bbfc8657a46e6579f64308a06dee26436c345d807e7f3d6baa7c57a04f  /tmp/from-image
f1c536bbfc8657a46e6579f64308a06dee26436c345d807e7f3d6baa7c57a04f  /tmp/from-ubi-image
```

The FIPS and stock hashes must differ from each other; if they match, the two `dockers_v2` entries are pointing at the same build id and the variants are not really distinct.
### Testing the FIPS variant

`mage test:endToEndNonCluster -fips=true` builds the FIPS variant and runs the whole non-cluster suite against it. Two tests in `test/e2e/noncluster/23_fips_test.go` are about the variant itself: `TestCargoshipFIPSVariant` reads the binary's build settings and fails if they do not match what the run asked for, and `TestCargoshipFIPSOnlyMode` runs commands under `GODEBUG=fips140=only` and pins which are refused. The second runs against either variant, since the setting and not the build draws that line.

The cluster suite can be driven by the FIPS variant as well. Its targets do not build a binary, they use the one under `build/`, so build the variant first and then run a walk - the [Incus backend](e2e-incus.md) is the one to use, since it is real virtual machines of both OS families with a reachable cluster API:

```sh
mage build:binary -fips=true
CARGOSHIP_E2E_DISTRO=rke2 mage test:endToEndClusterIncus
```

That run covers the FIPS binary on the management node and nothing about the nodes. As of this writing the fleet's hosts are not FIPS-enabled - the Rocky nodes boot with `fips_enabled=0`, Ubuntu has no such switch, and no backend has an option to change that - and rke2 is installed on them in its ordinary mode. So what it shows is that the binary's SSH client, package handling and Kubernetes client work through Go's validated module against hosts running stock crypto. It does not show that cargoship connects to a host whose `sshd` accepts only approved algorithms, or that what it installs works on a FIPS-mode kernel; neither has been tested.

### Still to be tested

None of the following has been run, so treat each as unknown rather than as working. They need a fleet whose hosts are FIPS-enabled, which no e2e backend can bring up yet - it would be an option on the Incus or microvm fleet that boots the Enterprise Linux nodes with `fips=1` and the `FIPS` crypto policy.

- **cargoship against FIPS-enabled hosts.** A FIPS-mode `sshd` drops the key exchanges, ciphers and key types outside the approved set, and those are the ones most SSH clients prefer. Whether cargoship's client negotiates with such a host is untested, and so is the fleet's own SSH key, which the harness generates as `ssh-ed25519`.
- **The engines on FIPS-enabled hosts.** Whether the rke2, k3s, kubeadm and k0s installs cargoship performs come up on a FIPS-mode kernel, and whether rke2 then runs in its own FIPS mode, is untested.
- **cargoship under `GODEBUG=fips140=only` against a fleet.** `TestCargoshipFIPSOnlyMode` covers local commands only. No walk has been run with the setting, so what the runtime refuses in the SSH and Kubernetes clients is not known.
