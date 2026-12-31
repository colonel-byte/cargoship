# Why stale engine files are found from a record rather than a listing

When a cluster configuration stops asking for a file - a registry is dropped, a chart is no longer configured - cargoship removes it from every node. `StaleFiles` (`types/distrocfg/managed_files.go`) decides which files those are by reading the `managedFiles` list in `/etc/cargoship/distro-release.json`, which every sync writes, and taking away what the current configuration still wants. It does not look at what the directories hold.

## What it replaced

It used to list each of the distro's `ManagedDirs` and treat every file in one as cargoship's, narrowed by a glob where the engine shares the directory. [choice-managed-manifest-glob](choice-managed-manifest-glob.md) argues for that and against a record. Two things it relied on were not true:

- **The listing never ran.** It was guarded by `Host.FileExist`, which is `test -f` and so false for a directory. Nothing was pruned on any host. The unit tests replaced the listing with a stub, so they passed.
- **The directories are not only cargoship's.** `/etc/cargoship` was pruned with no glob, and the nftables backend keeps the node's live ruleset there. In the manifest directory, `*-config.yaml` also matches `rke2-cilium-config.yaml`, which is the name RKE2's own documentation gives a `HelmChartConfig` an operator writes by hand. Repairing the guard alone would have deleted both.

It also never covered `registries.yaml`, which sits in the engine's config directory rather than a managed one. Dropping the last registry left the file on every node with its credentials in it.

## What follows from it

- **The removal comes before the write.** Writing the desired files replaces the record, so a removal after it has nothing to compare against.
- **A file cargoship did not write is never removed**, whatever it is called and wherever it is. The one case left is a file an operator put at a path cargoship also writes to: cargoship overwrites it while it wants that path, and records it as its own.
- **A node with no record, or one that does not parse, is left alone.** Its first sync writes a record, and pruning starts from the one after. A file orphaned before then is not found.

- **On `upstream`, `/etc/kubernetes/audit.yaml` and `pss.yaml` are never removed.** kubeadm writes the API server's flags and mounts once, at `kubeadm init`, and cargoship does not change them afterwards. The mounts are `hostPath` with `type: File`, so removing either file leaves an API server that runs until its next restart and then does not start on any controller. Dropping `engine.audit` or `engine.podSecurity` from an `upstream` package therefore leaves the old policy in force.

- **On RKE2 and k0s, `engine-config-sync` refuses to remove `audit.yaml` or `pss.yaml` while the engine's config names it.** `config.yaml` and `k0s.yaml` are written by the configure phase, which only `apply` runs, so the sync would restart the engine onto a config that points at a file it just deleted. RKE2 did not start again after that. `apply` rewrites the config first and is not refused.

`ManagedDirs` stays, for the uninstall: it names the directories that go whole when the engine does.
