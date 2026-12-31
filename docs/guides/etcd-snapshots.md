# etcd snapshots

K3s and RKE2 snapshot their embedded etcd on a schedule of their own. Upstream Kubernetes does not: kubeadm ships no snapshot command, no timer and no default, so a kubeadm cluster has no backup unless somebody adds one. The upstream example packages carry one that a cluster turns on.

It is off by default. A cluster that leaves it off has no etcd backup from cargoship.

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

| Path                                                  | What it is                                                     |
| ----------------------------------------------------- | -------------------------------------------------------------- |
| `/etc/systemd/system/cargoship-etcd-snapshot.timer`   | The schedule                                                   |
| `/etc/systemd/system/cargoship-etcd-snapshot.service` | The unit the timer starts                                      |
| `/usr/local/bin/cargoship-etcd-snapshot`              | The script that takes the snapshot and deletes the oldest ones |
| `/usr/local/bin/etcdctl`                              | Takes a snapshot                                               |
| `/usr/local/bin/etcdutl`                              | Reads and restores one                                         |

`etcdctl` and `etcdutl` come from the etcd release kubeadm pins for the package's Kubernetes version, and add about 33 MB per architecture to the package. They are on the host, not run inside the etcd container, because a restore happens with etcd stopped.

The timer runs from the host, so it keeps taking snapshots while the API server or the scheduler is down. Each controller snapshots its own etcd member into its own directory, at a random offset of up to five minutes from the schedule. A snapshot holds every Secret in the cluster, so the directory is created `0700` and owned by root.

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

Set `etcdSnapshot.enabled: false` and run `cargoship apply`. The timer is stopped and its unit removed from every controller. The snapshots already taken, the script and the two binaries are left in place.

## What a reset does

`cargoship reset` disables the timer and removes the files listed above. It leaves the snapshot directory and everything in it, since the snapshots are the one thing worth having after a cluster is gone. Delete the directory by hand once you no longer need them.

## Using it in a package of your own

The three files are in [`example/etcd-snapshot`](https://github.com/colonel-byte/cargoship/tree/main/example/etcd-snapshot), and the entries that stage them are in any `example/upstream-*` `distro.yaml`. Two things matter when copying them:

- **Leave the `when` gate off the timer.** A gate stops an upload; it never removes a file from a host. The timer is uploaded either way and is rendered without a `[Timer]` section for a cluster that has snapshots off, which is what tells cargoship to remove it.
- **Keep the timer's file name.** Cargoship starts and stops `cargoship-etcd-snapshot.timer` by that name, on an upstream controller that has the unit.
