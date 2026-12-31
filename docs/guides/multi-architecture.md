# Multi-Architecture Packages

A distro package normally targets one CPU architecture. A package can instead target several, so that one artifact installs a cluster whose control-plane and worker hosts do not all run the same architecture. This guide covers declaring the architectures, selecting files per architecture, and how such a package is built, published, pulled, and applied.

## Declaring Architectures

`metadata.architectures` lists every architecture the package targets:

```yaml
apiVersion: colonel-byte.dev/v1alpha1
kind: Distro
metadata:
  name: rancher-k3s-multi
  version: 1.36.4-k3s1
  architectures:
    - amd64
    - arm64
```

The supported values are `amd64`, `arm64`, and `riscv64`. Listing the same architecture twice is an error, as is listing one cargoship does not support.

`metadata.architecture`, the scalar field, stays valid for a package targeting a single architecture and means exactly the same thing as a one-entry list. Set one or the other, not both: when both are set the list wins. A definition that sets neither takes the architecture of the machine running `cargoship create`.

## Selecting Files Per Architecture

Most upstream projects publish one binary per architecture, at a different URL and with a different checksum. Write one file entry per architecture, each landing on the same target, and let `selector.arch` decide which one a host receives:

```yaml
files:
  - source: https://github.com/k3s-io/k3s/releases/download/v1.36.4%2Bk3s1/k3s
    target: /usr/local/bin/k3s
    executable: true
    shasum: 835873f37245fc615f547a2fe2af9402a347875f13fa64a1f136de644955ea3f
    selector:
      package: binary
      arch:
        - amd64
  - source: https://github.com/k3s-io/k3s/releases/download/v1.36.4%2Bk3s1/k3s-arm64
    target: /usr/local/bin/k3s
    executable: true
    shasum: c920706346d5ad4e5cd3c7bf1bb09ce71ebe07fec829e513e40f1caf98aed8bb
    selector:
      package: binary
      arch:
        - arm64
```

An entry with no `arch` selector goes to every host, the same way an entry with no `profile` selector goes to every role. That is what the architecture-independent files -- unit files, scripts, `noarch` RPMs -- want.

### Files That Are the Same on Every Architecture

A vendor bundle published as one tag with a tarball per architecture holds its scripts and unit files in every tarball. `noarch` says such a file is the same in all of them, so it takes one entry rather than one per architecture:

```yaml
- source: oci://registry.example.com/vendor/engine:v1.37.1
  extractPath: bin/engine-killall.sh
  target: /usr/local/bin/engine-killall.sh
  executable: true
  selector:
    package: binary
    arch:
      - noarch
```

A host receives the file whatever its architecture, exactly as it does for an entry with no `arch` selector. What `noarch` adds is for an `oci://` source that holds several platforms, which an entry with no `arch` selector cannot be read from. `cargoship create` reads the file from each architecture the package targets that the source offers, and fails when they are not identical:

```text
oci://registry.example.com/vendor/engine:v1.37.1 differs between amd64 and arm64, so it cannot be treated as noarch
```

With a `shasum` declared, the copy that does not match it is reported instead. Either way, write one entry per architecture for that file. Any other kind of source holds one file, so there is nothing to compare.

`noarch` stands alone in the list, and is not a value `metadata.architectures` takes. A package using it has to be applied with a cargoship that knows it: an older one matches it to no host and does not upload the file.

`selector.arch` may otherwise only name architectures the definition declares. A file selecting `x86_64` in a package targeting `amd64` fails at create time rather than silently never uploading. `example/k3s-multi`, `example/rke2-multi-cni-canal` and `example/rke2-multi-cni-cilium` are complete definitions written this way, generated from the same templates as the single-architecture examples, and the `example/upstream-cilium`, `example/upstream-canal` and `example/upstream-flannel` flavors are generated the same way, installing Kubernetes from upstream packages for both architectures plus the CNI each one bakes in.

## Building

`cargoship create` builds every architecture the definition declares into one package. Images are pulled for each of them, so a two-architecture package with images takes roughly twice as long to build and is roughly twice the size.

The archive is named `cargoship-<name>-<arch>-<version>.tar.zst`, and a package covering more than one architecture takes `multi` in the architecture position, since no single architecture describes what it carries:

```
cargoship-rancher-k3s-multi-multi-1.36.4-k3s1.tar.zst
```

### Narrowing With `--architecture`

`--architecture` (`-a`) narrows a definition to one of the architectures it declares, which is how you build a single-architecture package from a multi-architecture definition:

```
cargoship create example/k3s-multi/v1_36/v1.36.4-k3s1 -a arm64
```

It narrows; it does not override. Asking for an architecture the definition does not declare is an error, because the file entries for that architecture were never written. For the same reason it cannot re-target a definition that names a single architecture: `-a arm64` against an `architecture: amd64` definition fails rather than producing an amd64 package labelled arm64. A definition that names no architecture at all is the one case where the flag chooses freely, since there is nothing to contradict.

Narrowing does not invalidate the entries for the architectures left behind. A definition declaring `amd64` and `arm64` narrowed to `amd64` still carries its `arm64` file entries, and those entries are still checked against the full declared list.

## Publishing

A package is one set of blobs whatever the architecture count, so it publishes as a single manifest. The image index tagged at the package version is what makes it resolvable per architecture: it lists that one manifest digest once for every architecture the package covers.

`--tag` names the tag instead. On `publish` it changes the OCI reference alone, leaving the package's own `metadata.version` as built, which is what a promotion between registries wants: the same package published under `staging` and then under a release tag. On `create` it goes further and overrides `metadata.version` itself, so the package is built as that version and the index it publishes to is tagged accordingly. Both work per architecture the same way the version does, so an `amd64` and an `arm64` package given the same tag resolve under one index.

```
cargoship publish cargoship-rancher-k3s-multi-multi-1.36.4-k3s1.tar.zst oci://registry.example.com/distros
```

Ordinary platform resolution therefore works from either architecture, and every consumer lands on the same blobs. Publishing to a tag that already holds an index leaves the entries for architectures the package does not cover alone, so publishing an `amd64` package and then an `arm64` one of the same version leaves both resolvable under the one tag.

Each publish also tags the manifest itself once per architecture, as `<tag>-<arch>`:

| Tag                 | What it names                                      |
| ------------------- | -------------------------------------------------- |
| `1.36.4-k3s1`       | The index, which cargoship resolves a package from |
| `1.36.4-k3s1-amd64` | The manifest                                       |
| `1.36.4-k3s1-arm64` | The manifest                                       |

These add tags and no content. They are for a client that cannot read the index, which records the platform OS as `multi` rather than `linux`; [keeping a package through a Zarf registry prune](mirror-registry.md#keeping-a-package-through-a-zarf-prune) is the case they exist for. Publishing under `--tag` writes them for that tag instead. A tag of that name which already exists in the repository is moved, so do not publish a separate package under `<tag>-<arch>`, and leave room for the suffix in a registry's 128-character tag limit: a tag too long to carry it is refused before anything is uploaded.

`cargoship dev zarf yaml` writes the Zarf package that lists them, and falls back to the manifest's digest for a package that has none. `--arch-tags=false` leaves them out of one publish. To leave them out of every publish, including the one `cargoship mirror --publish` and `cargoship sign` make, set it in the config file:

```yaml
distro:
  publish:
    arch_tags: false
```

Because example packages and templates evolve as new features and settings are introduced, packages published under a general release tag may be updated across Cargoship releases. If an environment requires an immutable, consistent image, either build the definition locally using `cargoship create` or pull the package using its precise tag containing the short commit SHA (e.g. `<version>-<job>-<short git commit>`).

## Pulling

`cargoship pull` resolves the architecture of the machine it runs on, or the one given with `-a`, against the index:

```
cargoship pull oci://registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1 -o .
```

A multi-architecture package resolves from any architecture it covers, and the pulled archive is identical whichever one resolved it.

When nothing in the index matches and the package holds a single manifest, that manifest is pulled anyway: it is the only thing a matching platform could have resolved to, and an `arm64` package is worth having on an `amd64` workstation to inspect, sign, or push elsewhere. Pulling a package is not running it. An index holding several distinct manifests and none for the requested architecture is still an error, since choosing between those is what platform matching is for.

## Applying

Each host in the inventory receives the files its own architecture selects, so a mixed-architecture cluster installs from the one package: an `arm64` worker gets the `arm64` binary, an `amd64` controller gets the `amd64` one, and both get the entries with no `arch` selector. Images are likewise exported per host architecture, so each host loads a tarball holding the images built for it.
