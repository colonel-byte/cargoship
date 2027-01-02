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

`GOFIPS140=latest` is opt-in for the development build, and set unconditionally in the CI e2e build:

| Build path         | File                                      | Notes                                                   |
| :----------------- | :---------------------------------------- | :------------------------------------------------------ |
| Dev-box host build | `magefiles/pkg/build/build.go` (`Binary`) | Off by default; `mage build:binary -fips=true` sets it. |
| CI e2e build       | `.github/workflows/e2e.yaml`              | Set alongside the network-isolation env vars above.     |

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

`version` does no crypto, so on its own it shows only that the module's self-tests pass. A command that reaches a non-approved primitive is refused with an error naming `FIPS 140-only mode`.
