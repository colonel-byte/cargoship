# Running the cluster e2e suite on Incus virtual machines

`CARGOSHIP_E2E_BACKEND=incus` provisions the cluster suite's hosts as virtual machines on an Incus daemon - the local one, or a remote named by `INCUS_REMOTE`. It is the one backend that is both real VMs and mixed OS families: the SELinux, fapolicyd and firewalld phases run as the paths they are (which containers cannot give), on a fleet that also exercises the dnf/apt and firewalld/ufw splits (which the single-distribution [microvm](microvm.md) fleet cannot), and it is the only backend that can put the fleet on another machine's capacity.

```sh
mage test:endToEndClusterIncus                       # the suite, against the local daemon
INCUS_REMOTE=lab mage test:endToEndClusterIncus      # against the remote named "lab"
```

The suite brings the fleet up itself, at the size the join walk needs - a Rocky controller, an Ubuntu worker, and two Rocky workers, the last held out of the apply walk as the join machine - and tears it down afterward. Nothing needs root; everything goes through the `incus` CLI, so the only prerequisites are that CLI on `PATH` and a reachable daemon (a remote one already added with `incus remote add`).

The mage target defaults `CARGOSHIP_E2E_DISTRO=k3s`, because the fleet carries an Ubuntu worker and rke2 cannot run on it at all (RPMs, glibc). Note that the shipped k3s examples have failed on an SELinux-enforcing Enterprise Linux host before - the `k3s-selinux` RPM staged as a binary rather than installed, see `Test.EndToEndClusterVM`'s comment in `magefiles/test.go` - and this backend is where that packaging question surfaces, since it is the first provisioned fleet that is both SELinux-enforcing and Ubuntu.

## The developer targets

```sh
mage dev:incusUp                      # 1 Rocky controller, 1 Rocky worker, 1 Ubuntu worker
mage dev:incusUp -remote=lab -cpus=4  # on a remote, with knobs
mage dev:incusList                    # the fleet's instances and their states
mage dev:incusDown                    # delete the instances and the local state
```

`dev:incusUp` writes a `Cluster` inventory pointing at the fleet, so it is also a way to hand-run cargoship against real mixed-family VMs: `cargoship apply --config build/incus/inventory.yaml <package>`. Local state - the fleet's SSH key and that inventory - lives under `build/incus/`; the instances themselves live on the daemon, named `cargoship-e2e-<node>`.

A fleet a killed run left behind comes down with `mage dev:incusDown` (add `-remote=<name>` if it was remote). `incus.Up` refuses a fleet that is already up rather than adopting it, for the same reason `microvm.Up` does: a node carrying the state of a previous run makes a phase failure impossible to reason about.

## What the suite reaches here that it cannot elsewhere

*   SSH is to each VM's own bridge address, not a forwarded loopback port, so the suite's machine needs a route to the daemon's bridge. Local daemons give this for free; on a remote, the fleet's addresses must be reachable from where the suite runs - that routing is the operator's, and the cluster-API-dependent steps probe for it (`reachesClusterAPI`) rather than assuming it.
*   Host log monitoring gets an out-of-band channel. The suite streams every host's journal over SSH on all backends; on this one it additionally streams through the Incus guest agent (`incus exec`, which rides vsock rather than the guest's network) and captures each node's serial console at teardown. The agent-borne stream keeps recording through events that kill an SSH-borne one - a firewall coming up, the network settling after a sysctl apply - which is the evidence trail for the known CNI-traffic drop around `sysctl --system`. Captures land under `e2e-logs/<timestamp>/`; failed runs keep them, and `CARGOSHIP_E2E_KEEP_HOST_LOGS=1` keeps them for passing runs too.

## Image pins

The fleet launches `images:rockylinux/10/cloud` and `images:ubuntu/26.04/cloud` from the community image server. These are floating tags, not digests: Incus's launch has no digest pinning to offer, so unlike the microvm fleet's checksummed qcow2 pins, what these resolve to moves as upstream rebuilds. The constants live in `test/incus/node.go`; bumping to a new release line means changing them there and running the suite once to see it boot. If a rebuild breaks the fleet (Rocky has shipped a cloud image with no cloud-init in it), the fix is to pin a dated alias from `incus image list images:` until upstream repairs it.
