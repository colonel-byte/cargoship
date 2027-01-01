# Why cargoship owns the etcd snapshot script and its units

An upstream (kubeadm) cluster that sets `cargoship.etcd.snapshot.enabled` gets a systemd timer, a service and a shell script on each controller, and all three are written by the cargoship binary. A package supplies only `etcdctl`, `etcdutl` and the `cargoship.etcd.snapshot` values. The script and the units are plain files under [`types/distrocfg/etcd-snapshot`](../../types/distrocfg/etcd-snapshot), which the binary embeds, and `SyncSnapshotSchedule` in [`types/distrocfg/upstream_snapshot.go`](../../types/distrocfg/upstream_snapshot.go) writes or removes them during the configure phase.

This looks like the wrong place for them. Every other file a package wants on a host is a file in the package, and the first version of this feature did exactly that. It was changed before it was released, and this page is the record of why, so that nobody moves it back.

## What it replaced

The first version shipped the timer, the service and the script as three hand-written files in `example/etcd-snapshot/`, staged by every upstream package by relative path, the way `example/kube-vip` is. Cargoship's part was to enable the timer when it found the unit on a controller.

Three things were wrong with that, in order of weight:

- **Cargoship enabled a unit it did not write.** Until then, the only services cargoship started were ones it named itself. With the unit in the package, any upstream package holding a file called `cargoship-etcd-snapshot.timer` had it enabled on every controller, running whatever its service named, as root, on a schedule.
- **The on-demand command ran a file it could not vouch for.** `cargoship etcd-snapshot save` loads no package, so on upstream it ran whatever was at `/usr/local/bin/cargoship-etcd-snapshot`. Nothing tied that file to a package, signed or otherwise.
- **Turning snapshots off needed a trick.** A `selector.when` gate stops an upload and never removes a file from a host, so the timer could not be gated: it was uploaded on every apply and rendered without a `[Timer]` section when snapshots were off, and cargoship deleted any unit lacking that section. It worked, and it was a convention a package author had to know to copy.

None of this was an escalation. A package already installs RPMs, whose scriptlets run as root, so whoever builds a package is trusted with root on the fleet. The objection was narrower: the code that takes a cluster's backups, and deletes old ones, was decided by a file in a package and not by the reviewed, released binary.

## What it is now

- **The script, the service and the timer are files in the source tree, embedded in the binary** with `go:embed`. They are files and not Go strings so that what runs as root on a controller can be read, linted and diffed on its own; `TestSnapshotFilesNameTheirPaths` holds them to the paths the Go code uses. They are written to a controller by `Upstream.SyncSnapshotSchedule` and removed by it when `cargoship.etcd.snapshot.enabled` goes false. The script is the same bytes on every host; the directory and the retention count are in `/etc/cargoship/etcd-snapshot.conf`, which the script sources.
- **The schedule is cron, and cargoship converts it.** `CronToCalendar` turns `cargoship.etcd.snapshot.schedule` into the systemd calendar expression the timer takes, and refuses what it cannot convert faithfully. Cron was chosen over systemd's own syntax so that the same key can configure K3s and RKE2, which read cron themselves.
- **The values are validated in Go**, by `SnapshotSchedule.Validate`. A package's schema may be looser than the example's, or missing, and these values end up in a file a root shell sources and in a systemd unit.
- **`.cargoship` is a key cargoship reads.** `CargoshipValues` in `types/distrocfg/snapshot_schedule.go` is the list of what it knows under it, and `ParseSnapshotSchedule` reads `enabled`, `dir`, `schedule` and `retention` from `cargoship.etcd.snapshot` through it. That makes them a contract between a package and the binary, where before they were a convention inside one template. Renaming one breaks every package that set it.
- **A key under `.cargoship` this version does not know is warned about, not refused.** `UnknownCargoshipValues` lists them by full path, and `action.NewManager` logs each one and carries on - on every command that loads a package, once a run - so a package built for a newer cargoship still installs on an older one. A misspelt key is indistinguishable from a newer one and gets the same warning; a package's own schema catches the typo only if it closes the block.
- **The known keys have a generated schema, merged at build.** `schema/package-values-schema.json` is reflected from `distrocfg.Values`, open at every level and without `$ref`, and `layout.LoadValues` checks a package's resolved values against it after the package's own schema, at build and at install. It refuses a bad value for a known key and passes an unknown key, so the warning stays the default. The patterns for `dir` and `schedule` are constants beside `SnapshotSchedule`, which `Validate` checks and `JSONSchemaExtend` writes into the schema, and the upstream example's `cargoship` block is rendered from the same document. `distro.strict_values`, or `--strict-values` on `apply`, `dev apply`, `prepare` and `engine-config-sync`, turns the warning into a refusal in `action.NewManager`, before any phase runs.
- **The example's `cargoship` block is open.** The upstream example's `values.schema.json` closes its root and leaves the `cargoship` subtree open at every level, as generated, so that a package built for a newer cargoship installs on an older one, and a cluster can set a key the package's schema does not list. The cost is that a misspelt key such as `cargoship.etcd.snapshot.enabeld` no longer fails the example's build: the warning at install catches it, or strict values refuse it.
- **A package that declares no `cargoship.etcd.snapshot` values is left alone.** Nothing is written and nothing is removed.
- **`cargoship reset` removes the four files and keeps the snapshot directory.**

## What follows from it

- **A fix to the script ships with the binary**, not by rebuilding packages. The other side of that: a host keeps the script written by the last cargoship that ran `apply` against it, so upgrading the binary alone changes nothing on the fleet.
- **A package author cannot change the units.** An operator who needs a different unit setting uses a systemd drop-in.
- **`etcdctl` and `etcdutl` stay in the package.** They have to match the etcd the package installs, and kubeadm pins that per Kubernetes version, so the package is the right owner. They are still gated on `cargoship.etcd.snapshot.enabled`, and like any gated file they are not removed when it goes false.
- **fapolicyd needs telling.** `PrepareFapolicy` writes an allow rule for every file a package marks executable, and the script is no longer one of those, so the phase adds the script's path itself when the schedule is enabled.
- **The rule this breaks is a narrow one.** Cargoship still does not own files a package could own without consequence - `example/kube-vip` stays where it is. The line is a file cargoship itself executes or enables by name.

## Timeline

| When       | What                                                                                                                                                                                                                           |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| #912       | The issue asks for upstream snapshots on by default, shipped as "a systemd timer or CronJob in its managed files", and calls it "arguably zero Go"                                                                             |
| 2026-12-31 | Planning pass. The owner decides: a systemd timer and not a CronJob, so it runs with the API server down; binaries on the host, so a restore works with etcd stopped; opt-in, not default-on                                   |
| 2026-12-31 | First build finds package files cannot carry inline content, so the units and script become files under `example/etcd-snapshot/`, and finds the `when` gate cannot remove the timer                                            |
| 2026-12-31 | That version passes the upstream walk on Incus, on one controller and on three, and is opened as #1560 to #1565                                                                                                                |
| 2026-12-31 | Reviewing #1560, the owner asks whether running a package's script as root is a concern. The three points above are the answer                                                                                                 |
| 2026-12-31 | The owner decides the script, the service and the timer all move into the binary. #1560 is reworked in place, before release, so no package in the field carries the old files                                                 |
| 2026-12-31 | The owner asks for the script and the units to be files the binary embeds, not Go strings, so they can be read and audited without reading Go                                                                                  |
| 2026-12-31 | The owner chooses cron for the snapshot schedule, converted to a systemd expression for upstream, so that one key can later serve K3s and RKE2, which read cron themselves                                                     |
| 2026-12-31 | The owner moves the values from `etcdSnapshot` to `cargoship.etcd.snapshot`, makes `.cargoship` the parent key for what cargoship reads itself, and asks that a key this version does not know be warned about and not refused |
| 2026-12-31 | The owner asks for the known keys to have a schema generated from the Go structs, merged at build so a package need not copy it, with a strict option under `distro.strict_values` that refuses an unknown key                 |
| 2026-12-31 | The owner asks for `prepare` and `engine-config-sync` to honour `distro.strict_values` too, so every command that loads a package takes `--strict-values`                                                                      |
| 2026-12-31 | The owner chooses to leave the example's `cargoship` block open, so that a package built for a newer cargoship installs on an older one; a misspelt key is then caught at install, not at build                                |
| 2026-12-31 | The owner asks for every command that loads a package to warn about an unknown key, not `apply` alone, so the warning moves from the configure phase to `action.NewManager`                                                    |

## If you are thinking of reversing this

Moving the units back into a package brings back the first two problems above, and the third with them. What would have to be true first: cargoship would need a way to check that a unit it enables came from the package it is installing, and the on-demand command would need a package to check against. Neither exists.

Making the script configurable from a package is the same reversal by a smaller door. A new setting belongs under `cargoship.etcd.snapshot`, in `SnapshotSchedule`, with a check in `Validate`.
