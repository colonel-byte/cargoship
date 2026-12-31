# Working in `example/`

Almost everything under `example/` is generated. Regenerate it with mage; do not hand-edit it. See [docs/dev/mage.md](../docs/dev/mage.md) for the full target reference.

## Generated versus hand-written

| Path                                                                                                     | Owner                                                                                                                                                                                                                  |
| :------------------------------------------------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `example/<distro>-<flavor>/<minor>/<version>/distro.yaml`                                                | `Generate.Examples` / `Generate.ExampleLine`, from `magefiles/templates/<distro>-distro.yaml.tmpl`                                                                                                                     |
| `example/<distro>-<flavor>/<minor>/<version>/values.yaml`, `values.schema.json`                          | the same targets, from `magefiles/templates/<distro>/*.tmpl`                                                                                                                                                           |
| `example/<distro>-<flavor>/<minor>/<version>/hauler-files-<arch>.yaml`, `hauler-images-<component>.yaml` | `Generate.Examples`, from `magefiles/templates/<distro>/hauler-*.yaml.tmpl`, once per architecture for the files manifests and once per image group for the images manifests, for a flavor that sets `haulerManifests` |
| `example/<distro>-<flavor>/<minor>/<version>/zarf-<arch>.yaml`                                           | `Generate.Examples`, from `magefiles/templates/<distro>/zarf-*.yaml.tmpl`, once per architecture, for a flavor that sets `zarfPackages`                                                                                |
| `example/shasums.json`                                                                                   | the same targets - a cache of the digests of the files the examples install                                                                                                                                            |
| `example/assets.json`                                                                                    | the same targets - a cache of the image manifest each release publishes (URL -> image list)                                                                                                                            |
| `example/upstream-<cni>/<minor>/<version>/distro.yaml`                                                   | `Generate.Examples`, from `magefiles/templates/upstream-distro.yaml.tmpl`, once per CNI flavor                                                                                                                         |
| `example/upstream-<cni>/<minor>/<version>/values.yaml`, `values.schema.json`                             | the same target, from `magefiles/templates/upstream/*.tmpl`                                                                                                                                                            |
| `example/upstream-cilium/cni/cilium-<chart>.yaml`                                                        | the same target, rendered with `helm template` and shared by every version of that flavor                                                                                                                              |

Three directories are hand-written in full and own no row above, because no target writes into them: `example/k3s/core`, the files every k3s version installs, `example/kube-vip`, the static pod the kube-vip flavors of both distros share, and `example/etcd-snapshot`, the timer, service and script every upstream flavor stages for scheduled etcd snapshots. All three sit beside the flavor directories and are referenced from a rendered `distro.yaml` by relative path, so moving either one changes a `../` count in a template - see the quirk in the root [`AGENTS.md`](../AGENTS.md).

To change a generated example, edit its template in `magefiles/templates/` and re-run `mage generate:examples`, which re-renders every example directory already on disk. An edit made directly to a rendered file is lost on the next run.

Every path in that table is also marked `linguist-generated` in [`.gitattributes`](../.gitattributes), so a target that starts writing a new file needs a pattern there as well. See the "Keeping `.gitattributes` in sync with the generators" section of the root [`AGENTS.md`](../AGENTS.md).

## What lands here goes in a pull request of its own

**A change under `example/` does not share a pull request with the code change that prompted it.** Where both are needed they are two layers of a stacked PR: the generator, template, or package-format change first, then the rendered output on top of it. A render that is only a re-render - a bumped pin, a backfilled release line, a refreshed cached asset - is a pull request on its own, since there is no code to review alongside it.

The reason is what a reviewer can see. One new flavor is twenty-odd directories and several thousand lines of rendered YAML, and `mage generate:examples` re-renders every directory already on disk, so a template edit of twenty lines arrives inside a diff nobody reads to the end. `linguist-generated` collapses the files and does nothing for the review: what needs checking is the template and the generator, and that is exactly what gets buried.

Two practical notes:

- **Check the split before pushing.** `git show --stat <lower branch> -- example/` should print nothing. Running `mage generate:examples` with the wrong branch checked out is the easy way to get this wrong, and once a reviewer is reading, the fix is a rebase of every layer above.
- **A test fixture is not an example.** Fixtures live under `test/`, and this rule does not reach them.

The root [`AGENTS.md`](../AGENTS.md#generated-examples-go-in-a-pull-request-of-their-own) carries the same rule beside the stacked-branch naming, which is where the layer numbering is described.

## Adding a release line

`Generate.ExampleLine` backfills a whole minor line: it lists every non-RC tag of that distro on that line and renders each one, into every flavor directory of that distro that covers the line. The leading `v` is optional.

```sh
mage generate:exampleLine k3s v1.35
mage generate:exampleLine k3s v1.36
mage generate:exampleLine rke2 v1.37
```

Once a line is on disk, `mage generate:examples` keeps it current - it renders every pinned tag plus every example directory that already exists.

## The release floor

Examples are rendered for the newest minor line and the two before it, and no further back. The floor is `exampleMinorFloor` in [`magefiles/pkg/gen/examples/tags.go`](../magefiles/pkg/gen/examples/tags.go), it is shared by every distro, and it applies to pinned tags and to directories already on disk alike - so a line that has aged out stops being re-rendered even though its examples are still committed.

Backfilling a line below the floor fails rather than rendering nothing, and raising the floor is two edits: the constant, and a `git rm` of the lines that fall below it. A render never deletes a line itself. See [`docs/agent/choice-example-release-floor.md`](../docs/agent/choice-example-release-floor.md) for why the window is N-2 and why removal is by hand.

A flavor that names minor lines is rendered only for the lines it names, so asking for a line it does not cover renders the other flavors alone. That covers the multi-architecture flavors - `example/rke2-multi-cni-canal`, `example/rke2-multi-cni-cilium`, `example/k3s-multi` - which are gated to the lines in `exampleMultiMinors` in [`magefiles/pkg/gen/examples/distros.go`](../magefiles/pkg/gen/examples/distros.go). Add a new line there before rendering it, or those flavors stay empty for it:

```go
exampleMultiMinors = []string{"v1_35", "v1_36", "v1_37"}
```

The list is shared by both distros, so adding a line covers the rke2 and the k3s multi-architecture flavors together. Each line added costs the shasum cache another set of arm64 artifacts, which is why the list holds the current lines rather than every line the distros render.

## The kube-vip flavors

`example/rke2-kube-vip` and `example/k3s-kube-vip` carry a kube-vip static pod that holds the cluster's control-plane VIP on whichever controller wins its lease. The pin, the paths, and why each is what it is live in [`magefiles/pkg/gen/examples/kubevip.go`](../magefiles/pkg/gen/examples/kubevip.go); three things about the arrangement are worth knowing before changing it:

- **It is a flavor rather than a value on the existing ones.** `spec.config.imageConfig.images` has no per-value gate - only a chart entry's `enabled` key gates images, and the static pod is not a chart (the Service load balancer below is, and gates its images that way) - so adding kube-vip to `example/k3s-flannel` would upload its image to every host of every cluster that installs one. The flavor is how the image is carried only by a package that wants it, while `kubeVip.enabled` still decides whether the pod runs.
- **One manifest serves both distros.** k3s and rke2 read static pods from the same path under their data directories, so `example/kube-vip/kube-vip.yaml` is shared, hand-written, and rendered at install time rather than at build time. The two things that differ - the data directory and the admin kubeconfig - reach it as values, from `exampleDistroSpec.kubeVip`.
- **The VIP address is not a value.** It comes from the inventory's `spec.config.loadbalancer` through `.Cluster.LoadBalancer`, which is the same address joining controllers are given. See [package values](../docs/guides/package-values.md#cluster-what-the-inventory-already-knows).

`TestKubeVipManifestRenders` and `TestKubeVipValuesCoverTheManifest` are what stand in for a render: the manifest is not generated, so nothing else parses it, and a missing quote in it is a static pod a kubelet rejects on an air-gapped controller.

## The chart flavors

Three flavors carry a Helm chart and have the cluster install it through k3s's helm controller, which is what `.spec.config.charts` does - see [charts](../docs/guides/charts.md). They differ in where the chart comes from, which is the part that differs in practice and takes a different path through the build.

| Flavor                   | Chart                           | Comes from                                      | Pinned by                                |
| :----------------------- | :------------------------------ | :---------------------------------------------- | :--------------------------------------- |
| `example/k3s-chart-http` | `metrics-server`                | its GitHub release asset                        | a shasum in `example/shasums.json`       |
| `example/k3s-chart-oci`  | `prometheus-node-exporter`      | `oci://ghcr.io/prometheus-community/charts/...` | the manifest digest its tag resolved to  |
| `example/k3s-service-lb` | `kube-vip` + its cloud provider | their GitHub release assets                     | a shasum each, in `example/shasums.json` |

The pins and the reasoning live in [`magefiles/pkg/gen/examples/charts.go`](../magefiles/pkg/gen/examples/charts.go). Six things to know before changing them:

- **No flavor carries a chart tarball committed here, and that is the point.** `.spec.config.charts` accepts a local path, and it is the first form the guide documents - but a `.tgz` in a source tree is bytes nobody reviews in a format no reviewer can diff, which is the shape the xz-utils backdoor took. Every example chart is fetched and pinned by a digest a reader can check against upstream. Do not add a committed archive to make a third flavor; `.gitignore` still ignores `*.tgz` and that is deliberate.
- **k3s only, for all three.** The writer is `RancherCommon`'s, so rke2 installs these identically, and a twin flavor per distro would render twenty more directories apiece to demonstrate the same mechanism.
- **`example/k3s-service-lb` carries two charts, and has to.** kube-vip in service mode answers ARP for Service addresses; the `kube-vip-cloud-provider` chart is what decides them, from a pool its own chart renders into a ConfigMap. One without the other installs a controller that advertises nothing and leaves every Service `Pending`. It is also the only flavor exercising a chart list rather than a single entry - `exampleVersion.Charts`, and the `range` in the distro template.
- **It is the counterpart to the kube-vip flavors above, not a replacement.** Those hold the *control-plane* VIP with a static pod, which a chart cannot do on a fresh install: cargoship delivers a chart as a `HelmChart` the helm controller acts on, and that needs the API server the VIP is how the other controllers reach. [charts](../docs/guides/charts.md) has the worked comparison, including the control-plane-via-chart form for a cluster that is already up.
- **All three render for the newest line only** (`exampleChartMinors`). Where a chart comes from has nothing to do with the Kubernetes version: the section and the resource cargoship writes are the same on every line.
- **The OCI flavor's entry carries no shasum, on purpose.** Its source names a digest, which is the guarantee a shasum would be; cargoship refuses an `oci://` tag that carries neither. `TestRenderedChartExampleDecodes` runs every rendered definition through the decoder, where that validation lives, and asserts every chart is pinned one way or the other.

Each flavor's values file exposes only what its own charts read beside `chart.enabled`, because what a cluster can configure is the charts' vocabulary rather than cargoship's - `chart.insecureKubeletTLS`, `chart.tolerateControlPlane`, `chart.addressPool` and `chart.interface`. The values templates branch on `.ChartKind` for that.

## The upstream CNI flavors

Upstream ships no CNI, and a cluster without one comes up with every pod stuck at `ContainerCreating`. So each upstream example carries one: `example/upstream-cilium`, `example/upstream-canal` and `example/upstream-flannel`, declared in `upstreamCNIFlavors` in [`magefiles/pkg/gen/examples/upstream_cni.go`](../magefiles/pkg/gen/examples/upstream_cni.go). The manifest goes to the controllers as a `files` entry and is named in `spec.config.manifests`, which cargoship kubectl-applies from the leader once `kubeadm init` has formed the cluster.

Three things about a flavor follow from the CNI rather than from the release, and are pinned beside it:

- **The manifest.** flannel and canal publish one, so the flavor pins its URL and cargoship verifies the download against `example/shasums.json`. Cilium publishes only a Helm chart, so its manifest is rendered with `helm template` into `example/upstream-cilium/cni/cilium-<chart>.yaml` and shared by every version of the flavor, referenced as `../../cni/…`.
- **The pod CIDR.** flannel and canal hardcode `10.244.0.0/16` in the manifest they publish, so the flavor writes the same value to `spec.config.engine.config.networking.podSubnet`. Disagreeing is not an error either side reports: the cluster forms and pod traffic silently does not route.
- **The images.** Read out of the manifest the flavor applies, not listed by hand, so a CNI that adds a sidecar does not leave a package missing an image on an air-gapped host.

`helm` is needed only to move the pinned chart version: the render is skipped while the file exists, so `mage generate:examples` on a committed tree never calls it, and neither does `refresh-examples.yaml`. A chart that generates a keypair while templating is refused rather than committed - cilium's default `hubble.tls.auto.method` does exactly that, which is why the render sets it to `cronJob` and lets cilium's own certgen job mint the certificates in the cluster.

The CNI is also what sets the release floor above: a CNI release supports a handful of Kubernetes minors and says which.

## Order of operations

Rendering a values schema needs that distro/minor's packaged-component vocabulary, which `Generate.EngineConfig` extracts from engine source under `thirdparty-src/`. A minor line whose source was never pulled fails to render rather than writing an empty enumeration. After any pin change, run:

```sh
mage generate:updatePins        # or: mage generate:latestTag <distro> <vMAJOR.MINOR>
mage generate:engineConfig
mage generate:examples
```

Adding an rke2 minor line means adding the matching k3s minor line too, because rke2's config is composed against k3s's flags at the same version.

## Network and caching

Both example targets touch the network, for anything no cache answers. Two caches are committed, and they split by what they hold rather than by who fetched it:

- **`example/assets.json`** holds the image manifest each release publishes - `k3s-images.txt`, `rke2-images-core.linux-amd64.txt` and the per-CNI lists - as a URL to image list map.
- **`example/shasums.json`** holds every digest, however it was arrived at: downloaded and hashed for an RPM or a tarball, or read straight out of a release's own `sha256sum-<arch>.txt` for the k3s binary. The checksum assets themselves are not cached, because the one digest a run wants out of each is in this file already.

A third cache under `<zarf_cache>/examples/` is not committed. It holds what neither of the above covers - the pinned CNI manifests, and the backfill `ExampleLine` does, which would grow a committed file without bound.

So re-rendering a version already on disk fetches nothing, and a fresh clone renders every example offline. Set `CARGOSHIP_EXAMPLES_NO_CACHE=1` to refetch a run's assets - needed when Rancher re-cuts a release's assets in place, since the URL does not change when it does. It turns off the committed caches as well as the on-disk one, which is the point.

Commit `example/shasums.json` and `example/assets.json` with the examples that produced them. Delete an entry to force that file to be fetched or hashed again.

Run `mage generate:verifyAssets` to find out whether a committed image manifest still matches upstream. It reads no cache, so it costs one request per manifest; it reports and exits non-zero rather than rewriting, and `CARGOSHIP_EXAMPLES_NO_CACHE=1 mage generate:examples` is what applies the fix.

## Retired builds

Rancher removes an `rke2rN`'s RPMs once the next revision supersedes it, while the git tag and image manifests stay up. The targets probe each build before rendering it, skip the ones that can no longer be installed, and delete any example already on disk for one, along with its minor line directory if that empties it. A skipped build is not remembered: if upstream republishes it, the next run renders it again.

## Published example packages and version consistency

Example definitions are published to GHCR under `ghcr.io/colonel-byte/cargoship-examples/<package>`. Because example templates and generators evolve across commits and releases to expose new features, settings, and manifests for the same upstream engine version, published packages under the regular `<version>` tag may shift over time as new versions of Cargoship re-render and re-publish them.

To guarantee a consistent package image:
- Pull using the immutable, precise tag: `<version>-publish-example-<short git commit>` (e.g. `v1.36.4+k3s1-publish-example-35c2a83`), which pins the exact commit the package was generated and published from.
- Or build the example package locally from source using `cargoship create <example dir>`.

## Content-collection manifests, and why the two formats differ in shape

A flavor can ask for either or both of the two formats `cargoship create --content-store` reads back, and they are gated separately - `haulerManifests` and `zarfPackages` in [`magefiles/pkg/gen/examples/distros.go`](../magefiles/pkg/gen/examples/distros.go). No flavor currently sets both: `example/rke2-multi-cni-cilium` renders the hauler manifests and `example/rke2-cilium-vsphere` the zarf definitions, so each format is exercised on its own and neither generator can come to depend on the other being on.

The shapes are not parallel, and the reason is the tool rather than taste:

- **Hauler splits as far as is useful**, because `hauler store sync` merges any number of manifests into one store: one architecture's files, one chart's images, the release's own images. An operator collects the subset they want.
- **A zarf definition does not split past the architecture.** Each one builds a separate package, and `--content-store` takes one path, so images and files split across two definitions would build two packages only one of which a build could be pointed at.

That is also why the zarf definitions are rendered for `example/rke2-cilium-vsphere` rather than for a multi-architecture flavor. A zarf package carries a single `metadata.architecture`, so a flavor targeting two architectures needs two packages and cannot be satisfied from one `--content-store`; vSphere is the one flavor that structurally cannot want a second architecture, because rke2 publishes an arm64 twin of every image list it ships except that one. See [content-store](../docs/guides/content-store.md#a-zarf-package-covers-one-architecture).
