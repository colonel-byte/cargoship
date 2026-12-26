# Testing RKE2 in LXC Containers

`example/rke2-lxc` is a testing tool: an RKE2 package that installs into LXC system containers (Incus, LXD, Proxmox VE), so you can try a cargoship install without a full virtual machine per node.

**Do not use it for production.** A container shares its host's kernel, and this package carries none of the hardening the other RKE2 examples do. A run here also says nothing about the SELinux, fapolicyd or RPM install paths, because the package leaves all three out.

## What it leaves out

| Setting                                                  | Other RKE2 examples                | `example/rke2-lxc`                                        |
| -------------------------------------------------------- | ---------------------------------- | --------------------------------------------------------- |
| CIS profile, `protect-kernel-defaults`                   | on                                 | not set                                                   |
| Pod security admission                                   | `restricted`                       | not set, so RKE2's own unrestricted default applies       |
| API server, controller manager, scheduler, kubelet flags | TLS, audit and authorization flags | not set, so RKE2's defaults apply                         |
| SELinux and fapolicyd                                    | policy and rules carried           | none                                                      |
| Install method                                           | RPM or binary                      | binary only, because the RKE2 RPMs require `rke2-selinux` |
| Sysctls                                                  | host-wide tuning                   | IP forwarding only                                        |

It adds two things. The kubelet runs with the `KubeletInUserNamespace` feature gate, which in an unprivileged container lets it carry on when it cannot write kernel settings or read `/dev/kmsg`, and kube-proxy is told to leave the conntrack limits alone.

## Prepare the container host

A container cannot load kernel modules or change host-wide settings itself, so both have to come from outside it.

### Incus, including IncusOS

Incus loads the modules a container names in `linux.kernel_modules` before starting it, so nothing has to be run on the host. That matters on IncusOS, which has no shell and exposes only a fixed set of kernel settings: no arbitrary modules or sysctls.

Each container also needs systemd, an SSH server cargoship can reach, and permission to run containers of its own. This privileged profile is a starting point to adjust:

```sh
incus profile create rke2
incus profile set rke2 linux.kernel_modules=overlay,br_netfilter,nf_conntrack,vxlan
incus profile set rke2 security.nesting=true security.privileged=true
incus profile set rke2 raw.lxc="$(printf '%s\n' 'lxc.apparmor.profile=unconfined' 'lxc.cap.drop=' 'lxc.mount.auto=proc:rw sys:rw')"
incus profile device add rke2 kmsg unix-char source=/dev/kmsg path=/dev/kmsg
incus launch images:rockylinux/9 rke2-control-1 --profile default --profile rke2
```

The `kmsg` device is required. A privileged container has no user namespace, so the feature gate above does not apply, and without the device the kubelet exits with `open /dev/kmsg: no such file or directory`.

**Security:** root in a privileged, unconfined container is effectively root on the container host. Run only workloads you trust with that host.

### Other container hosts

Where you have a shell on the host and the container manager does not load modules, load them at boot:

```sh
printf '%s\n' overlay br_netfilter nf_conntrack vxlan | sudo tee /etc/modules-load.d/rke2-lxc.conf
sudo systemctl restart systemd-modules-load
```

### Inside each container

The Rocky image is minimal. It has no SSH server for cargoship to connect to, and no `iptables`, which the CNI's port mapping needs and an RPM install would have pulled in:

```sh
incus exec rke2-control-1 -- dnf -y install openssh-server iptables-nft tar
incus exec rke2-control-1 -- systemctl enable --now sshd
```

Add your public key to `/root/.ssh/authorized_keys` in the container as well.

Where the image runs NetworkManager, as Rocky's does, tell it to leave the pod interfaces alone before installing. Otherwise it tries DHCP on each one and removes the pod's route when that times out, so pods work for under a minute and then fail with `connect: invalid argument`:

```sh
incus exec rke2-control-1 -- sh -c 'cat > /etc/NetworkManager/conf.d/rke2-canal.conf && systemctl reload NetworkManager' <<'EOF'
[keyfile]
unmanaged-devices=interface-name:flannel*;interface-name:cali*;interface-name:tunl*;interface-name:vxlan.calico
EOF
```

### Host sysctls are optional

The package is built to install without changing any host sysctl. If pods later fail with `too many open files` from inotify, raise `fs.inotify.max_user_instances` and `fs.inotify.max_user_watches` on the host. IncusOS documents no setting for those, but already ships them at 1048576.

## Install

Build the package and apply it as you would any other. The inventory needs nothing specific to containers:

```sh
cargoship create example/rke2-lxc/v1_37/v1.37.4-rke2r1
```

See [Inventory Configuration Guide](setup-inv.md) for the inventory, and [Package values](package-values.md) for the settings the package exposes.

Do not add `net.netfilter.*`, `vm.*`, `fs.*` or `kernel.*` keys to the package's `spec.config.os.sysctl`. Cargoship loads that file with `sysctl -p`, and a key the container may not write fails the apply.
