# etcd snapshots

K3s and RKE2 snapshot their embedded etcd on a schedule of their own. Upstream Kubernetes does not: kubeadm ships no snapshot command, no timer and no default, so a kubeadm cluster has no backup unless somebody adds one. The upstream example packages carry one that a cluster turns on.

It is off by default. A cluster that leaves it off has no etcd backup from cargoship.

**Experimental: do not make this a cluster's only backup yet.** Installing the timer and taking snapshots are covered by the upstream end-to-end walk. Turning snapshots off again on a live cluster is not: the removal has only been run against a stand-in for `systemctl`. Restoring one with `cargoship etcd-snapshot restore` is newer and less tested than any of that: see [Restoring a snapshot](#restoring-a-snapshot) before you use it.

## Turning it on

Set the value in the cluster's inventory, then run `cargoship apply`:

```yaml
spec:
  config:
    values:
      cargoship:
        etcd:
          snapshot:
            enabled: true
```

| Value                               | Default                   | What it sets                                                                                                        |
| ----------------------------------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| `cargoship.etcd.snapshot.enabled`   | `false`                   | Whether each controller snapshots its etcd member on a schedule                                                     |
| `cargoship.etcd.snapshot.dir`       | `/var/lib/etcd-snapshots` | The directory on each controller the snapshots are written to                                                       |
| `cargoship.etcd.snapshot.schedule`  | `0 */12 * * *`            | When snapshots are taken, as a cron expression. The default is midnight and noon; see [The schedule](#the-schedule) |
| `cargoship.etcd.snapshot.retention` | `5`                       | How many scheduled snapshots each controller keeps                                                                  |

Keep `dir` off the filesystem that holds `/var/lib/etcd`. A full disk there stops etcd.

The values sit under `cargoship`, the key in a package's values that cargoship itself reads. [Package values](package-values.md#values-cargoship-reads) says what that means, including what happens to a key the installing cargoship does not know.

## The schedule

`cargoship.etcd.snapshot.schedule` is a cron expression of five fields, in the server's local time:

```
minute  hour  day-of-month  month  day-of-week
```

A systemd timer is what runs the snapshots on an upstream controller, so cargoship converts the expression to a systemd calendar expression when it writes the timer. `0 */12 * * *` becomes `OnCalendar=*-*-* 0/12:0:00`. An expression it cannot convert stops the install before the engine is configured, with a message naming the field.

What is accepted:

| Form                   | Example          | Meaning                               |
| ---------------------- | ---------------- | ------------------------------------- |
| A number               | `30 3 * * *`     | 03:30 every day                       |
| `*`                    | `0 * * * *`      | Every hour, on the hour               |
| A list                 | `0 1,13 * * *`   | 01:00 and 13:00                       |
| A range                | `0 2 * * 1-5`    | 02:00, Monday to Friday               |
| A step                 | `*/15 * * * *`   | Every fifteen minutes                 |
| A range with a step    | `0 8-18/2 * * *` | Every second hour from 08:00 to 18:00 |
| `@hourly`              |                  | `0 * * * *`                           |
| `@daily`, `@midnight`  |                  | `0 0 * * *`                           |
| `@weekly`              |                  | `0 0 * * 0`, Sunday at midnight       |
| `@monthly`             |                  | `0 0 1 * *`                           |
| `@yearly`, `@annually` |                  | `0 0 1 1 *`                           |

The day of the week is a number from 0 to 7, where both 0 and 7 are Sunday.

What is refused, and why:

| Form                                          | Example           | Why                                                                                               |
| --------------------------------------------- | ----------------- | ------------------------------------------------------------------------------------------------- |
| `@every`                                      | `@every 12h`      | An interval from when the timer started, not a time on a calendar. Use a step: `0 */12 * * *`     |
| `@reboot`                                     | `@reboot`         | Not a schedule                                                                                    |
| A seconds field                               | `0 0 */12 * * *`  | Six fields. Drop the first one                                                                    |
| Month or day names                            | `0 0 1 JAN *`     | Use the number: `0 0 1 1 *`                                                                       |
| A step in the day of the week                 | `0 0 * * */2`     | systemd has no spelling for it. List the days: `0 0 * * 0,2,4,6`                                  |
| A range that runs backwards                   | `0 18-8 * * *`    | systemd refuses it. Write two ranges: `0 18-23,0-8 * * *`                                         |
| Both a day of the month and a day of the week | `0 0 1 * 1`       | cron runs this when either matches and systemd only when both do, so no conversion means the same |
| `?`, `L`, `W`, `#`                            | `0 0 L * *`       | Extensions some cron implementations add, which systemd has no equivalent for                     |
| A time zone prefix                            | `CRON_TZ=UTC ...` | The timer uses the controller's local time                                                        |

To see when a schedule will fire, convert it by hand from the first table and ask systemd on any Linux host:

```sh
systemd-analyze calendar '*-*-* 0/12:0:00'
```

On a controller that has the timer, `systemctl list-timers cargoship-etcd-snapshot.timer` shows the next run. Each controller adds a random delay of up to five minutes, so that the members do not all snapshot in the same second.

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

Cargoship checks the values before it writes them to a host: `dir` must be an absolute path made of letters, digits, `.`, `_`, `-` and `/`, `schedule` must be a cron expression it can convert, and `retention` must be at least 1. An install with a value outside that stops before the engine is configured.

## Taking a snapshot now

Run the script on a controller, with a name of your own:

```sh
sudo cargoship-etcd-snapshot pre-upgrade
```

It writes `<dir>/pre-upgrade-<host>-<unix time>.db`. The retention count applies to the scheduled snapshots only, so a snapshot taken under a name of its own is kept until you delete it.

To see what a controller holds, newest first:

```sh
sudo cargoship-etcd-snapshot --list
```

To check a snapshot, on the controller that holds it:

```sh
sudo etcdutl snapshot status /var/lib/etcd-snapshots/<file>.db
```

## From the management node

`cargoship etcd-snapshot` does the same over SSH, on K3s, RKE2 and upstream clusters. `cargoship etcd` is a shorter name for the same command, so `cargoship etcd save` and `cargoship etcd ls` work too. It takes the cluster's inventory and no package, so `--distro` names the engine unless the cargoship config file already does:

```sh
cargoship etcd-snapshot save --config ./cargoship-config.yaml --distro upstream --name pre-upgrade
cargoship etcd-snapshot ls --config ./cargoship-config.yaml --distro upstream
```

`save` runs on the first controller whose engine is running, because one member's snapshot holds the whole keyspace, and prints what the engine reported. `--name` is lowercase letters, digits and hyphens, and defaults to `on-demand`. There is no `--confirm`: running the command is the confirmation.

`ls` asks every controller, because a snapshot stays on the controller that took it, and prints one block per controller. A controller that cannot answer is reported as an error after the others have been printed.

| Engine   | What `save` runs on the controller              | What `ls` runs                   |
| -------- | ----------------------------------------------- | -------------------------------- |
| K3s      | `k3s etcd-snapshot save --name <name>`          | `k3s etcd-snapshot ls`           |
| RKE2     | `rke2 etcd-snapshot save --name <name>`         | `rke2 etcd-snapshot ls`          |
| upstream | `/usr/local/bin/cargoship-etcd-snapshot <name>` | `cargoship-etcd-snapshot --list` |
| k0s      | Not supported yet                               | Not supported yet                |

Three things to know before relying on it:

- **An upstream cluster needs the script on its controllers.** It is there once the cluster has set `cargoship.etcd.snapshot.enabled` and been applied, and the command says so when it is not.
- **A K3s cluster needs embedded etcd.** A server on the default sqlite datastore, or on an external one, has nothing to snapshot and is refused before anything runs.
- **k0s is refused by name.** Cargoship has no k0s backup yet.

On K3s and RKE2 the snapshot lands where the engine keeps its own, `<data-dir>/server/db/snapshots` by default, and the engine's own retention and S3 settings apply to it.

### From a playbook

The `colonel_byte.cargoship.cargoship_etcd_snapshot` module runs the same two commands, and returns what each controller printed as `cargoship.snapshots`. See [its reference page](../ansible/cargoship/module_etcd_snapshot.md).

## Restoring a snapshot

**Experimental. For a production cluster, follow your engine's own restore documentation and not this command:** [K3s](https://docs.k3s.io/cli/etcd-snapshot), [RKE2](https://docs.rke2.io/datastore/backup_restore) or [Kubernetes](https://kubernetes.io/docs/tasks/administer-cluster/configure-upgrade-etcd/). `cargoship etcd-snapshot restore` has been run on test fleets only. Use it on a cluster you can afford to rebuild, until it has earned more trust than that.

It restores in place: on the hosts the cluster already runs on, which must still exist and answer SSH. It does not rebuild a cluster on new hosts, does not move a snapshot from one host to another, and does not support k0s.

```sh
cargoship etcd-snapshot ls --config ./cargoship-config.yaml --distro upstream
cargoship etcd-snapshot restore --config ./cargoship-config.yaml --distro upstream --host kc0 --snapshot /var/lib/etcd-snapshots/pre-upgrade-kc0-1767225600.db --confirm
```

`--host` is the controller that holds the snapshot, by hostname or by its address in the inventory, and `--snapshot` is the file's path on that controller, as `ls` shows it. Without `--confirm` nothing is stopped and nothing is restored, and the command exits with code 4.

What it does, in order:

1. **Checks the snapshot, and stops nothing yet.** The engine must be one it can restore, the host a controller in the inventory, and the file readable on it. On upstream that check is `etcdutl snapshot status`.
2. **Takes the cluster lock**, so that no `apply` or `reset` runs against the controllers meanwhile.
3. **Stops etcd and the API server on every controller**, so that none keeps serving the state being replaced. The cluster's API is down from here until the restored controller is back.
4. **Restores the snapshot on `--host`**, as an etcd cluster of one member. The old data is kept, not deleted.
5. **Starts that controller again** and waits up to ten minutes for its API server to answer.
6. **Prints what is left to do.** Every other controller is still stopped.

| Engine   | How every controller is stopped                                                                                 | What restores the snapshot on `--host`                                           | Where the old data is kept                 |
| -------- | --------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | ------------------------------------------ |
| K3s      | The `k3s` service is stopped, then `k3s-killall.sh` is run                                                      | `k3s server --cluster-reset --cluster-reset-restore-path=<snapshot>`             | By the engine, under `<data-dir>/server`   |
| RKE2     | The `rke2-server` service is stopped, then `rke2-killall.sh` is run                                             | `rke2 server --cluster-reset --cluster-reset-restore-path=<snapshot>`            | By the engine, under `<data-dir>/server`   |
| upstream | The `etcd.yaml` and `kube-apiserver.yaml` static pod manifests are moved to `/etc/kubernetes/cargoship-restore` | `etcdutl snapshot restore`, with the member's name and peer URL from `etcd.yaml` | `/var/lib/etcd.before-restore-<unix time>` |
| k0s      | Not supported                                                                                                   | Not supported                                                                    |                                            |

On K3s and RKE2 the kill script stops every pod on each controller, not only etcd. On upstream the kubelet and the other pods on a controller keep running. Workers are not connected to and are not changed on any engine.

The two scripts that run on an upstream controller are plain files in the source tree, [`stop-datastore.sh` and `restore-member.sh`](https://github.com/colonel-byte/cargoship/tree/main/types/distrocfg/etcd-snapshot), so they can be read before they are run. Neither is installed on a host. On upstream the restore also moves etcd's revision far forward, where the controller's `etcdutl` supports it, so that every client lists again and none trusts a cache newer than the restored state.

### The other controllers

A restore leaves one etcd member. On a cluster with more controllers, the others still hold data for a cluster that no longer exists, and stay stopped. The command prints the commands that bring them back, naming them: one reset for each, because a reset refuses to remove more than one controller in a run, then one apply:

```sh
cargoship reset --config ./cargoship-config.yaml --distro upstream --target-hosts kc1 --confirm
cargoship reset --config ./cargoship-config.yaml --distro upstream --target-hosts kc2 --confirm
cargoship apply --config ./cargoship-config.yaml <the package and flags the cluster was installed with> --confirm
```

Each reset removes the engine and its data from that one controller, and the apply joins them all again as new members. Until then the cluster runs on one etcd member, with no tolerance for losing it.

**Restore on the controller the inventory lists first, where you can.** Every restore run so far was on the first controller, and restoring on a later one is untested. A reset runs its `kubectl` commands on the first controller in the inventory that it is not removing and whose engine service is running. On an upstream cluster that service is the kubelet, which keeps running on a controller the restore stopped, so a reset after a restore on a later controller may choose one that has no API server and fail. If the snapshot you need is on a later controller, expect to work through that by hand, and follow your engine's own documentation.

### When it fails part way

A failure before step 3 has changed nothing. A failure from step 3 on says the cluster is down, because etcd is stopped on the controllers, and the engine's own output is printed above the error.

- **K3s and RKE2.** Start the engine's service on a controller to bring it back on the data it has: `systemctl start k3s` or `systemctl start rke2-server`.
- **upstream.** Move the two manifests back, and the kubelet starts etcd and the API server again on the data in `/var/lib/etcd`: `mv /etc/kubernetes/cargoship-restore/*.yaml /etc/kubernetes/manifests/`. If the data directory had already been renamed, move `/var/lib/etcd.before-restore-<unix time>` back to `/var/lib/etcd` first.

Running the restore again is also safe: a controller that is already stopped is left as it is.

### Afterwards

The old etcd data is never deleted by cargoship, and on a large cluster it is large. Delete it by hand once the restored cluster has been checked. Anything created after the snapshot was taken is gone, and anything deleted after it is back, so expect controllers to reconcile for a few minutes.

From a playbook, the `cargoship_etcd_snapshot` module takes `command: restore` with `host`, `snapshot` and `confirm: true`. Unlike the other modules, the task alone is not the confirmation.

## Turning it off again

Set `cargoship.etcd.snapshot.enabled: false` and run `cargoship apply`. The timer is stopped, and the four files cargoship installed are removed from every controller. The snapshots already taken and the two binaries are left in place.

## What a reset does

`cargoship reset` disables the timer and removes the files listed above. It leaves the snapshot directory and everything in it, since the snapshots are the one thing worth having after a cluster is gone. Delete the directory by hand once you no longer need them.

## Using it in a package of your own

A package of `spec.type: upstream` gets scheduled snapshots by doing two things, both of which any `example/upstream-*` `distro.yaml` shows:

- **Declare the `cargoship.etcd.snapshot` values**, with the four keys above, in its values file. Cargoship reads them by name. A package that declares none is left alone: nothing is installed and nothing is removed. The package's schema does not have to describe them: cargoship checks them against [its own schema for the key](package-values.md#cargoships-own-schema-for-the-key) when the package is built and again at install. A schema that closes its root still has to list `cargoship`.
- **Carry `etcdctl` and `etcdutl`**, targeted at `/usr/local/bin`, from the etcd release its Kubernetes version uses. The script runs `/usr/local/bin/etcdctl`.

There is no unit or script to copy, and none to change. An operator who needs a different unit setting adds a systemd drop-in.
