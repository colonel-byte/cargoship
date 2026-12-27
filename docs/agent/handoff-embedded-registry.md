# Handoff: embedded registry (`images.controllersOnly`)

Written 2026-12-26. State of the work, what is proven, and what is left. Re-check the pull requests and the upstream issues before acting on it, and delete this page once the work is done.

## Where things stand

`.spec.config.images.controllersOnly` uploads image tarballs to controllers only. Workers pull through the engine's embedded registry mirror (Spegel). It is off by default and documented as experimental, because the mirror does not reliably serve the images.

The feature, its e2e switch and the experimental docs are draft #1386, on `feature/embedded-registry` against `main`. The e2e harness it uses is already on `main`: #1462 added `CARGOSHIP_E2E_ID`, and #1463 added the container run, bastions on isolated networks and the readiness timing fixes.

## Left to do before merging as experimental

Both items are proposals the maintainer had not approved when this was written.

### 1. Test the recovery advice

`docs/guides/image-tarballs.md` tells an operator with stuck workers to set `controllersOnly` back to `false` and apply again. Nobody has tried it. It is the only way out for someone who hits the fault, so it matters most.

1. Get a stuck cluster, on an Incus host set up as in [the Incus backend page](../dev/e2e-incus.md): `CARGOSHIP_E2E_ID=embedded CARGOSHIP_E2E_EMBEDDED_REGISTRY=1 CARGOSHIP_E2E_KEEP_CLUSTER=1 mage test:endToEndClusterLXC`. Both earlier runs got stuck, at `apply/Test_ZZ1_ClusterHealthy`.
2. Confirm that the workers are `NotReady` and hold no image tarballs.
3. Set `controllersOnly: false` in the cluster document the run generated, leave the package as it is, and run `cargoship apply` with both.
4. Pass means `apply` finishes, the workers have the tarballs, and all nodes reach `Ready` and stay there. One `Ready` check is not enough (see Traps).
5. Take the fleet down: `mage dev:incusDown -fleet=cargoship-e2e-embedded`.

Open question: whether `apply` gets past the `NotReady` workers, and whether the engine imports the new tarballs without a restart. If not, fix it or change the guide.

### 2. Make the mirror entries opt-in

`DesiredFiles` (`types/distrocfg/rancher_common.go`) adds bare `mirrors:` entries to `registries.yaml` whenever the package sets `embedded-registry: true`, even with `controllersOnly` off. So an existing cluster with such a package would start using the unreliable mirror. It would probably also get an engine restart on its next apply; that is inferred from the config sync, not tested. No shipped example sets it to true.

Proposed: add the entries only when `controllersOnly` is on. `DesiredFiles` receives `cluster.RuntimeMeta`, which does not carry that key, so it has to be passed in where `RuntimeMeta.Registries` is filled: `pkg/phase/60_configure_engine.go:69` and `pkg/phase/70_engine_config_sync_common.go:193`. There are two `DesiredFiles` calls in `pkg/phase/70_engine_config_sync_common.go` as well as those in `types/distrocfg`. Update `TestDesiredFilesEmbeddedRegistryMirrors`, add the off case, and correct the guide and the #1386 description, which both describe the current behaviour.

## Left to do before dropping "experimental"

- Upstream has to fix Spegel, and k3s/RKE2 has to ship it.
- `CARGOSHIP_E2E_EMBEDDED_REGISTRY=1` has to pass, ideally with three controllers too. Only one has been tried.

A new Spegel report with our measurements would help. Draft it for the maintainer to file; do not open it unprompted.

## The fault

Two container runs with the mirror on, on RKE2 v1.37.4 (Spegel v0.8.3), one controller and upstream registries blocked in `/etc/hosts`. Both failed at `Test_ZZ1_ClusterHealthy` after its 5-minute wait. In the one kept up, workers were still `NotReady` after about 15 minutes.

- Worked: workers received no tarballs, and pulled `rke2-runtime`, kubernetes, cni-plugins and pause images through the mirror.
- Failed: `hardened-calico` (14 parts), which the controller held in full.
- Sequential requests to the controller for the parts returned 200 in about 7 ms, so the content is there.
- About 17 of 65 parallel blob requests failed in a probe through the mirror.

The errors come from `raceFetch` in Spegel's `pkg/registry/registry.go`. The wait for a peer is `max(HighestPercentileDuration()*2, 100ms)`, and the hedger's seed is 50 ms, so it starts at 100 ms:

- `waited too long for inflight dials to complete`: that 100 ms wait ran out.
- `waited too long for new peer with no inflight fetches`: no peer was left to try, after about 5 s.

That matches spegel#1469, which also says the wait cannot grow until a fetch succeeds. That it is the whole cause here is a strong inference, not proven: nobody has run a patched Spegel.

### What the journal shows

On a worker, look for `rke2/spegel` in the `rke2-agent` journal. This is one of 12 such lines across two workers:

```
level=error msg="request to peer failed" [ref sha256:46d67d44... path /v2/rancher/hardened-calico/manifests/sha256:46d67d44...]= error="expected one of the following statuses [200 OK, 206 Partial Content], but received 404 Not Found: {\"errors\":[{\"code\":\"MANIFEST_UNKNOWN\",\"message\":\"could not get manifest sha256:46d67d44...\"}]}" logger=rke2/spegel
```

To see it by hand, run this as root on a worker, with the digest of a part of `hardened-calico`. Request every part at once and repeat: it is the parallel requests that fail.

```sh
curl -sk --cert /var/lib/rancher/rke2/agent/client-rke2-controller.crt --key /var/lib/rancher/rke2/agent/client-rke2-controller.key \
  "https://127.0.0.1:9345/v2/rancher/hardened-calico/blobs/sha256:<digest>?ns=docker.io" -o /dev/null -w '%{http_code} %{time_total}\n'
```

### Upstream, checked 2026-12-26

| What                                                      | State                                                                                |
| --------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| spegel#1469                                               | Same mechanism. Closed over the issue template, not fixed, though it reads COMPLETED |
| spegel#1643                                               | Open. Related: peer records with no addresses                                        |
| k3s#15185                                                 | Same symptom. Closed 2026-12-21, pointing to Spegel (#1643); not fixed in k3s        |
| k3s#15029                                                 | Open. Nodes lose peers after boot                                                    |
| Spegel `main`                                             | Still has the 50 ms seed and 100 ms floor, so no unreleased fix for this             |
| k3s `main`, `release-1.38`, `v1.38.0-rc3`, `release-1.37` | All on Spegel v0.8.3, so moving to 1.38 does not help                                |

## e2e results

| Run                                             | Result                                   |
| ----------------------------------------------- | ---------------------------------------- |
| Containers, no knobs                            | Passed                                   |
| Containers, bastion on an isolated OVN network  | Passed when run alone                    |
| Containers, bastion on `incusbr0`               | Passed, on the tree before the split     |
| k3s VMs, same isolated network                  | Dry-run walk passed; later walks not run |
| Containers, `CARGOSHIP_E2E_EMBEDDED_REGISTRY=1` | **Failed twice**, as above               |

Container runs skip SELinux, kernel modules, reboots and the upgrade walk. The isolated run also skips the two steps that need the Kubernetes API from the machine running the suite.

## Traps

- **Run one full container install at a time on slow shared storage.** Two at once on Ceph-backed disks made etcd lose its leader.
- **A stopped node reads `Ready` for about 50 s**, until its lease runs out. Use `requireNodesSettle` or `NodeReady.Passes`.
- **Start two `mage` commands a few seconds apart**, or they overwrite each other's scratch file.
- **`prek` can fail on `build/tmp/go-build...`** while an e2e run is active. Run it when none is.
- **`TestCargoshipSchema` fails on a stale binary.** Run `mage build:binary` first.
