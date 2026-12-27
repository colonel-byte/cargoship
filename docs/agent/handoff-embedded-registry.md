# Handoff: embedded registry (`images.controllersOnly`)

Written 2026-12-26, updated 2026-12-27. State of the work, what is proven, and what is left. Re-check the pull requests and the upstream issues before acting on it, and delete this page once the work is done.

## Where things stand

`.spec.config.images.controllersOnly` uploads image tarballs to controllers only. Workers pull through the engine's embedded registry mirror (Spegel). It is off by default and documented as experimental, because the mirror does not reliably serve the images.

The feature, its e2e switch and the experimental docs are draft #1386, on `feature/embedded-registry` against `main`. The e2e harness it uses is already on `main`: #1462 added `CARGOSHIP_E2E_ID`, and #1463 added the container run, bastions on isolated networks and the readiness timing fixes.

## Done on 2026-12-27

### The recovery advice works

`docs/guides/image-tarballs.md` tells an operator with stuck workers to set `controllersOnly` back to `false` and apply again. Tried once, on containers with RKE2 v1.37.4 and one controller:

- **Before:** the controller was `Ready`. Both workers were `NotReady` with no image tarballs, their canal pods were in `ImagePullBackOff`, and their journals held failed mirror requests for `hardened-calico`.
- **The apply** exited 0 in 9m43s. It got past the `NotReady` workers, uploaded 18 tarballs to each, removed `registries.yaml` and restarted the engine on every node, which is when the engine imports the tarballs.
- **After:** the canal pods started within seconds of the import, and all three nodes stayed `Ready` for the 3 minutes they were watched.

The controller's engine failed its first start during that apply and came up on the retry. The cause was not looked into.

To repeat it, on an Incus host set up as in [the Incus backend page](../dev/e2e-incus.md), run `CARGOSHIP_E2E_ID=embedded CARGOSHIP_E2E_EMBEDDED_REGISTRY=1 CARGOSHIP_E2E_KEEP_CLUSTER=1 mage test:endToEndClusterLXC`. Check the state above before applying: a run can also fail because etcd lost its leader, or leave the workers healthy, and neither tests the advice. Take the fleet down with `mage dev:incusDown -fleet=cargoship-e2e-embedded`.

### The mirror entries are opt-in

`DesiredFiles` (`types/distrocfg/rancher_common.go`) adds `mirrors:` entries only when `controllersOnly` is on, which it reads from `RuntimeMeta.ImagesControllersOnly`. A package with `embedded-registry: true` alone no longer changes `registries.yaml`.

## Left to check

- `Test_ZZ1a_WorkersPullThroughTheMirror` read the hosts after their connections were closed, so it could not pass. It now reconnects, but no run has reached it since.
- The config sync suite has not been run with the mirror entries opt-in.

## Left to do before dropping "experimental"

- Upstream has to fix Spegel, and k3s/RKE2 has to ship it.
- `CARGOSHIP_E2E_EMBEDDED_REGISTRY=1` has to pass, ideally with three controllers too. Only one has been tried.

A new Spegel report with our measurements would help. Draft it for the maintainer to file; do not open it unprompted.

## The fault

Container runs with the mirror on, on RKE2 v1.37.4 (Spegel v0.8.3), one controller and upstream registries blocked in `/etc/hosts`. It is intermittent: of the six runs that reached `Test_ZZ1_ClusterHealthy`, five failed after its 5-minute wait and one had every node `Ready` in about 3 minutes. One of the five logged no failed mirror requests, and its cause is unknown. In the first one kept up, workers were still `NotReady` after about 15 minutes.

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
| Containers, `CARGOSHIP_E2E_EMBEDDED_REGISTRY=1` | **Never passed**, as above               |

Container runs skip SELinux, kernel modules, reboots and the upgrade walk. The isolated run also skips the two steps that need the Kubernetes API from the machine running the suite.

## Traps

- **Run one full container install at a time on slow shared storage.** Two at once on Ceph-backed disks made etcd lose its leader. It has also happened with one install running beside an idle fleet.
- **A stopped node reads `Ready` for about 50 s**, until its lease runs out. Use `requireNodesSettle` or `NodeReady.Passes`.
- **Start two `mage` commands a few seconds apart**, or they overwrite each other's scratch file.
- **`prek` can fail on `build/tmp/go-build...`** while an e2e run is active. Run it when none is.
- **`TestCargoshipSchema` fails on a stale binary.** Run `mage build:binary` first.
