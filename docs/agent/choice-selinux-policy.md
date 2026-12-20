# Why a package's SELinux policy is CIL, applied fatally, and removed from a record on the host

`spec.config.os.selinux` lets a Cargo package carry the SELinux policy its workload needs: CIL policy modules, booleans, and file context mappings. `pkg/phase/24_prepare_selinux_policy.go` applies it, and `pkg/phase/89_remove_selinux_policy.go` takes it back off. Several decisions in there are not recoverable from the code, and this is the record of them.

## CIL, not Type Enforcement source and not a compiled module

A policy can reach a host in three shapes, and only one of them fits a management node driving an air-gapped fleet.

Type Enforcement source -- the familiar `.te` and `.fc` pair -- has to be compiled on the host, with `checkmodule` and `semodule_package` out of `policycoreutils-devel` and `selinux-policy-devel`. Neither is on a minimal Enterprise Linux install, and neither is staged inside the package. Cargoship installs nothing on a host beyond what a phase uploads, so a feature whose first requirement is two development packages from a repository the host cannot reach is a feature that does not work on the fleet it was written for.

A compiled `.pp` module avoids the toolchain by moving the build off-host, and pays for it in portability: a binary module is bound to the policy version it was built against, so a package carrying one works on the hosts whose policy matches and fails on the rest. For a package that is built once and applied to whatever an operator has, that is the wrong trade.

CIL is what `semodule -i` accepts directly. No build tooling, no version binding, and it is plain text, so it lives in `distro.yaml` the way the fapolicyd rules already do and shows up in a review as the policy it is. The cost is that CIL is lower-level than `.te` and less pleasant to write by hand. That cost falls on the few packages that need a module at all, and booleans and file contexts -- which need no policy language whatsoever -- cover the common cases without it.

## Applying is fatal, removing is tolerant

The rule set in [`choice-unpinnable-hosts.md`](choice-unpinnable-hosts.md) is prerequisite against convenience: a failure that leaves the install impossible stops the run, and a failure that leaves it merely weaker warns. A policy written into `distro.yaml` by hand is the first kind. Nobody adds a CIL module or a `container_var_lib_t` mapping speculatively; it is there because the workload is denied without it. A host that quietly skipped it is an enforcing host running a workload whose policy is absent, and the operator finds out from an AVC denial somewhere downstream rather than from the phase that could have told them. So `semodule`, `setsebool` and `semanage` failures return, and the phase stops the run.

A host that cannot take a policy at all is a different question, and is filtered rather than failed -- `selinuxPolicyCapable` requires both SELinux enforcing and `semodule` present, the same shape as `PrepareFapolicy` filtering on the service running. A Debian host with no SELinux is not a failure to apply a policy; it is a host the policy was never about.

A module entry whose `selector.os` matches no entry for a host is the same question, asked per module, and gets the same answer: the host is skipped for that module with a warning, and the phase carries on. A selector is the package author saying which hosts a build of the module is for, so a host outside every entry of a name is a host that build was never about, exactly as a Debian host is for the whole policy. It is a warning rather than silence, and it is carried into the run's result and receipt through the phase's `Warnings`, because the other way to arrive there is a typo in an `id`, and an enforcing host running a workload without its module should be something an operator reads at the prompt rather than discovers from an AVC denial. Two entries of one name that could both match a host are refused at package creation instead, since which one won would otherwise depend on list order; the one overlap allowed is an entry naming a host's own `ID` beside one naming its family, where the `ID` wins. See [#1373](https://github.com/colonel-byte/cargoship/issues/1373).

Removal inverts both. `RemoveSelinuxPolicy` warns and carries on through every step. A reset has to be re-runnable, and the state it is undoing can legitimately be half gone -- a module an operator removed by hand, a context already deleted, a boolean already back at its default. Returning an error on the first absent thing would strand the host with the state file still claiming the policy is installed, which is worse than the inconsistency it was reporting.

## Reset reads a record on the host, because it has no package to read

A reset loads no distro package. `cmd/install_reset.go` builds its `phase.Manager` by hand precisely because there is nothing to load, and `Manager.Distro` is nil for the whole run. So the removal phase cannot ask `spec.config.os.selinux` what to remove: whatever it undoes, it has to learn from the host.

That is what `/var/lib/cargoship/selinux/cargoship-state.json` is for. The apply phase writes it before it changes anything, recording the modules and their priorities, the file context mappings, and -- the part that cannot be reconstructed any other way -- the value each boolean held beforehand. `getsebool` after the fact reports cargoship's own value, so without the record "unwind" could only mean guessing at a distribution default, and guessing wrong on a boolean is a security change made silently in the wrong direction. A boolean already present in the record keeps the value written the first time, so a second apply does not overwrite the host's original with cargoship's.

A host with no record is skipped. It has nothing cargoship applied, or it has a policy applied by something else, and neither is the removal phase's to touch.

## No command-line flag

The phase gates on two things only: what the hosts can take, and what the package asks for. There is no `--selinux-policy` flag, and this is deliberate rather than unfinished.

`apply` and `prepare` used to bind `-f/--fapolicyd`, and no phase read it -- `PrepareFapolicy` has no `Enabled` field and `PrepareOptions` has no fapolicyd member. That flag has since been removed rather than wired up, along with its config key, schema entry and Ansible parameter, for the reason this paragraph gives. `CHANGELOG.md` records the matching cleanup on the phase side, `drop the unused InstallFapolicy phase`. A flag is not one flag: it is `types/config.go`, `cmd/root.go`, `cmd/viper.go`, both `cmd/install_*.go` files, `internal/ansiblemod/params.go`, and the `DOCUMENTATION` block in both Ansible action plugins. Adding that surface for a toggle nothing threads through is how the dead `-f` happened. An operator who does not want the policy applied removes it from the package, which is where it is declared.

## Dry run

The phase is classified `DryRunSkip`, like `PrepareSelinux` and `PrepareFapolicy` beside it: a dry run reports it and does not run it. Its mutations are still wrapped in `GenericPhase.Wet`, which under that classification never executes, and the wrapping is there so the phase does not have to be rewritten if it ever declares a dry-run path. `Wet` now takes only that function: the host and message it also used to accept were never read, and the second function it would have run during a dry run was never passed by anybody, so the per-operation account they promised did not exist. A phase that wants to say what it would do says it through `ClassifyDryRun` and `DryRunNote`, once for the phase. Claiming `readOnly` would be wrong -- the phase changes hosts -- and a `DryRun()` that reported the commands it would run would have to re-derive the host filtering against live hosts to say anything true, which is work with no caller asking for it yet.

## `create` is a list of directories, not a boolean

A file context mapping labels nothing when its directory is not on the host yet, and `spec.config.os.files` runs after this phase, so `fileContexts[].create` names the directories to make and relabel first. It is an explicit list because a `create: true` would have cargoship reverse the path regular expression into one directory, and that only works for the `dir(/.*)?` shape: `/var/lib/rancher/k3s/data/[^/]*/bin` reverses to `/var/lib/rancher/k3s/data`, and a correctly escaped `/etc/cron\.daily(/.*)?` to `/etc/cron`. The package author already knows which directory they mean.

A relative, unclean or `/` entry, or a list beside a `fileType` other than `all` or `dir`, is refused at package creation and again in the phase, since a package can be built by something else. A directory the mapping would not label - one the anchored expression matches neither by itself nor as the parent of a child - is only warned about at package creation, which catches a distant ancestor such as `/var` as well as a typo. It is a warning because another module in the host's policy may label it, and SELinux compiles the expression as PCRE2 where Go uses RE2.

Only a directory cargoship just created is relabeled with `restorecon -R -F`. `-F` resets the whole context rather than the type alone, so forcing it over a directory already holding volume data would strip the MCS categories its pods wrote, on every apply; the relabel of what a mapping already covers therefore runs `restorecon -R`, and the forced form is kept for reset, where the mapping is gone and an unforced relabel leaves a customizable type such as `container_file_t` in place. The cost is that changing a mapping from one customizable type to another does not relabel existing content on a re-apply.

`RemoveSelinuxPolicy` does not delete these directories - a reset unwinds policy, not workload data. See [#1340](https://github.com/colonel-byte/cargoship/issues/1340).

## Uploads are relabeled at install, not in a phase of their own

A file takes its type from the directory it is created in and keeps it through a rename, so a binary install left the engine at `bin_t` under `/usr/local/bin` whatever a policy module on the host said about that path, and the engine started in `unconfined_service_t`. `installPackages` in `pkg/phase/04_node_restart.go` now runs `restorecon` over what the run placed, and it does so there rather than in a phase because there is no phase to put it in: an executable is staged as `<target>.tmp.<nonce>` and moved by the host's install closure, which the initialize and upgrade phases call one host at a time immediately before that host's engine starts. A phase before them would relabel a file that is not at its path yet, and a phase after them would relabel a file the engine has already been exec'd from.

It covers the paths the upload manifest recorded for the run, and the topmost directory of each chain `ensureDir` had to create, which is why that is recorded on the host's metadata. The directories descend with `-R` and nothing is forced, for the reason given under `create` above: an unforced relabel leaves a customizable type such as `container_file_t` and the MCS categories beside it alone, so descending into a directory the engine has since written to is safe.

Two things separate it from `PrepareSelinuxPolicy`. It is not gated on the package declaring `spec.config.os.selinux`, because the policy for these paths can come from a package cargoship did not install - `rke2-selinux` from a host image, say. And a failure warns rather than stops the run: the file is in place and labeled the way it was before this existed, which is the weaker-not-impossible half of the rule in [`choice-unpinnable-hosts.md`](choice-unpinnable-hosts.md). See [#1372](https://github.com/colonel-byte/cargoship/issues/1372).

A file entry's `symlinks` are covered because `linkFile` records each link in the upload manifest beside its target, which is also what lets an uninstall remove it. Before [#1375](https://github.com/colonel-byte/cargoship/issues/1375) the field was accepted and nothing created the links.
