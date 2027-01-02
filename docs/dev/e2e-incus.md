# Running the cluster e2e suite on Incus virtual machines

`CARGOSHIP_E2E_BACKEND=incus` provisions the cluster suite's hosts as virtual machines on an Incus daemon - the `incus` CLI's current remote, or the one named by `INCUS_REMOTE`. The current remote is the local daemon until `incus remote switch` changes it, so check `incus remote get-default` before relying on an unset `INCUS_REMOTE`. It is the one backend that is both real VMs and mixed OS families: the SELinux, fapolicyd and firewalld phases run as the paths they are (which containers cannot give), on a fleet that also exercises the dnf/apt and firewalld/ufw splits (which the single-distribution [microvm](microvm.md) fleet cannot), and it is the only backend that can put the fleet on another machine's capacity.

```sh
mage test:endToEndClusterIncus                       # the suite, against the current remote
INCUS_REMOTE=lab mage test:endToEndClusterIncus      # against the remote named "lab"
CARGOSHIP_E2E_UPGRADE=1 mage test:endToEndClusterIncus # with the upgrade walk after the join
CARGOSHIP_E2E_DISTRO=rke2 mage test:endToEndClusterIncus # rke2 rather than k3s
CARGOSHIP_E2E_DISTRO=upstream mage test:endToEndClusterIncus # kubeadm rather than k3s
CARGOSHIP_E2E_DISTRO=k0s mage test:endToEndClusterIncus # k0s rather than k3s
CARGOSHIP_E2E_FROM_RELEASE=latest CARGOSHIP_E2E_UPGRADE=1 mage test:endToEndClusterIncus # take over a cluster the last release installed
```

The suite drives whatever binary is under `build/`, so `mage build:binary -fips=true` beforehand runs any of these with the FIPS 140-3 variant. The nodes are not FIPS-enabled and neither is the rke2 installed on them, so that run is about the binary alone - see [Testing the FIPS variant](fips-build.md#testing-the-fips-variant).

The suite brings the fleet up itself, at the size the join walk needs - a Rocky controller, an Ubuntu worker, and two Rocky workers, the last held out of the apply walk as the join machine - and tears it down afterward. Nothing needs root; everything goes through the `incus` CLI, so the only prerequisites are that CLI on `PATH` and a reachable daemon (a remote one already added with `incus remote add`).

The mage target defaults `CARGOSHIP_E2E_DISTRO=k3s`, and `rke2` is there to ask for: its packages carry RPMs for the Rocky nodes and a tarball for the Ubuntu one, which joins from the binary - see [microvm](microvm.md). The k3s walk installs k3s on SELinux-enforcing Rocky nodes and an Ubuntu worker in one cluster, loading the k3s policy module through `spec.config.os.selinux.modules`. `upstream` installs `example/upstream-cilium` with kubeadm, from RPMs on the Rocky nodes and debs on the Ubuntu one. `k0s` installs `example/k0s-kuberouter`, the same binary on every node.

## Running it on controllers only

```sh
CARGOSHIP_E2E_CONTROLLERS_ONLY=1 CARGOSHIP_E2E_DISTRO=rke2 mage test:endToEndClusterIncus
```

This brings up three Rocky controllers and no worker, which is the only fleet here with an etcd quorum to keep. The join walk is skipped, since it adds a worker, and the removal walk takes out the first controller instead of a joined machine. The k3s example package does not set `cluster-init`, and cargoship refuses more than one controller without it, so the suite adds it to its copy. On `upstream` and `k0s` the walk takes out the last controller rather than the first, because the inventory gives the first one's address as the load balancer, which every node keeps using.

## Running it through a jump host

```sh
CARGOSHIP_E2E_BASTION_NETWORK=incusbr0 mage test:endToEndClusterIncus
```

The nodes go on the Incus network this names instead of the default profile's, and a small bastion container joins both networks. The inventory gives every node an `ssh.bastion`, with a user of its own on the bastion, so each connection the suite makes goes through it, and `Test_07_Connect` asserts that each node sees its connection come from the bastion's address. The network has to give out addresses, and nothing else: the nodes install their packages on the default profile's network and are moved once that is done, so one with no way out works and is closer to an air gap. A node whose network hands out no default route is given one that leads nowhere, because k3s and RKE2 [need one to exist](https://docs.k3s.io/installation/airgap).

On an Incus cluster, an OVN network is the one to use, since it is a single network across every member. A bridge such as `incusbr0` is a separate network on each, so with one of those the nodes all go on the member the bastion was scheduled on.

The cluster API is not reachable from the suite's machine on a network like that, so the steps that talk to Kubernetes from here skip, as they do on the microvm fleet. The checks that ask a controller over SSH still run.

## Running it on containers

```sh
mage test:endToEndClusterLXC
```

For a change that needs a cluster and nothing a virtual machine adds, `CARGOSHIP_E2E_CONTAINERS=1` makes the same fleet out of Incus system containers. They start in seconds, have no memory reserved for them, and install [`example/rke2-lxc`](../guides/lxc-containers.md), the package built for a container. The mage target sets that variable, the backend and `CARGOSHIP_E2E_DISTRO=rke2`; any other distro is refused before anything is created.

A pass here says nothing about SELinux, fapolicyd, a firewall, the RPM install, a reboot, or an upgrade. The containers have none of the first three, the package installs from a binary only, a container cannot load a kernel module, and there is one version of the package, so `CARGOSHIP_E2E_UPGRADE=1` is refused too. Use the virtual machines for those.

`CARGOSHIP_E2E_CONTROLLERS_ONLY=1` and `CARGOSHIP_E2E_BASTION_NETWORK` work on the containers as they do on the virtual machines. To put them on an isolated network, reached through the jump host only:

```sh
CARGOSHIP_E2E_BASTION_NETWORK=private mage test:endToEndClusterLXC
```

The containers' MTU is set to 1400. A container otherwise takes the MTU of the bridge it is on, and on a cluster whose bridges are jumbo and whose links are not, a TLS handshake between nodes on two members is lost while `ping` works.

**Security:** the containers are privileged and unconfined, so root in one is effectively root on the Incus host. The bring-up sets that on each instance rather than through a profile, so nothing is left on the daemon afterward.

## Choosing the storage pool

```sh
CARGOSHIP_E2E_STORAGE_POOL=local mage test:endToEndClusterLXC
mage dev:incusUp -storage=local
```

The root disks go on the pool this names instead of the default profile's, on virtual machines, containers and the bastion alike. Use it to keep a fleet off a pool that is slow or replicated, such as Ceph: etcd is sensitive to disk latency, and a disposable fleet has no use for the copies. On an Incus cluster the pool has to exist on every member the fleet can land on.

## Running several at once

`CARGOSHIP_E2E_ID` names a run. It is added to the fleet's name, so the instances become `cargoship-e2e-quorum-kc0` and so on, and to the generated inventories and the `e2e-logs/` directory. Give each run its own ID, or leave one of them without. Start them a few seconds apart, because two `mage` commands that compile at the same moment overwrite each other's scratch file:

```console
$ CARGOSHIP_E2E_ID=quorum CARGOSHIP_E2E_CONTROLLERS_ONLY=1 mage test:endToEndClusterLXC
$ CARGOSHIP_E2E_ID=jump CARGOSHIP_E2E_BASTION_NETWORK=private mage test:endToEndClusterLXC
```

An ID is at most 32 lowercase letters, digits and hyphens. A fleet that a killed run left behind comes down by its full name: `mage dev:incusDown -fleet=cargoship-e2e-quorum`. The runs share the Incus host's CPU and disks, so a wait that times out only when several are going is likely load and not a defect.

## The developer targets

```sh
mage dev:incusUp                      # 1 Rocky controller, 1 Rocky worker, 1 Ubuntu worker
mage dev:incusUp -remote=lab -cpus=4  # on a remote, with knobs
mage dev:incusUp -storage=local       # root disks on the pool named "local"
mage dev:incusList                    # the fleet's instances and their states
mage dev:incusDown                    # delete the instances and the local state
```

`dev:incusUp` writes a `Cluster` inventory pointing at the fleet, so it is also a way to hand-run cargoship against real mixed-family VMs: `cargoship apply --config build/incus/cargoship-e2e/inventory.yaml <package>`. Local state - the fleet's SSH key and that inventory - lives under `build/incus/`; the instances themselves live on the daemon, named `cargoship-e2e-<node>`.

A fleet a killed run left behind comes down with `mage dev:incusDown` (add `-remote=<name>` if it was remote). `incus.Up` refuses a fleet that is already up rather than adopting it, for the same reason `microvm.Up` does: a node carrying the state of a previous run makes a phase failure impossible to reason about.

## What the suite reaches here that it cannot elsewhere

*   SSH is to each VM's own address on the network its default profile names, not a forwarded loopback port, so the suite's machine needs a route to that network. Local daemons give this for free; on a remote, the fleet's addresses must be reachable from where the suite runs - a profile on a physical network does it, and a NATed bridge like `incusbr0` does not without a route - and that is the operator's to arrange.
*   The cluster API needs more than that route. By default cargoship's firewall phase trusts only the fleet's nodes, so the inventory asks for 6443/tcp on every node through `.host.ports`, and the phase opens it for the suite's machine. `Test_26_ConfigureFirewall` asserts each node's firewall lists the port. The steps that talk to Kubernetes probe for it (`reachesClusterAPI`) and skip rather than fail, so read the skips before calling a run a pass.
*   Host log monitoring gets an out-of-band channel. The suite streams every host's journal over SSH on all backends; on this one it additionally streams through the Incus guest agent (`incus exec`, which rides vsock rather than the guest's network) and captures each node's serial console at teardown. The agent-borne stream keeps recording through events that kill an SSH-borne one - a firewall coming up, the network settling after a sysctl apply - which is the evidence trail for the known CNI-traffic drop around `sysctl --system`. Captures land under `e2e-logs/<timestamp>/`; failed runs keep them, and `CARGOSHIP_E2E_KEEP_HOST_LOGS=1` keeps them for passing runs too. Both streams are started again when they end, which a node rebooting does to them, so a capture covers the whole run; each gap is marked in the file with a `-- stream ended: ... --` line and a `-- stream resumed --` line.

## What the user-data adds to the images

The community images are far barer than the vendor cloud images the microvm fleet boots, and Rocky's ships without an SELinux policy. The bring-up supplies what is missing, in `test/incus/templates/` and `test/incus/vm.go`: an SSH server, the `container-selinux` and `iptables` packages a phase or an engine RPM would otherwise fetch from a mirror a closed network cannot reach, the SELinux policy followed by a restart that relabels the filesystem and comes back enforcing, and the `agent:config` disk Rocky's image refuses to start without. An enforcing policy also denies the Incus guest agent the vsock it serves on, so the agent alone runs as `unconfined_service_t`; nothing cargoship or the engine runs is exempted.

`CARGOSHIP_E2E_VM_MEMORY` sets the per-node memory in MiB. The suite brings up four nodes at 4096 each, so a host with less than about 18GiB needs it lowered. Each node gets a 20GiB root disk, because an RKE2 upgrade fills the 10GiB an Incus VM has by default.

## Image pins

The fleet launches `images:rockylinux/10/cloud` and `images:ubuntu/26.04/cloud` from the community image server. These are floating tags, not digests: Incus's launch has no digest pinning to offer, so unlike the microvm fleet's checksummed qcow2 pins, what these resolve to moves as upstream rebuilds. The constants live in `test/incus/node.go`; bumping to a new release line means changing them there and running the suite once to see it boot. If a rebuild breaks the fleet (Rocky has shipped a cloud image with no cloud-init in it), the fix is to pin a dated alias from `incus image list images:` until upstream repairs it.
