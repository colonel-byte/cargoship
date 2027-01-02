# The end-to-end suites, and what each backend actually covers

`test/e2e/noncluster` needs nothing but a built binary. `test/e2e/cluster` needs hosts, and where those hosts come from is chosen by `CARGOSHIP_E2E_BACKEND`. That choice decides which assertions can run at all, so it decides what a green run means. [`e2e-tests.md`](../docs/dev/e2e-tests.md) is the operator-facing reference; this file is about reading the results.

Fixtures are covered separately, in [`e2e/AGENTS.md`](e2e/AGENTS.md).

## The four backends

| Backend               | What provides the hosts                                 | Target                                      |
| --------------------- | ------------------------------------------------------- | ------------------------------------------- |
| `bootloose` (default) | privileged containers, several OS families              | `mage test:endToEndCluster`                 |
| `microvm`             | Rocky 10 and Rocky 9 qemu VMs here, one distribution    | `mage test:endToEndClusterVM`               |
| `incus`               | mixed-family VMs on an Incus daemon, local or remote    | `mage test:endToEndClusterIncus`            |
| `inventory`           | hosts that already exist, named by a `Cluster` document | `mage test:endToEndClusterInventory <path>` |

`provision` in `backend_support_test.go` is the only place they differ. Everything downstream of the inventory it returns is identical, which is the point: a phase assertion cannot tell which backend it is running against, and should not.

## What each one cannot cover

**Containers report no SELinux, run no fapolicyd, and have no firewall of their own.** `21_prepare_selinux`, `22_prepare_fapolicyd` and the firewalld backend therefore do nothing there, correctly, and the one branch able to stop an apply is the branch never run. That is the whole reason the VM backend exists - see [`choice-microvm-backend.md`](../docs/agent/choice-microvm-backend.md).

**The VM backend cannot reach the cluster API from the host.** The fleet's nodes sit on a private segment and only the leader's forwarded ports reach the machine, so `requireClusterAPI` skips every step that talks to Kubernetes: `80_KubeConfig`, `ZZ1_ClusterHealthy`. A VM run proves the phases did their work over SSH; it proves nothing about what the API server then thought. Those paths need a reachable cluster - a `k3d` cluster is enough to exercise a client change on its own.

**The VM backend runs one distribution.** Every family-routed branch that a mixed container fleet exercises - which phase claims which host, the `dnf` and `apt` splits - collapses to one answer. The two backends are additive, not alternatives. What it does vary is the release: the suite's fleet is a Rocky 10 controller, a Rocky 10 worker and a Rocky 9 worker, with the join walk adding a second Rocky 10 worker, so a per-release SELinux module is selected and loaded on two Enterprise Linux majors. Enterprise Linux 8 has no guest - it is near the end of its life - so an `el8` entry is covered by the selection unit tests and by nothing that installs it.

**The incus backend covers both of those gaps at once** - real VMs with SELinux enforcing, and both OS families. The default k3s walk completes on it. rke2 reaches the Ubuntu worker as a tarball rather than as RPMs, so phase 59 claims that node and phase 57 the Rocky ones. What it cannot cover is anything about *this* machine's reachability when the daemon is remote - SSH and the cluster API both need a route to the fleet's addresses, and `reachesClusterAPI` probes rather than assumes. It also runs no upload-only musl node, so the BIN upload path keeps its coverage from the container fleets. `CARGOSHIP_E2E_CONTROLLERS_ONLY=1` swaps the fleet for three Rocky controllers, the only one here with an etcd quorum, and with it the removal walk removes a controller - the first one on `rke2` and `k3s`, the last on `upstream` and `k0s`; that fleet has no Ubuntu node and no join walk, so it is an addition to the default one. `CARGOSHIP_E2E_BASTION_NETWORK` puts either fleet behind a jump host, which is the only run that connects through `ssh.bastion`, and trades away the steps that need the cluster API. See [e2e-incus.md](../docs/dev/e2e-incus.md).

**The external backend provisions nothing**, so the join walk is skipped. It also changes somebody's real hosts and does not change them back.

**The incus backend also runs containers**, with `mage test:endToEndClusterLXC` (`CARGOSHIP_E2E_CONTAINERS=1`), and that run is worth no more than a container run: no SELinux, fapolicyd, firewall, RPM install, reboot or upgrade. Reach for it when a change is about what the engine or the cluster does and not about the host under it - it is the quickest way to a whole rke2 cluster of both OS families whose API this machine can reach. Reach for the VMs when the change touches a phase numbered in the 20s, the RPM path, or anything that restarts a host.

## Which distro the walks install

`CARGOSHIP_E2E_DISTRO` picks it: `k3s` (the suite default), `rke2` (what `mage test:endToEndClusterVM` sets), `upstream` or `k0s`. It is read by two maps that have to stay in step - `exampleDefinitions` in `cluster_lifecycle_test.go` for the package the walks install, and `exampleUpgradeDefinitions` in `upgrade_suite_test.go` for the one the upgrade walk moves to. The `rke2-lxc` entry is the exception: `CARGOSHIP_E2E_CONTAINERS` picks it, it is not a distro ID, and it has no upgrade. Both are plain maps keyed by the same string, so a distro missing from either resolves to an empty path and the walk fails trying to package `""` rather than saying what is unset.

**`upstream` and `k0s` are walked on the incus fleet**, where every walk completes on both Rocky and Ubuntu nodes. No CI job runs them, for the reason in [choice-e2e-stage-split.md](../docs/agent/choice-e2e-stage-split.md), so walk them by hand after a change to `types/distrocfg/upstream*.go` or `types/distrocfg/k0s*.go`.

**The upgrade walk is opt-in**, behind `CARGOSHIP_E2E_UPGRADE=1`, and combines with any backend: `CARGOSHIP_E2E_UPGRADE=1 mage test:endToEndClusterIncus`. It completes on the incus fleet for `k3s`, `rke2`, `upstream` and `k0s`, moving a Rocky controller, two Rocky workers and an Ubuntu worker from 1.36 to 1.37, so a failure in it there is a regression rather than a known gap. It has not been walked to the end on the other backends. [#850](https://github.com/colonel-byte/cargoship/issues/850) (the manifest keeping the previous engine's RPMs after an install consumes them) and [#865](https://github.com/colonel-byte/cargoship/issues/865) (phase 66 draining a node by a name the cluster does not have) were both found by it and are fixed.

**The apply walk can install from a Zarf package**, with `CARGOSHIP_E2E_ZARF_PACKAGE=1`, on any backend. Its package is then written the way `cargoship create --zarf` writes one, and every step of that walk loads it. It proves no more about the hosts than the same walk without it: what it adds is that the package the phases were handed came out of the Zarf wrapping whole. The join, upgrade, removal and config-sync walks build ordinary archives either way.

**The install can come from a published release instead**, with `CARGOSHIP_E2E_FROM_RELEASE=latest` or a tag. It replaces the dry-run, apply and config-sync walks with one `release` walk, whose install is a downloaded binary and whose other steps are the config sync's own. Reach for it when a change alters something cargoship reads back off a node, which a cluster installed by the same checkout cannot test.

Each walk builds its own package. The archives an `extractPath` entry is taken from are cached between runs, so only the first build on a machine needs the network for them; a cold cache and a momentary DNS failure still fail the walk at `Test_00_UpgradePackage` or `Test_00_JoinMachine` with nothing wrong in the phases.

## Reading a result

Count the skips, not just the failures. A skip here almost always means a capability the backend does not have, and a run with fifteen of them is not a pass of fifteen things. When reporting a run, say which walks passed, which steps skipped and why, and which failures are the backend rather than the code. `--- SKIP` lines carry their reason; the suite writes them for exactly this.

Three failures that are the environment rather than a defect, and recur:

- `a 4 node fleet at 4096MiB each needs 16384MiB, and only N is available` - another fleet is running. `mage dev:vmDown` for the `dev` fleet, `-fleet=e2e` for a run killed before its teardown.
- `fleet e2e is already up` - a previous run did not tear down. Same fix.
- `this machine cannot reach the cluster API` - the VM backend, by design, as above.

## The join walk, and why the backends do it differently

The join walk needs a host that was not there when the install ran. bootloose gives that for free: `CreateMachine` skips a container that already exists, so provisioning the fleet again creates only the new one and leaves the installed machines alone.

`microvm.Up` deliberately refuses a fleet that is already up rather than adopting it, because a node carrying the state of a previous run is the one thing that makes a phase failure impossible to reason about. A second provision is therefore a no-op plus one container on bootloose and a refusal on the VMs.

So the VM backend brings the fleet up **once, at the size the join walk will need** - and the incus backend does exactly the same, for the same refusal-over-adoption reason - and every later call selects out of it with `hostsNamedBy` instead of provisioning again. The apply walk is handed `clusterConfig()` and sees three hosts; the join walk is handed `clusterConfig().withJoinMachine()` and sees four. Holding a host out of a walk by narrowing the inventory is how the external backend already worked, so this reuses it rather than adding a second mechanism.

Two consequences to keep in mind:

- **The VM floor is the join walk's size, not the apply walk's.** Four nodes at the 4096MiB default is 16GiB at bring-up, before anything installs. That is the number to check against `free -m` when a run fails provisioning, and the reason to tear other fleets down first rather than after.
- **The join host exists for the whole run on the VMs.** It is provisioned and cloud-init'd from the start, held out of the inventory rather than out of existence, so nothing installs on it and it never joins the cluster. The join walk on this backend therefore tests "a host the inventory did not name" where bootloose tests "a host that did not exist". That is weaker, and worth remembering before concluding a join bug is fixed because the VM walk passed. Nothing in the phases discovers hosts by scanning rather than from the inventory, which is what makes the substitution sound; a phase that did would see straight through it.
