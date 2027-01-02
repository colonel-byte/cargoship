# Why there is an etcd restore command after all

`cargoship etcd-snapshot restore` restores an etcd snapshot on one controller, in place. [#912](https://github.com/colonel-byte/cargoship/issues/912), which asked for etcd snapshots, said restore should be a runbook under `docs/` and not a phase. This records why that was reversed, and the limits that made reversing it acceptable.

## What the issue said

> A wrong automated restore, run once every few years under maximum stress, is worse than a correct manual one.

The objection was specific. A restore command looked like three orchestrations, one per engine, two of which delete data as a required step: K3s and RKE2 need `server/db` removed on every server but one, and upstream needs `etcdutl snapshot restore` run once per member with a shared `--initial-cluster`.

## What changed

The owner decided on 2027-01-01 to add the command, with three conditions. Each one answers part of the objection.

- **It restores one member and stops.** `--cluster-reset-restore-path` on K3s and RKE2 already leaves a cluster of one member, and `etcdutl snapshot restore` can do the same on upstream with an `--initial-cluster` of one. So the three orchestrations become one: stop etcd on every controller, restore on the controller that holds the file, start it. Bringing the other controllers back is `cargoship reset --target-hosts` followed by `cargoship apply`, which existed already and which the command prints. Nothing in the restore deletes data: upstream's data directory is renamed, and the engines keep their own copy.
- **It is marked experimental everywhere an operator meets it.** The command's help, the guide, the README and the Ansible module all say to follow the engine's own restore documentation for a production cluster. The reasoning in the issue still holds for a cluster that matters, and the wording is there so that nobody reads the command's existence as a claim that it does not.
- **It does nothing without `--confirm`.** `save` has no confirmation because running it is one. A restore replaces the cluster's whole state, so it takes the same gate `reset` does and exits with code 4 without it. The Ansible module goes further than the other modules, which treat the task as the confirmation, and requires `confirm: true` as a parameter.

## What it does not do, on purpose

- **Rebuilt hosts.** The command needs hosts that exist and answer SSH, with the engine installed and the snapshot on one of them. Restoring onto new hosts also needs the server token on K3s and RKE2 and the cluster's certificates on upstream, which is a different and larger feature. That case stays with the engine's documentation.
- **The rejoin.** Driving the reset and the apply from inside the restore would mean loading a package and running the whole install path with the cluster half up. It was left out so that the part most likely to fail is a step the operator starts, having looked at the restored cluster first. It can be added later without changing what the command does today.
- **Moving a snapshot between hosts.** A snapshot holds every Secret in the cluster. Restoring on the controller that already holds the file means it never crosses the management node.
- **k0s.** It has no snapshot support yet; see [#1559](https://github.com/colonel-byte/cargoship/issues/1559).

## Where it lives

- `Restorer` in [`types/distrocfg/interface.go`](../../types/distrocfg/interface.go) is the optional interface: `CheckSnapshot`, `StopDatastore` and `RestoreSnapshot`.
- The upstream scripts are [`stop-datastore.sh` and `restore-member.sh`](../../types/distrocfg/etcd-snapshot), embedded files for the reason [choice-etcd-snapshot-ownership](choice-etcd-snapshot-ownership.md) gives.
- `EtcdRestore` in [`pkg/phase/83_etcd_restore.go`](../../pkg/phase/83_etcd_restore.go) is the one phase, and it takes the cluster lock where a save does not.

## Before reversing this

Removing the experimental wording, or making the command drive the rejoin, both need the same evidence: restore drills on real fleets of each engine, with more than one controller, that a person has read the results of. `CARGOSHIP_E2E_ETCD_RESTORE=1` runs one at the end of the apply walk, see [e2e-tests](../dev/e2e-tests.md).
