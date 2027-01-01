# Working in `magefiles/`

This directory houses the repository's task automation layer using Mage.

## Layout and Organization

The top level of `magefiles/` is strictly for Mage namespace declarations, targets, and flag parsers in `package main`. Do not place heavy domain logic, parsers, HTTP scrapers, code generators, or template walkers directly in `package main` files at the root of `magefiles/`.

All implementation logic belongs in modular Go packages under `magefiles/pkg/`:

| Path                        | Purpose                                                                                               |
| --------------------------- | ----------------------------------------------------------------------------------------------------- |
| `magefiles/build.go`        | Mage entrypoint for the `Build` namespace (`build:binary`, `build:all`, `build:examples`)             |
| `magefiles/dev.go`          | Mage entrypoint for the `Dev` namespace (`dev:clean`, `dev:tidy`, `dev:vendor`, `dev:dnfPins`, etc.)  |
| `magefiles/generate.go`     | Mage entrypoint for the `Generate` namespace (`generate:document`, `generate:schema`, etc.)           |
| `magefiles/test.go`         | Mage entrypoint for the `Test` namespace (`test:endToEnd`, `test:fuzz`, etc.)                         |
| `magefiles/core/core.go`    | Bootstrapping main package for `go run ./magefiles/core`                                              |
| `magefiles/e2ewatch/`       | `dev:e2eWatch` without mage, for starting it beside a run                                             |
| `magefiles/pkg/build/`      | Binary building, compiler/linker flag assembly, and example package compilation                       |
| `magefiles/pkg/devtools/`   | Developer tooling: AlmaLinux repodata parsing (`dnfpins`), Scorecard vendor overrides (`osv`)         |
| `magefiles/pkg/e2ewatch/`   | Records cluster e2e runs, and shows how far each one has got                                          |
| `magefiles/pkg/gen/`        | Generators: `completion/`, `docs/`, `engineconfig/` (k3s/rke2 codegen & pins), `examples/`, `schema/` |
| `magefiles/pkg/testrunner/` | End-to-end and fuzz test runners                                                                      |
| `magefiles/pkg/util/`       | Shared helper functions (aligned table formatting, git commit resolution, clean utilities)            |

## Target Structure Rules

1. **Keep Root Namespace Targets Thin**: Root Mage methods (`build.go`, `dev.go`, `generate.go`, `test.go`) should only perform argument defaults, environmental setup, or high-level status output, delegating immediately to the appropriate package under `magefiles/pkg/`.
2. **Encapsulate and Test**: Logic under `magefiles/pkg/` should be written as standard Go packages with unit test files (`*_test.go`) adhering to the table-driven test formatting guidelines in the root `AGENTS.md`.

## Every pin needs an owner

A pinned value is a version, tag, digest, or checksum written into the tree that names something living upstream: a container image digest, a `dnf` package version, an upstream distro tag, a cloud image's `sha256`. Pinning is the right default here - the management node is air-gapped and a build has to be reproducible - but a pin with nothing watching it goes stale silently. Nothing fails; the tree just keeps installing a version that stopped being current, and often stopped being patched, months ago.

So a new pin is not done when it is written. It is done when something can move it. Pick one of two owners and wire it up in the same change:

- **A mage target that rewrites the pin in place** - when the current value has to be *discovered* (queried from repodata, resolved from a registry, read from an upstream checksum file) and then written back into one or more files. The target does the query, the rewrite, and the reporting; the human runs it and reviews the diff. `mage generate:updatePins` is the model: it rewrites the upstream k3s/RKE2 tags in `thirdparty-src/pins.json`. `mage dev:dnfPins` can still rewrite the `ansible-core` and `bash-completion` pins by hand, but Renovate owns those. `example/assets.json` is owned this way too, in two halves: `CARGOSHIP_EXAMPLES_NO_CACHE=1 mage generate:examples` rewrites it, and `mage generate:verifyAssets` is what tells you to - it re-fetches every committed image manifest, reads no cache, and exits non-zero on drift. A pin whose value is a whole list needs the second half, since a human will not spot a changed image in a 1000-line file by reading it.
- **A Renovate manager, configured in [`.github/renovate.json5`](../.github/renovate.json5)** - when the pin sits in a file format Renovate already parses, so it costs nothing beyond the grouping rules that file carries. The `docker` manager keeps the digests in `containers/*/Dockerfile` current; `gomod`, `github-actions`, `pre-commit`, and `npm` cover the rest. A pin in a file no real manager reads can still be owned by the custom regex managers there: annotate the line above the value with `# renovate: datasource=… depName=…` and Renovate moves it - the `ansible-core` RPM pin in `containers/ansible/Dockerfile` is the worked example, read from AlmaLinux 10 repodata through the `rpm` datasource. A Go string constant in the example generator is owned the same way, with `// renovate:` above it: the two `k3s-selinux` release tags in `magefiles/pkg/gen/examples/distros.go` each carry a `regex:` versioning that holds one to the stable channel and the other to testing, and `mage generate:examples` re-renders what a bump changes.

Prefer the Renovate manager when the format is already supported: it opens the PR unprompted and needs nobody to remember. Reach for a mage target when the value has to be discovered rather than looked up in a registry - a bespoke JSON manifest, a checksum beside a URL.

The rule holds for values pinned outside `magefiles/` too, which is most of them. This section lives here because the automation does.

If neither fits, say so where the pin is. The microvm guest images in `test/microvm/image.go` carry a `url` and a `sha256` that nothing updates automatically - bumping them is a written procedure in [`docs/dev/microvm.md`](../docs/dev/microvm.md) instead, because the new build's date-stamped path and checksum come from a directory listing no ecosystem parses. A documented manual bump is an acceptable third answer. An undocumented one is not: a reader who finds a bare hash and no way to move it has no way to tell a deliberate pin from an abandoned one.

When adding automation, keep the two halves honest with each other. A mage target that rewrites a pin must be run and its output committed in the same change, or the first person to run it gets a diff they did not write. A Renovate manager that cannot authenticate to its registry needs a host rule as well - see `RENOVATE_HOST_RULES` in `.github/workflows/renovate.yaml`.

## Values schemas and default values templates must stay in sync

`magefiles/templates/*/values.yaml.tmpl` and `magefiles/templates/*/values.schema.json.tmpl` are two sides of one contract, and a package whose values do not satisfy its schema fails to build. Add a value to one and describe it in the other, in the same change. `TestValuesTemplatesMatchTheirSchemas` renders every flavor's pair and checks them against each other with the validator cargoship itself uses, so a half-finished change fails there rather than on an air-gapped management node.

A third side is easy to forget: a value only reaches the chart it configures if `magefiles/templates/<distro>-distro.yaml.tmpl` maps it. A key in both the values file and the schema with no `spec.values.mappings` entry is a setting an operator can set and nothing reads - unless a templated `spec.config.files` entry reads it instead, which is the second consumer and the one a mapping-shaped search misses. Every `kubeVip.*` key is that case: none of them are mapped, and all of them are interpolated by the static pod manifest the kube-vip flavors upload.

These schemas define everything inline -- no `$ref`, `$dynamicRef` or `$recursiveRef`, including local `$defs`, which `pkg/helmvalues` rejects by name so that a package carries its whole schema. See [package values](../docs/guides/package-values.md). Nested Kubernetes types (tolerations, affinity) are therefore spelled out in place, repeated per chart.

Which makes `additionalProperties` a judgement call rather than a default, and the vSphere block is the worked example:

- **cargoship's own vocabulary is closed.** `addons.vsphere.auth`, `.csi.storageClass` and the rest set `"additionalProperties": false`, so `storagClass` fails the build instead of being silently ignored. The one exception is the `cargoship` key of the upstream example, which is left open on purpose so that a package built for a newer cargoship installs on an older one, with a misspelt key under it warned about at install and not refused at build - see [the decision record](../docs/agent/choice-etcd-snapshot-ownership.md).
- **a subtree the chart hands to Kubernetes verbatim is open.** The toleration items and the whole `affinity` tree list their properties for description and type checking but do not close the object. Closing them would reject every field upstream has added since whoever transcribed the type last looked -- `namespaceSelector`, `matchLabelKeys` -- and the API server validates them anyway. Transcribing a borrowed type is for documentation, not enforcement.
