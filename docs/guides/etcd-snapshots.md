# etcd snapshots

K3s and RKE2 snapshot their embedded etcd on a schedule of their own. Upstream Kubernetes does not: kubeadm ships no snapshot command, no timer and no default, so a kubeadm cluster has no backup unless somebody adds one. The upstream example packages carry one that a cluster turns on.

It is off by default. A cluster that leaves it off has no etcd backup from cargoship.

**Experimental: do not make this a cluster's only backup yet.** Installing the timer and taking snapshots are covered by the upstream end-to-end walk. Turning snapshots off again on a live cluster is not: the removal has only been run against a stand-in for `systemctl`. Restoring a snapshot is done by hand, and cargoship does not yet document it.

## Turning it on

Set the value in the cluster's inventory, then run `cargoship apply`:

```yaml
spec:
  config:
    values:
      etcdSnapshot:
        enabled: true
```

| Value                    | Default                   | What it sets                                                                             |
| ------------------------ | ------------------------- | ---------------------------------------------------------------------------------------- |
| `etcdSnapshot.enabled`   | `false`                   | Whether each controller snapshots its etcd member on a schedule                          |
| `etcdSnapshot.dir`       | `/var/lib/etcd-snapshots` | The directory on each controller the snapshots are written to                            |
| `etcdSnapshot.schedule`  | `*-*-* 00/12:00:00`       | When the timer fires, as a systemd calendar expression. The default is midnight and noon |
| `etcdSnapshot.retention` | `5`                       | How many scheduled snapshots each controller keeps                                       |

Check a schedule with `systemd-analyze calendar '<expression>'` before applying it. K3s and RKE2 take a cron expression for their own schedule; this one is systemd's syntax, because a systemd timer is what reads it.

Keep `dir` off the filesystem that holds `/var/lib/etcd`. A full disk there stops etcd.

## What it installs

On every controller, and on no worker:

| Path                                                  | Who installs it | What it is                                                     |
| ----------------------------------------------------- | --------------- | -------------------------------------------------------------- |
| `/etc/systemd/system/cargoship-etcd-snapshot.timer`   | cargoship       | The schedule                                                   |
| `/etc/systemd/system/cargoship-etcd-snapshot.service` | cargoship       | The unit the timer starts                                      |
| `/usr/local/bin/cargoship-etcd-snapshot`              | cargoship       | The script that takes the snapshot and deletes the oldest ones |
| `/etc/cargoship/etcd-snapshot.conf`                   | cargoship       | The directory and the retention count, which the script reads  |
| `/usr/local/bin/etcdctl`                              | the package     | Takes a snapshot                                               |
| `/usr/local/bin/etcdutl`                              | the package     | Reads and restores one                                         |

The timer, the service and the script come from the cargoship binary, not from the package, and the script is the same on every host. They are plain files in the source tree, under [`types/distrocfg/etcd-snapshot`](https://github.com/colonel-byte/cargoship/tree/main/types/distrocfg/etcd-snapshot), so what runs as root on a controller can be read without reading any Go. [Why cargoship owns them](../agent/choice-etcd-snapshot-ownership.md) has the reasoning.

`etcdctl` and `etcdutl` come from the etcd release kubeadm pins for the package's Kubernetes version, and add about 33 MB per architecture to the package. They are on the host, not run inside the etcd container, because a restore happens with etcd stopped.

The timer runs from the host, so it keeps taking snapshots while the API server or the scheduler is down. Each controller snapshots its own etcd member into its own directory, at a random offset of up to five minutes from the schedule. A snapshot holds every Secret in the cluster, so the directory is created `0700` and owned by root.

Cargoship checks the values before it writes them to a host: `dir` must be an absolute path made of letters, digits, `.`, `_`, `-` and `/`, `schedule` must be one line, and `retention` must be at least 1. An install with a value outside that stops before the engine is configured.

## Taking a snapshot now

Run the script on a controller, with a name of your own:

```sh
sudo cargoship-etcd-snapshot pre-upgrade
```

It writes `<dir>/pre-upgrade-<host>-<unix time>.db`. The retention count applies to the scheduled snapshots only, so a snapshot taken under a name of its own is kept until you delete it.

To check a snapshot, on the controller that holds it:

```sh
sudo etcdutl snapshot status /var/lib/etcd-snapshots/<file>.db
```

## Turning it off again

Set `etcdSnapshot.enabled: false` and run `cargoship apply`. The timer is stopped, and the four files cargoship installed are removed from every controller. The snapshots already taken and the two binaries are left in place.

## What a reset does

`cargoship reset` disables the timer and removes the files listed above. It leaves the snapshot directory and everything in it, since the snapshots are the one thing worth having after a cluster is gone. Delete the directory by hand once you no longer need them.

## Using it in a package of your own

A package of `spec.type: upstream` gets scheduled snapshots by doing two things, both of which any `example/upstream-*` `distro.yaml` shows:

- **Declare the `etcdSnapshot` values**, with the four keys above, in its values file and schema. Cargoship reads them by name. A package that declares none is left alone: nothing is installed and nothing is removed.
- **Carry `etcdctl` and `etcdutl`**, targeted at `/usr/local/bin`, from the etcd release its Kubernetes version uses. The script runs `/usr/local/bin/etcdctl`.

There is no unit or script to copy, and none to change. An operator who needs a different unit setting adds a systemd drop-in.
