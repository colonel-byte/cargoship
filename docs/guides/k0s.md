# k0s

Cargoship installs, upgrades and resets [k0s](https://k0sproject.io) clusters on a best-effort basis: K3s and RKE2 get most of the testing. Set `spec.type: k0s` in a package.

## What a package carries

| Field                       | Value                                                                                                                                 |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `spec.version`              | The full k0s version, such as `v1.37.4+k0s.0`                                                                                         |
| `spec.config.os.files`      | The `k0s` binary, targeted at `/usr/local/bin/k0s`, with `selector.package: binary` so that an upgrade replaces it one host at a time |
| `spec.config.imageConfig`   | `path: /var/lib/k0s/images`, where k0s imports bundles from. `compression` must stay `none`: k0s cannot read a gzip bundle            |
| `spec.config.engine.config` | The body of k0s's own `ClusterConfig` `spec`                                                                                          |
| `spec.config.os.fapolicyd`  | Rules that let k0s run the programs it unpacks. Without them, no node starts on a host running fapolicyd                              |

For example:

```yaml
spec:
  type: k0s
  version: v1.37.4+k0s.0
  config:
    engine:
      config:
        network:
          provider: kuberouter
          podCIDR: 10.244.0.0/16
```

Cargoship drops keys the k0s version does not know, and adds these from the inventory unless the package sets them:

- `api.address` and `storage.etcd.peerAddress`, from each controller's private address
- `api.externalAddress`, from `loadbalancer`, unless `network.nodeLocalLoadBalancing` is enabled, because k0s refuses both together
- `api.sans`, which is added to rather than replaced

`spec.config.engine.audit` and `spec.config.engine.podSecurity` work as they do on the other engines.

## Load balancer ports

Nodes join through `loadbalancer`. With more than one controller, it has to forward three ports to all of them:

| Port   | Used by                                |
| ------ | -------------------------------------- |
| `6443` | The Kubernetes API                     |
| `8132` | Konnectivity, from every node          |
| `9443` | Joining controllers, through k0s's API |

## Limits

- List a new or rebuilt controller after one that is already in the cluster. Cargoship treats the first controller in `hosts` as the one to join through, so a fresh host in that place would start a cluster of its own.
- Every controller also runs a node, tainted `NoSchedule`. Controllers without a node are not supported yet.
- `spec.config.registries` on the cluster needs k0s 1.36 or newer. Older versions use a containerd whose configuration format the next one rejects.
- The package's `charts` are not supported: they need the helm controller K3s and RKE2 embed.
- A changed `engine.config` is written to the controllers on the next `apply`, and takes effect when k0s next restarts.
- A reset removes the cluster but leaves the CNI plugins in `/opt/cni`. k0s recommends rebooting the host afterwards.
