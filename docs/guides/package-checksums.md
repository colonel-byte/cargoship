# Comparing Package Checksums

Two archives can hold the same package and still have different checksums. This guide explains why, and how to compare the packages instead of the archives.

## Why the archive checksum changes

A package archive is a tar compressed with zstd. Zstd defines how to decompress data, not the exact bytes a compressor has to produce, so a new version of the compression library can write the same tar as different bytes. Cargoship picks up new versions of that library as it is released.

This is a known limitation: the checksum of a `.tar.zst` is only comparable between archives written by the same cargoship version. A package built with cargoship v0.43.1 or earlier, then published and pulled back with v0.44.0 or later, is one example. The pulled archive has a different checksum, and the package in it is the same.

The same limit applies to `create --reproducible`. Identical inputs give a byte-identical archive when the same cargoship version builds both.

## Compare the package instead

Checksum the `distro.yaml` inside each archive:

```sh
cargoship dev sha256sum ./my-package.tar.zst --extract-path distro.yaml
```

The same result for both archives means the same package. `distro.yaml` records `metadata.aggregateChecksum`, the checksum of `checksums.txt`, and `checksums.txt` lists a checksum for every other file in the package. No compression is involved, so the result does not depend on the cargoship version. Only that one file is written to the temporary directory, and it is removed afterwards.

A different result does not always mean different contents:

- **Signing rewrites `distro.yaml`**, so a package has a different result before and after it is signed.
- **Each build records its own time**, so two builds of one definition differ unless both used `--reproducible`.

In both cases, compare `metadata.aggregateChecksum` in the two `distro.yaml` files. It covers the packaged files and nothing else.

## Which checksum to use

| Question                                       | What to compare                                            |
| ---------------------------------------------- | ---------------------------------------------------------- |
| Did this file survive a copy or a transfer?    | The checksum of the `.tar.zst` itself                      |
| Are these two archives the same package?       | The checksum of `distro.yaml`                              |
| Do these two packages carry the same files?    | `metadata.aggregateChecksum` in `distro.yaml`              |
| Did this package come from who I think it did? | The signature, see [Signing Packages](signing-packages.md) |

The `distro.yaml` checksum says which package an archive claims to be. It does not read the other files, so it does not notice one that was damaged. Cargoship checks those against `checksums.txt` whenever it loads a package, and refuses a package that does not match.
