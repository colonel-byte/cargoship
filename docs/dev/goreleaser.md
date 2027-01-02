# GoReleaser Release Pipeline

This document describes how Cargoship turns a pushed tag into published artifacts: archives, Linux packages, container images, and signatures. The pipeline is defined by `.goreleaser.yaml` at the repository root and driven by `.github/workflows/release.yaml`.

This is the *release* path. It is distinct from the [Mage](mage.md) pipeline, which builds binaries for local development and CI checks.

## Trigger

The workflow runs on any pushed tag. Tags are normally created by release-please, so the practical sequence is: merge the release PR, release-please pushes the tag, the goreleaser workflow fires.

## What Gets Published

A single `goreleaser release` run produces:

*   **Archives** - `tar.gz` per OS/arch, named after `uname` conventions (`cargoship_Linux_x86_64.tar.gz`), plus a FIPS 140-3 counterpart per OS/arch (`cargoship_fips_Linux_x86_64.tar.gz`). See [FIPS Variants](#fips-variants).
*   **Packages** - `apk`, `deb`, and `rpm`, from the `nfpms` section, in a `cargoship` and a `cargoship-fips` flavour that conflict with each other at the package level. Packages can be signed when the corresponding signing keys are configured.
*   **Container images** - six multi-platform manifests covering `linux/amd64` and `linux/arm64`: `ghcr.io/colonel-byte/cargoship:<tag>` (Chainguard static, bare binary), `ghcr.io/colonel-byte/cargoship-ubi:<tag>` (AlmaLinux, installs the RPM), `ghcr.io/colonel-byte/cargoship-deb:<tag>` (Debian slim, installs the DEB), `ghcr.io/colonel-byte/cargoship-ansible:<tag>` (AlmaLinux, installs the RPM and Ansible dependencies), and the FIPS 140-3 counterparts of the first two at `ghcr.io/colonel-byte/cargoship:<tag>-fips` and `ghcr.io/colonel-byte/cargoship-ubi:<tag>-fips`. Only the release tag is pushed: there is no `latest`.
*   **Ansible collection** - a tarball, `colonel_byte-cargoship-<version>.tar.gz`, built from `ansible/colonel_byte/cargoship` and attached to the release with its own cosign bundle. It is not published to Galaxy: the management node that runs the playbooks is inside the airlock and installs it from the tarball.
*   **Nix package** - `pkgs/cargoship/package.nix`, a derivation over the released archives, and `pkgs/cargoship_<version>/package.nix`, the same derivation kept per release so an older version stays installable, plus the FIPS pair `pkgs/cargoship_fips/package.nix` and `pkgs/cargoship_fips_<version>/package.nix` over the FIPS archives, all committed to [`colonel-byte/nur-packages`](https://github.com/colonel-byte/nur-packages) by the `nix` section. Skipped for a prerelease tag, and whenever `NUR_PACKAGES_TOKEN` is empty.
*   **SBOMs** - one per archive, via Syft.
*   **Signatures** - cosign `sigstore.json` bundles over the checksums file and every archive, plus registry signatures over every container image. Package signatures are configured separately through nfpm.

## The Ansible Collection

The collection is not built by a `builds` entry, because nothing about a collection is compiled. `hack/ansible-build-collection.sh` runs as a `before` hook, taking the collection directory as its third argument, calls `ansible-galaxy collection build`, writes the tarball to `bin/ansible`, and signs it when `COSIGN_PRIVATE_KEY` is set. Two `release.extra_files` globs then attach the tarball and its bundle.

The script is given the release version and fails when the collection's `galaxy.yml` disagrees with it. release-please keeps the two in step through the `extra-files` entry in `release-please-config.json`, so a disagreement means the release PR did not update what it should have, and publishing a collection whose version is not the one being released is worse than a failed release. A snapshot passes no version, because a snapshot's version is not in `galaxy.yml` and never will be.

The tarball is signed by the script rather than by the `signs` section, and is absent from `checksums.txt`, because both of those cover artifacts the pipeline itself produced. Verify it with its bundle:

```sh
cosign verify-blob --key cosign.pub \
  --bundle colonel_byte-cargoship-<version>.tar.gz.sigstore.json \
  colonel_byte-cargoship-<version>.tar.gz
```

## Build Matrix

The `builds` section has two entries. `cargoship` (`./cmd/cargoship`) compiles `linux`, `darwin` and `windows` against `amd64`, `arm64` and `riscv64`, and `cargoship-fips` is the same build with `GOFIPS140=latest` added to its environment - see [FIPS Variants](#fips-variants). Three settings there matter more than they look:

*   **`CGO_ENABLED=0`** - produces a statically linked binary. This is what lets the default image sit on `cgr.dev/chainguard/static`, which ships no libc, no shell, and no package manager; a dynamically linked binary fails there with a confusing `no such file or directory` on exec.
*   **`ldflags -X`** - stamps `config.CLIVersion` and `config.CLICommit`, which is what `cargoship version` prints.
*   **`mod_timestamp: {{ .CommitTimestamp }}`** - pins file mtimes to the commit for reproducibility. `nfpms.mtime` and the image's `org.opencontainers.image.created` label use `.CommitDate` for the same reason.

## Container Images

Images are configured under `dockers_v2`, which replaced the older `dockers` + `docker_manifests` pair. GoReleaser emits every platform and the manifest list that fans out to them from a single `docker buildx build --push`.

Three consequences are worth internalizing:

1.  **Images build during the publish phase**, not the build phase. `goreleaser build` and `goreleaser release --skip=publish` never touch them. Use `--snapshot` to exercise the Dockerfile.
2.  **A multi-platform-capable buildx builder is required.** The default `docker` driver cannot produce a manifest, hence the `setup-buildx-action` step in the workflow.
3.  **Snapshots emit per-platform tags** (`:<tag>-amd64`, `:<tag>-arm64`) rather than a manifest, because buildx cannot create a manifest without pushing. Real releases publish the single manifest tag.

`dockers_v2` is still flagged experimental upstream and prints a warning on every run. It becomes plain `dockers` in GoReleaser v3.

### The Dockerfile Contract

All four Dockerfiles live under `containers/` - `containers/base/Dockerfile`, `containers/ubi/Dockerfile`, `containers/deb/Dockerfile`, and `containers/ansible/Dockerfile` - and each is named explicitly by its `dockers_v2` entry's `dockerfile:` key. There are four Dockerfiles but six entries: `containers/base` and `containers/ubi` are each built twice, once per crypto variant, with only `ids:` differing. See [FIPS Variants](#fips-variants). None compiles anything: GoReleaser has already built the binaries and packages by the time they run. The static image copies the binary; the UBI and Ansible images install the RPM, while the Debian image installs the DEB. Adding a *compiling* stage to any of them would duplicate that work and break the guarantee described under [Binary Identity](#binary-identity).

The directory name is deliberately generic: `containers/base/` is the plain-binary image whatever base it happens to sit on, so a future base swap does not force another rename. If it is ever renamed anyway, three other files have to move with it in the same commit - the `dockerfile:` key in `.goreleaser.yaml`, and the lint matrix in `.github/workflows/scan-lint.yaml` (Renovate's docker manager discovers Dockerfiles by pattern, so it needs no edit).

`dockers_v2` hands the Dockerfile a temporary context laid out one directory per platform, which is why the binary is copied from `$TARGETPLATFORM` rather than the context root:

```
<context>/Dockerfile
<context>/linux/amd64/cargoship
<context>/linux/arm64/cargoship
```

The source tree is **not** in that context. Anything else the image needs must be declared in `extra_files`.

The UBI file is single-stage: a `FROM`, a `COPY` of the rpm, and `RUN`s that install it and lay out the unprivileged user's directories.

The static file has to be two-stage. `cgr.dev/chainguard/static` carries no shell and no package manager, so the runtime image cannot `mkdir`, `chmod`, or `chown` anything for itself. A small Alpine `skeleton` stage builds the directory tree under `/skeleton` and the runtime stage copies it in. That stage creates empty directories only - nothing architecture-specific - so it is pinned to `--platform=$BUILDPLATFORM` and never runs under emulation.

Copy the skeleton **at its root**, not directory by directory:

```dockerfile
COPY --from=skeleton /skeleton/ /
```

A `COPY` whose destination directory does not yet exist creates that directory root-owned and carries ownership only on the entries beneath it. `COPY --from=skeleton /skeleton/workspace /workspace` therefore produces a `root:root` `/workspace` that uid `65532` cannot write to - the failure surfaces at runtime, not at build time. Merging the tree into `/` preserves every directory's own uid, gid, and mode.

A `$BUILDPLATFORM` stage is not automatically cheaper, and speed is not why the split exists. On the older Alpine-based version of this file, hoisting its one `RUN` into a build-platform stage measured *slower* on a `--no-cache` `linux/arm64` build (~1.9s vs ~1.3s): busybox `adduser`/`mkdir` under QEMU cost less than an extra stage and its `COPY`s. The split is here because the runtime base cannot execute anything at all.

### Base Image Pinning

Every `FROM` pins its base to a digest, in `tag@sha256:...` form:

```dockerfile
FROM cgr.dev/chainguard/static:latest@sha256:<index digest>
```

The tag stays in the reference for readability; the digest is what actually resolves. Keep the digest a **manifest-list (index) digest**, not a per-platform one, or the `linux/arm64` build will fail to find its platform:

```sh
docker buildx imagetools inspect cgr.dev/chainguard/static:latest --format '{{ .Manifest.Digest }}'
```

One convention here exists to keep the dependency updater working, and it looks redundant until you know why:

*   **The reference is repeated on every `FROM`** rather than hoisted into an `ARG`. Literal `FROM` lines are what every Dockerfile parser in the pipeline - Renovate's docker manager, hadolint - reads reliably; `FROM ${BASE_IMAGE}` and stage aliasing (`FROM alpine@sha256:... AS base` then `FROM base`) each hide the pinned reference from at least one of them, and a pin nothing sees is a pin nothing refreshes.

The images carry no `LABEL` instructions of their own. Every `org.opencontainers.image.*` label, `base.name` and `base.digest` included, is set by `.goreleaser.yaml` from the `{{ .BaseImage }}` and `{{ .BaseImageDigest }}` templates goreleaser resolves at build time. That is why there is nothing here to drift and no check for it: a hand-written label could disagree with the `FROM` it describes, and a templated one cannot.

One base needs more care than the others. **`cgr.dev/chainguard/static` publishes `:latest` and nothing else** on Chainguard's free tier, and old digests are garbage-collected as the tag moves. A stale pin there does not merely go out of date - it eventually stops resolving, and the build fails with `manifest unknown`. That is the failure to expect if this image breaks without the Dockerfile changing; refresh the digest with the command above.

Renovate's `docker` manager tracks every `containers/*/Dockerfile` (see `.github/renovate.json5`), opening one pull request per image on its hourly schedule, which is what keeps that pin inside the retention window.

### Linting

Dockerfiles are linted by [hadolint](https://github.com/hadolint/hadolint) in two places:

*   **`.pre-commit-config.yaml`** - the `hadolint-docker` hook, which runs the linter in a container and so needs a working Docker daemon. It picks up any file pre-commit identifies as a Dockerfile, excluding `vendor/`.
*   **`.github/workflows/scan-lint.yaml`** - the `containers` job, a matrix over the four Dockerfile paths.

The CI job lists paths explicitly rather than globbing. The action's `recursive` mode searches from the repository root, which would pull in the vendored Dockerfiles under `vendor/` - several of which do not pass. **Add a new path to that matrix when adding an image variant**; the pre-commit hook picks it up on its own.

Default rules and the default `info` failure threshold apply; there is no `.hadolint.yaml`.

### RPM Variant

A second `dockers_v2` entry builds `containers/ubi/Dockerfile` and publishes `ghcr.io/colonel-byte/cargoship-ubi:<tag>`. It is based on AlmaLinux and installs the signed Cargoship RPM so the package is registered in the image's RPM database.

The static image copies the binary directly; this image installs the same RPM produced by the `nfpms` section.

```sh
$ docker run --rm --entrypoint rpm \
  ghcr.io/colonel-byte/cargoship-ubi:<tag> -q cargoship
cargoship-<version>-1.x86_64
```

`rpm -V cargoship` and `rpm -ql cargoship` work as well, which is the main
reason to use an RPM-based image.

Details worth knowing before editing it:

*   **`ids: [packagers]`** selects the nfpms artifacts for the build context instead of the raw binary. All three formats share one nfpms id, so the `.apk` and `.deb` also land in the context; the Dockerfile selects the target-platform RPM.
*   **The RPM signature is verified at build time.** `crypto/software@conlon.dev.gpg` is supplied through `extra_files`, imported into the image keyring, and checked with `rpm --checksig` before installation.
*   **The install step must run on the target platform.** RPM unpacks an architecture-specific binary into the target root filesystem, so the install cannot be moved to a `$BUILDPLATFORM` stage. This is why the `linux/arm64` build requires QEMU.
*   **The binary lands in `/usr/bin`** according to `nfpms.rpm.prefixes`, not `/usr/local/bin` as in the static image. The entrypoint differs accordingly; the `nonroot` account, `$HOME`, and `/workspace` layout remain compatible.
*   **Package versions are pinned** via Dockerfile `ARG` defaults (`BASH_COMPLETION_VERSION`, and `ANSIBLE_CORE_VERSION` for the ansible image) and explicitly passed in `.goreleaser.yaml` under `build_args` to comply with Hadolint `DL3041` and ensure reproducible image builds. Run `mage dev:dnfPins` to query the AlmaLinux repodata and refresh the pins when upstream packages roll forward. Only packages an image still installs are pinned, so dropping an install means dropping its pin from `magefiles/pkg/devtools/dnfpins` too.

The AlmaLinux base is substantially larger than the static image. Recheck exact image sizes after base-image updates rather than relying on a fixed comparison.

### Debian Variant

`containers/deb/Dockerfile`, published as `ghcr.io/colonel-byte/cargoship-deb:<tag>`, is the Debian-family counterpart to the RPM image. It installs the DEB produced by the `nfpms` section with `dpkg`, registering Cargoship in the image's dpkg database.

```sh
$ docker run --rm --entrypoint dpkg \
  ghcr.io/colonel-byte/cargoship-deb:<tag> -s cargoship
Package: cargoship
Status: install ok installed
```

`dpkg -L cargoship` and `dpkg -V cargoship` work as well, which is the main reason to use a Debian-based image.

Its other job is coverage: the `.deb` is produced by every release, so this image exercises installation of that package format during the image build.

Details worth knowing before editing it:

*   **The directory is named for the package format, not the base.** This image exists to exercise the `.deb`; changing Debian to Ubuntu would not change that purpose.
*   **`dpkg -i`, not `apt-get install`.** The package declares no dependencies, so nothing needs resolving and the build remains hermetic.
*   **The binary lands in `/usr/bin`**, as it does in the RPM-based images.
*   **`dpkg -i` does not verify package signatures.** The `_gpgorigin` member is available for `debsig-verify` and repository tooling, but is not checked by this Dockerfile.

### Ansible Variant

A third `dockers_v2` entry builds `containers/ansible/Dockerfile` and publishes `ghcr.io/colonel-byte/cargoship-ansible:<tag>`. It provides a management-node image based on AlmaLinux.

The image installs `ansible-core`, `bash-completion` and the signed Cargoship RPM, and nothing else. The RPM carries the collection, which lands on Ansible's system collection path:

`/usr/share/ansible/collections/ansible_collections`

The container is the management node: Ansible and Cargoship run inside it, while Cargoship opens SSH connections from the container to the external fleet.

Details worth knowing before editing it:

*   **`ids: [packagers]`** supplies the generated package artifacts. The Dockerfile selects the target-platform RPM and ignores the `.apk` and `.deb` files that share the nfpms output.
*   **The RPM signature is verified during the build** using `crypto/software@conlon.dev.gpg`, which is supplied through `extra_files`, imported into the image keyring, and checked before installation.
*   **Package versions for `ansible-core` and `bash-completion` are pinned** via Dockerfile `ARG` defaults (`ANSIBLE_CORE_VERSION` and `BASH_COMPLETION_VERSION`) and explicitly passed in `.goreleaser.yaml` under `build_args` to comply with Hadolint `DL3041` and ensure reproducible image builds. Run `mage dev:dnfPins` to query the AlmaLinux repodata and refresh both pins when upstream packages roll forward.
*   **The build does not install anything from `requirements.yml`.** `ansible/colonel_byte/cargoship/requirements.yml` declares the collection's own dependencies for a consumer that installs it from Galaxy; the image build runs `ansible-galaxy collection list` instead, as an assertion that the RPM put `colonel_byte.cargoship` somewhere `ansible-core` will find it. That check is only possible here, where the collection, the binary its modules dispatch to, and an `ansible-core` to find them are all present.
*   **There is no `ENTRYPOINT`.** The image is intended to run  `ansible-playbook`, `ansible-inventory`, `ansible-galaxy`, or Cargoship as needed. Its default command is `ansible-playbook --help`.
*   **The build validates the installed Cargoship package** by running `cargoship version`.

```sh
docker run --rm \
  -v "$PWD:/workspace" \
  ghcr.io/colonel-byte/cargoship-ansible:<tag> \
  ansible-playbook -i inventory.yml site.yml
```

### FIPS Variants

The `base` and `ubi` images each ship twice: once against stock Go crypto and once against the `cargoship-fips` build, which sets `GOFIPS140=latest`. The `deb` and `ansible` images ship stock only. That yields six `dockers_v2` entries and six published manifests.

| Entry id             | Dockerfile           | `ids:`           | Tags                             | `fips140` |
| :------------------- | :------------------- | :--------------- | :------------------------------- | :-------- |
| `cargoship`          | `containers/base`    | `cargoship`      | `:<tag>` on `cargoship`          | `false`   |
| `cargoship-fips`     | `containers/base`    | `cargoship-fips` | `:<tag>-fips` on `cargoship`     | `true`    |
| `cargoship-ubi`      | `containers/ubi`     | `packagers`      | `:<tag>` on `cargoship-ubi`      | `false`   |
| `cargoship-ubi-fips` | `containers/ubi`     | `packagers-fips` | `:<tag>-fips` on `cargoship-ubi` | `true`    |
| `cargoship-deb`      | `containers/deb`     | `packagers`      | `:<tag>` on `cargoship-deb`      | `false`   |
| `cargoship-ansible`  | `containers/ansible` | `packagers`      | `:<tag>` on `cargoship-ansible`  | `false`   |

`cargoship-ubi-fips` installs the `cargoship-fips` rpm, which lays down the same `colonel_byte.cargoship` collection and shell completions as the stock `packagers` rpm, so the two UBI images differ only in the crypto module.

**The Dockerfiles are shared, not forked.** The FIPS binary is still named `cargoship` and its rpm still installs under `/usr/bin`, so a Dockerfile cannot tell which variant it was handed and does not need to. `ids:` is the entire difference - it selects which upstream artifact lands in the build context.

Keeping them shared is deliberate and worth preserving. A forked `containers/base-fips/Dockerfile` would double the hadolint matrix in `.github/workflows/scan-lint.yaml` and split the base-image pins across two files for Renovate to move separately - for zero difference in content.

**The FIPS-ness is declared with a label**, `io.github.colonel-byte.cargoship.fips140`, set in `.goreleaser.yaml` rather than in a `Dockerfile`. It has to live there: it varies per entry, and the paired entries read the same file. It is set on all six images - `"true"` on the two FIPS entries, `"false"` on the four stock ones - because an absent label cannot be distinguished from an image built before the variants existed. The key is a custom reverse-DNS one, not an `org.opencontainers.*` key, so it never collides with the `LABEL` block in either Dockerfile; see [OCI Labels](#oci-labels) for why a collision would matter.

Nothing sets `GODEBUG` in the image. A `GOFIPS140` build already defaults to `fips140=on`, so the binary arrives in FIPS mode on its own, and pinning `fips140=only` in `ENV` would be a policy decision better left to the deployment. Callers who want the stricter mode pass it at `docker run` time, which is also how you verify the image - see [Verifying a container image](fips-build.md#verifying-a-container-image-was-built-fips-enabled).

No workflow changes are needed for any of this. `docker_signs` leaves `artifacts` unset and so covers all six images, and the release job's existing QEMU and buildx setup already handles them.

### Image Runtime Layout

*   Runs as uid/gid `65532`, which has a real `/etc/passwd` entry named `nonroot` with home `/home/nonroot` in all six images, so `os/user` lookups and `$HOME` agree with each other and across variants. The static image inherits that account from its base; the package-installing images create it to match. The `USER` line stays numeric (`65532:65532`) so the image still runs correctly under a `runAsUser` that ignores names.
*   `HOME=/home/nonroot`, which backs viper's `$HOME/.zarf` config search path (`cmd/viper.go`) and the default cache path `~/.cargoship-cache` (`config/common.go`). Both directories are pre-created and owned by `65532`, as is `~/.ssh` at 0700.
*   `WORKDIR /workspace`. Since `.` is viper's first config search path, bind-mounting a package directory there picks up `cargoship-config.yaml` with no extra flags:

```sh
docker run --rm -v "$PWD:/workspace" ghcr.io/colonel-byte/cargoship:<tag> apply ...
```

### OCI Labels

Labels are split by whether they change per release. Static ones (title, description, source, licenses, base image) live in each `Dockerfile`; per-release ones (version, revision, created) are set in `.goreleaser.yaml`. See [Base Image Pinning](#base-image-pinning) for why `org.opencontainers.image.base.name` deliberately omits the digest. Keep them separate - a `--label` flag silently overrides a `LABEL` of the same key, so duplicating a key across a Dockerfile and `.goreleaser.yaml` creates two sources of truth.

## Package Signing

The `nfpms` packages carry signatures of their own, independent of cosign. That needs **two key pairs**, because nfpm signs rpm and deb with OpenPGP but signs apk with a bare RSA key:

| Format   | Key type | Path variable      | Repository secret                                               |
| -------- | -------- | ------------------ | --------------------------------------------------------------- |
| rpm, deb | OpenPGP  | `GPG_KEY_PATH`     | `GPG_PRIVATE_KEY`, and `GPG_PASSPHRASE` if the key is protected |
| apk      | RSA, PEM | `APK_RSA_KEY_PATH` | `APK_RSA_PRIVATE_KEY`                                           |

Handing the OpenPGP key to the apk signer does not degrade quietly - it fails the release with `signing error: no PEM block found`.

The public halves live in `crypto/`, both named after the maintainer address: `crypto/software@conlon.dev.gpg` (`A1D4 DF69 80C8 2444 99C3  D1F9 96F5 5C80 CFB1 EFCB`, expires 2046-09-14) and `crypto/software@conlon.dev.rsa.pub`. The latter's filename is not a convention - it is the name apk itself looks for.

### Generating the Keys

`hack/gen-signing-keys.sh` produces both pairs in the shapes nfpm accepts, building the OpenPGP key in a throwaway `GNUPGHOME` so your own keyring is untouched:

```sh
hack/gen-signing-keys.sh ~/cargoship-keys
```

It reads the maintainer address out of `.goreleaser.yaml` and names the apk public key after it, which is not cosmetic - see below. Set `GPG_PASSPHRASE` to protect the OpenPGP key. It refuses to overwrite existing files, because replacing a key already in use invalidates every package signed with it.

Constraints worth knowing before doing any of this by hand:

*   **The apk RSA key cannot be encrypted.** nfpm understands only the legacy DEK-Info PEM encryption, so the PKCS#8 output of `openssl genrsa -aes256` is rejected with `key type "ENCRYPTED PRIVATE KEY" is not supported`, and `NFPM_APK_PASSPHRASE` cannot help. Its protection is the repository secret and nothing else.
*   **The apk key name is baked into every package.** nfpm defaults it to the maintainer address parsed from `nfpms.maintainer`, records the signature as the tar member `.SIGN.RSA.software@conlon.dev.rsa.pub`, and apk then looks for a file of that name under `/etc/apk/keys`. Changing `nfpms.maintainer`, or setting `apk.signature.key_name`, breaks the path every existing consumer deployed.
*   **`key_file` is a path, not key material.** Unlike `COSIGN_PRIVATE_KEY`, which cosign reads straight from the environment, these must exist as files. The workflow writes both secrets under `$RUNNER_TEMP` - outside the checkout, so no `.goreleaser.yaml` glob can sweep them up - and removes them in an `if: always()` step.

### Degrading to Unsigned

Both `key_file` values are guarded:

```yaml
key_file: '{{ if ne (index .Env "GPG_KEY_PATH") "" }}{{ .Env.GPG_KEY_PATH }}{{ else }}{{ end }}'
```

The `index .Env` form is load-bearing. A bare `{{ .Env.GPG_KEY_PATH }}` on an unset variable aborts the run with `map has no entry for key "GPG_KEY_PATH"`; the guard turns an unset variable into an unsigned package instead. That is what a local snapshot wants and what a release does not, so the workflow emits a `::warning::` for each missing secret rather than letting the absence pass unremarked.

### Verifying

```sh
# rpm
sudo rpmkeys --import 'crypto/software@conlon.dev.gpg'
rpm -K cargoship_<version>_linux_amd64.rpm          # digests signatures OK

# apk - the filename is the name the signature records, so this is a plain copy
cp 'crypto/software@conlon.dev.rsa.pub' /etc/apk/keys/
apk add ./cargoship_<version>_linux_amd64.apk       # no --allow-untrusted

# deb - the signature covers the three ar members concatenated, in order
ar x cargoship_<version>_linux_amd64.deb
cat debian-binary control.tar.gz data.tar.zst > combined
gpg --verify _gpgorigin combined
```

`dpkg -i` never checks that signature itself; `_gpgorigin` exists for `debsig-verify` and repository tooling.


## Image Signing

`docker_signs` signs the published images with cosign, using the same `COSIGN_PRIVATE_KEY` / `COSIGN_PASSWORD` pair as the archive signatures - no extra workflow configuration is needed.

```yaml
docker_signs:
  - id: images
    cmd: cosign
    args: ["sign", "--key=env://COSIGN_PRIVATE_KEY", "${artifact}@${digest}", "--yes"]
    stdin: "{{ .Env.COSIGN_PASSWORD }}"
```

Two details:

*   **`artifacts` is deliberately unset.** Its default targets the images built by `dockers_v2`; the named values (`images`, `manifests`) address the deprecated `dockers` and `docker_manifests` pipes instead.
*   **`${artifact}@${digest}`, not `${artifact}`.** GoReleaser captures the digest from the push and signs that exact image, so a concurrent push to the same tag cannot end up signed by mistake.

Unlike the archive signatures, this produces no local file - cosign pushes the signature to the registry beside the image, which is why the pipe runs at the very end of publishing. Verify a released image with:

```sh
cosign verify --key cosign.pub ghcr.io/colonel-byte/cargoship:<tag>
```

This pipe only runs on a real publish. A `--snapshot` run pushes nothing, so it never exercises signing.

## Binary Identity

The binary is byte-identical everywhere it ships: the release archive, the apk/deb/rpm packages, the static image, the UBI image (where it arrives via `rpm --install`), the Debian image (`dpkg --install`), and the Ansible image (`rpm --install`). GoReleaser compiles once per target and reuses that one artifact downstream.

The property holds *per crypto variant*, not across them: the stock binary is identical across stock artifacts and the FIPS binary across FIPS artifacts, and the two necessarily differ from each other. Compare like with like when checking it.

This means a cosign verification against the released archive transitively covers the binary shipped in the image. Verify it yourself after a snapshot run:

```sh
sha256sum dist/cargoship_linux_amd64_v1/cargoship
cid=$(docker create ghcr.io/colonel-byte/cargoship:<tag>-amd64)
docker cp "$cid:/usr/local/bin/cargoship" /tmp/from-image && docker rm "$cid"
sha256sum /tmp/from-image
```

The property holds only because no Dockerfile compiles anything.

## CI Workflow Steps

Each setup step in `.github/workflows/release.yaml` exists for a specific reason:

*   **Syft** - generates the archive SBOMs.
*   **ansible-core** - supplies `ansible-galaxy`, which builds the collection tarball in the `before` hook. Nothing else in the pipeline needs Ansible.
*   **cosign** - signs checksums, archives, and the published images; needs `COSIGN_PRIVATE_KEY` and `COSIGN_PASSWORD`.
*   **Setup package signing keys** - materializes `GPG_PRIVATE_KEY` and `APK_RSA_PRIVATE_KEY` as files under `$RUNNER_TEMP` and exports their paths, because nfpm takes a path rather than key material. See [Package Signing](#package-signing). A paired `if: always()` step deletes them.
*   **QEMU** - registers binfmt handlers for cross-platform builds. Required by the package-installing images: `rpm --install` and `dpkg --install` unpack architecture-specific files and must run on the target platform, so their `linux/arm64` builds run under emulation. The static image does not need it - its only `RUN` is pinned to `$BUILDPLATFORM`.
*   **Buildx** - required, not optional; provisions the container driver that can emit a multi-platform manifest.
*   **GHCR login** - required to push. The job's `packages: write` permission is an authorization, not a credential.
*   **`fetch-depth: 0`** - GoReleaser needs full history to resolve tags and changelog range.

## Local Testing

Validate the config without building anything:

```sh
goreleaser check
```

Run the whole pipeline locally without publishing. Skip the signing and SBOM stages unless you have cosign keys in your environment:

```sh
TMPDIR=/home/$USER/.cache/goreleaser-tmp \
  goreleaser release --snapshot --clean --skip=sign,sbom,announce,validate,before
```

Three gotchas:

*   **Set `TMPDIR` to a path on a real disk.** The default `/run/user/<uid>/tmp` is a small tmpfs, and the Go build cache for the full matrix - twelve targets across the two builds - will overrun it. The failure is a flood of `no space left on device` from the compiler.
*   **Do not add `--skip=publish`** if you want images. Under `dockers_v2` that skips image builds entirely.
*   **`--skip=sign` also disables package signing**, not just cosign. GoReleaser's nfpm pipe zeroes all three `Signature` structs when that skip is set (`internal/pipe/nfpm/nfpm.go`), so a run that skips signing produces unsigned packages no matter what `GPG_KEY_PATH` and `APK_RSA_KEY_PATH` say. To exercise package signing locally, drop `sign` from the skip list and supply cosign keys too.

Artifacts land in `dist/`, which is gitignored.
