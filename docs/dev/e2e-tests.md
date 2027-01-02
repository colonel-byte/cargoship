# Running the End-to-End Tests

The `noncluster` e2e suite drives the **built `cargoship` binary** as a subprocess, the same way a user would. It does not import the command packages, so what it proves is that the shipped binary behaves, not that the internals compile. Everything below is about that suite and is a plain `go test` invocation, which is what you want when a test fails and you need to poke at it. The `cluster` suite is the other way round -- it calls the cargoship packages directly and needs no binary at all; see [e2e-phase-tests](e2e-phase-tests.md).

## Layout

```
test/e2e/noncluster/        misc + package command groups: version, dev sha256sum, the vault and age suites, ssh, create,
                            publish, pull, sign, verify, schema, validate, import, the content store, and the Ansible module
test/e2e/cluster/           the install group: a bootloose cluster walked one phase at a time -- install, join, optionally upgrade, then reset
test/common.go              the CargoE2ETest harness (e2e.Cargoship) shared by the suites
test/container_package.go   copies a shipped example definition and strips the sysctls a container cannot apply, for the suites that build a package and install it
test/bootstrap.go           TestMain's chdir-to-repo-root, with (Bootstrap) and without (BootstrapInProcess) the binary lookup
test/registry.go            in-process OCI registry used by the publish/pull/sign/verify tests
test/kube.go                kubernetes helpers for the suites that read a cluster back
test/e2e/AGENTS.md          the fixture rule: test documents live in testdata/, not in Go string constants
```

The OpenTofu provider's own walk is not here: it moved to [`colonel-byte/terraform-provider-cargoship`](https://github.com/colonel-byte/terraform-provider-cargoship) with the provider, and consumes the harness above from this module - see [`choice-tofu-provider-removal`](../agent/choice-tofu-provider-removal.md).

The suites are separate Go packages so that a group can be selected by package path rather than by test-name filters. The `noncluster` package starts no containers and makes no network calls: it needs nothing but the binary. The `cluster` package needs Docker and takes tens of minutes, and needs no binary; everything below is about `noncluster`, and [e2e-phase-tests](e2e-phase-tests.md) covers the cluster suite and how to extend it when a phase is added.

## Prerequisites

Build the binary first. The suite looks for it at `build/cargoship_<goos>_<goarch>` and `TestMain` aborts immediately if it is missing:

```console
$ go build -mod=vendor -o "build/cargoship_$(go env GOOS)_$(go env GOARCH)" ./cmd/cargoship
```

This is enough for the tests. A build without the release linker flags leaves `cargoship version` reporting the unset placeholder values, which the tests tolerate - they assert the fields are present and non-empty, not what they contain.

The binary is **not** rebuilt by `go test`. After changing anything under `api/`, `cmd/`, `config/`, `fuzz/`, `internal/`, `pkg/`, or `types/`, rebuild it, or you will be testing the previous binary against the new expectations.

## Running

```console
$ go test -mod=vendor -count=1 ./test/e2e/noncluster/...            # the whole group, about 6 seconds
$ go test -mod=vendor -count=1 -short ./test/e2e/noncluster/...     # same, minus the real example package
$ go test -mod=vendor -count=1 -v -timeout=30m ./test/e2e/noncluster/...
```

*   `-count=1` disables the test result cache. Without it, a green run is cached and a rebuilt binary will not re-trigger it, since the binary is not one of the inputs `go test` hashes.
*   `-short` skips `TestCargoshipCreateExample`, which builds `example/rke2-multi-cni-cilium` for real and downloads the engine artifacts and images for both of the architectures that example covers. Everything else uses `testdata/minimal`, an image-free distro that builds into a 386-byte package in milliseconds.
*   `-timeout` defaults to 10 minutes, which is ample for a `-short` run and not necessarily enough for a full one on a cold cache.

### One test, or one subtest

Subtests are named as sentences, and `go test` replaces spaces with underscores in the `-run` pattern:

```console
$ go test -mod=vendor -count=1 -v -run TestCargoshipSign ./test/e2e/noncluster/...
$ go test -mod=vendor -count=1 -v -run 'TestCargoshipSign/re-signing_requires_overwrite' ./test/e2e/noncluster/...
```

`-run` takes a regular expression matched against each path element, so `-run 'TestCargoship(Publish|Pull)'` selects a couple of suites and `-run 'TestCargoshipSign/.*overwrite.*'` selects by substring when the exact name is a mouthful.

Those patterns are unanchored, which bites here because several suite names are prefixes of others: `-run TestCargoshipSign` also runs `TestCargoshipSignedRoundTrip`, and `-run TestCargoshipPull` also runs `TestCargoshipPullHTTP`. Anchor both elements to isolate exactly one subtest:

```console
$ go test -mod=vendor -count=1 -v -run '^TestCargoshipSign$/^re-signing_requires_overwrite$' ./test/e2e/noncluster/...
```

## Environment variables

*   **`CARGOSHIP_E2E_TMPDIR`** - parent directory for the temp dirs the harness creates, one per `e2e.Cargoship` call, plus the shared minimal package. Unset means the system temp directory. Point it at `build/tmp` to keep all test scratch inside the repo, which makes it easy to see what a run left behind: `CARGOSHIP_E2E_TMPDIR=$PWD/build/tmp TMPDIR=$PWD/build/tmp go test ...`.
*   **`TMPDIR`** - respected by the binary itself for anything it does not put under its own staging directory. Worth setting alongside the above for the same reason.
*   **`CARGOSHIP_E2E_BACKEND`** - what provisions the cluster suite's hosts: `bootloose` (the default) for privileged containers, `microvm` for local Rocky 10 and Rocky 9 virtual machines, `incus` for mixed-family virtual machines on an Incus daemon, or `inventory` for hosts that already exist. The VM backends are the only way the SELinux, fapolicyd and firewalld phases run as the paths they are rather than as gates that correctly do nothing; `microvm` needs KVM and runs one distribution, `incus` needs a reachable Incus daemon and carries both families. See [microvm](microvm.md) and [e2e-incus](e2e-incus.md).

*   **`INCUS_REMOTE`** - with `CARGOSHIP_E2E_BACKEND=incus`, the Incus remote to create the fleet on. Unset means the `incus` CLI's current remote, which is the local daemon only until `incus remote switch` says otherwise; see [e2e-incus](e2e-incus.md).

*   **`CARGOSHIP_E2E_BASTION_NETWORK`** - with `CARGOSHIP_E2E_BACKEND=incus`, the Incus network to put the nodes on behind a bastion, which every connection then goes through as the inventory's `ssh.bastion`. Unset means the nodes are reached directly; see [e2e-incus](e2e-incus.md#running-it-through-a-jump-host).

*   **`CARGOSHIP_E2E_STORAGE_POOL`** - with `CARGOSHIP_E2E_BACKEND=incus`, the Incus storage pool to put the root disks on, the bastion's included. Unset means the default profile's; see [e2e-incus](e2e-incus.md#choosing-the-storage-pool).

*   **`CARGOSHIP_E2E_ETCD_RESTORE`** - set to a truthy value to run `Test_ZZ9_EtcdRestore` at the end of the apply walk. It restores the snapshot the walk saved with `cargoship etcd-snapshot restore`, asserts an object made after the snapshot is gone, and on a fleet with more than one controller resets the controllers the restore left stopped and applies again to join them. It is opt-in because the restore is experimental and takes the cluster down; it skips on k0s, on the `inventory` backend, and on a K3s fleet that runs on sqlite.
*   **`CARGOSHIP_E2E_ZARF_PACKAGE`** - set to a truthy value to have the apply walk build its package as a Zarf package, as `cargoship create --zarf` does, and install from that one file. Prepare, every phase, the health check and the repeated apply then all read the distro package out of it. The other walks build ordinary archives. It combines with any backend and distro; see [zarf-package](zarf-package.md#testing).
*   **`CARGOSHIP_E2E_EMBEDDED_REGISTRY`** - turn on the engine's embedded registry mirror in the package and set `images.controllersOnly` in the inventory, so the workers get no image tarballs and have to pull through the mirror. The upstream registries are pointed at `127.0.0.1` in `/etc/hosts` on every node, so a pull that falls back to them fails. This run does not pass on RKE2 v1.37.4, because of the mirror fault described in [Image Tarballs](../guides/image-tarballs.md#uploading-images-to-controllers-only-experimental); use it to check whether a newer engine has fixed that.
*   **`CARGOSHIP_E2E_ID`** - with `CARGOSHIP_E2E_BACKEND=incus`, a name for this run, so that several can go at once from one checkout. See [Running several at once](e2e-incus.md#running-several-at-once).
*   **`CARGOSHIP_E2E_CONTAINERS`** - with `CARGOSHIP_E2E_BACKEND=incus` and `CARGOSHIP_E2E_DISTRO=rke2`, make the nodes system containers instead of virtual machines and install `example/rke2-lxc`. `mage test:endToEndClusterLXC` sets all three; see [e2e-incus](e2e-incus.md#running-it-on-containers).

*   **`CARGOSHIP_E2E_UPLOAD_LIMIT`** - a size per second such as `4MiB`, which caps what the cluster suite uploads to its fleet the way `--upload-limit` does. Set it when the run shares a link with something else. `Test_49_UploadLimit` checks the cap on a real connection and skips when this is unset.
*   **`CARGOSHIP_E2E_KEEP_HOST_LOGS`** - set to a truthy value to keep the cluster suite's per-host journal captures under `e2e-logs/<timestamp>/` after a passing run. A failed run keeps them regardless, because they are the evidence it left behind.

*   **`CARGOSHIP_E2E_VM_MEMORY`** - with `CARGOSHIP_E2E_BACKEND=microvm` or `incus`, the per-node memory in MiB. The suite brings its fleet up at the size the join walk needs rather than the size the apply walk uses, so the default of 4096 asks for 16GiB at once and the microvm bring-up refuses rather than letting the OOM killer choose which process dies. A value that is not a positive number is ignored; see [microvm](microvm.md).

*   **`CARGOSHIP_E2E_INVENTORY`** - with `CARGOSHIP_E2E_BACKEND=inventory`, the path to a `Cluster` document naming hosts that already exist. The suite provisions nothing and tears nothing down, which is how the phase assertions are run against a fleet on EC2, vSphere, Proxmox or bare metal. It changes those hosts and does not change them back; see [e2e-external-inventory](e2e-external-inventory.md).

*   **`CARGOSHIP_E2E_FROM_RELEASE`** - a release tag (`v0.49.4`), or `latest`, to install the cluster with in place of this checkout. The suite downloads that release's binary for this machine, checks it against the release's `checksums.txt`, and has it build the package and run `apply`; this checkout then syncs, joins, upgrades, removes and resets the cluster it finds. The dry-run and apply walks do not run, since they need fresh hosts. Combine it with `CARGOSHIP_E2E_UPGRADE=1` to upgrade that cluster's engine as well. It covers `k3s` and `rke2`, with any backend, and the release has to accept the example definitions as they are in this checkout.

*   **`CARGOSHIP_E2E_INSTALL_TIMEOUT`** - set to a truthy value to run `TestInstallTimeout`, which interrupts a large package install partway and then requires a second one to finish it. It brings up a Rocky and an Ubuntu container of its own on the Incus remote and needs no cluster, so run it alone: `CARGOSHIP_E2E_INSTALL_TIMEOUT=1 go test ./test/e2e/cluster/ -run TestInstallTimeout -count=1 -v`. It honours `INCUS_REMOTE` and `CARGOSHIP_E2E_STORAGE_POOL`. The second install starts at once, so it covers the wait for a `dnf` that is still running and the repair of what `apt-get` left; see [timeouts](../guides/timeouts.md).

*   **`CARGOSHIP_E2E_KEEP_REGISTRY_LOG`** - set to any non-empty value to keep the in-memory registry's request log for passing tests as well as failing ones. See "Artifacts and logs" below.
*   **`CARGOSHIP_CONFIG`** - the config file the binary loads. `TestCargoshipCreateExample` sets it (to `test/e2e/cargoship-config.yaml`), and the Ansible module suite's "reports a broken config file as a module failure" case sets it to a deliberately malformed file to check that a broken config surfaces as a module-level failure rather than a crash; every other test passes flags explicitly so that what is being tested is visible in the test.

## Seeing what the binary actually did

`e2e.Cargoship` runs the binary with `exec.PrintCfg()`, so its stdout and stderr are written through to the test process's stdout and stderr, not into `t.Log`. `go test` buffers that per package and prints it only when the package fails; add `-v` to see it as it happens.

One flag is appended to every invocation automatically: `--no-color`, so assertions are matching plain text. Each invocation also gets a fresh staging directory, passed as `DISTRO_TMP_DIR` and removed when the call returns. It is the environment variable rather than `--tmpdir` because only the commands that stage package content register that flag - passing it to `version` or `vault` fails argument parsing.

## Artifacts and logs

*   **In-memory registry log.** The registry used by the publish, pull and sign tests writes one line per HTTP request to a file under the user cache directory, `~/.cache/cargoship/e2e-logs/registry-<timestamp>.log` (`$XDG_CACHE_HOME/cargoship/e2e-logs` if that is set), named the way the CLI names its own log files in `logs/`, rather than to stderr where it would bury the test output. A passing test deletes its log; a failing one keeps it and prints the path in the failure output. Set `CARGOSHIP_E2E_KEEP_REGISTRY_LOG=1` to keep the logs of passing tests too - the path is then printed by `go test -v` for every test that started a registry. That log is usually what explains a publish or pull that failed for a non-obvious reason.
*   **Cluster run log.** Every `mage test:endToEndCluster*` target saves its output to `e2e-logs/run-<backend>.log`, or `run-<backend>-<id>.log` when `CARGOSHIP_E2E_ID` is set, and the same run as `go test -json` events to a `.jsonl` file beside it. `mage dev:e2eWatch` reads the second. Inside zellij, `.agents/skills/zellij-pane/scripts/pane.sh "e2e runs" 10 go run ./magefiles/e2ewatch` shows it in a small pane in the bottom right corner. The next run of the same name in the same worktree replaces both once this one has ended, so copy a log that is still needed. While this one is going, a second one of that name refuses to start. The text comes from `go test -json`, so a step's `--- PASS` line appears as soon as it ends and is not indented under its parent.
*   **Example packages.** `TestCargoshipCreateExample` writes where `test/e2e/cargoship-config.yaml` points it, `test/e2e/`. Those `.tar.zst` files are gitignored, and they are large - delete them when done.
*   **Per-call temp dirs** are removed when each `e2e.Cargoship` call returns, including on failure, so nothing the binary wrote under `DISTRO_TMP_DIR` survives for inspection. To keep it, reproduce the command by hand as described below.

## Debugging a failure

The most useful property of this suite is that every test is a CLI invocation. When one fails, take the command from the test output and run it yourself against the same binary:

```console
$ ./build/cargoship_linux_amd64 sign path/to/package.tar.zst --signing-key cosign.key --verify=always -k cosign.pub --log-level debug
```

Now nothing is cleaned up, `--log-level debug` is available, and you can iterate without recompiling anything.

A few things that have cost time before:

*   **`--verify` needs its value attached.** It is declared with a cobra `NoOptDefVal`, so `--verify always` parses `always` as a positional argument and fails with `accepts 1 arg(s), received 2`. Use `--verify=always`.
*   **A stale binary** produces failures that make no sense against the source you are reading. Rebuild, then rerun with `-count=1`.
*   **Signing keys are generated per test**, so two calls to the keypair helper deliberately produce unrelated keys. A "verification failed" in a test that expects success usually means the wrong pair was threaded through.

To step through the harness itself (not the binary, which is a separate process), delve works on the test package as usual:

```console
$ dlv test ./test/e2e/noncluster -- -test.run 'TestCargoshipPull' -test.v
```
