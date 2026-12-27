# SELinux Policy Guide

A Cargo package can carry the SELinux policy its workload needs, under `spec.config.os.selinux` in the distro definition. Cargoship applies it during `cargoship prepare` and `cargoship apply`, before any file is uploaded, and `cargoship reset` takes it back off. There is no flag for it: a package that declares a policy gets it applied, and an operator who does not want it removes it from the definition.

The block has three parts, and every one of them is optional:

```yaml
spec:
  config:
    os:
      selinux:
        modules:
          - name: engine-local
            cil: |
              (allow container_t self (capability (sys_admin)))
        booleans:
          container_manage_cgroup: true
        fileContexts:
          - path: /var/lib/local-path(/.*)?
            type: container_file_t
```

## Which hosts take a policy

A host takes the policy when both of these hold:

- SELinux is in enforcing mode, which cargoship reads from `getenforce`.
- `semodule` is on the host.

Every other host is left alone and is not a failure. A Debian host with no SELinux, or a host in permissive mode, is a host the policy was never about. The phase is skipped entirely when no host qualifies or when the package declares no policy.

On a host that qualifies, applying is fatal: a module that does not link, a boolean the host does not define, or a mapping `semanage` rejects stops the run. A policy is in a definition because the workload is denied without it, so a host that silently skipped it would fail later and further from the cause.

A dry run reports the phase and does not run it.

## Modules

A module is a piece of policy `semodule -i` installs. It is either written inline as CIL, the form that needs no build tooling anywhere, or fetched from a `source` - see [Loading a module from a source](#loading-a-module-from-a-source). An entry sets exactly one of `cil` and `source`. The inline form:

```yaml
modules:
  - name: engine-local
    priority: 400
    cil: |
      (allow container_t self (capability (sys_admin)))
```

| Key        | Meaning                                                                                                                                          |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `name`     | Names the module to `semodule`, and the file cargoship writes. Letters, digits, `_` and `-`.                                                     |
| `cil`      | The policy source, inline. Set this or `source`, not both.                                                                                       |
| `source`   | Where to fetch a `.cil` or `.pp` module from when the package is created. See [Loading a module from a source](#loading-a-module-from-a-source). |
| `priority` | The `semodule` priority. Defaults to `400`, above the distribution policy's `100`, so the module overrides it.                                   |
| `selector` | Narrows the module to the hosts it was built for. See [Selecting a module by operating system](#selecting-a-module-by-operating-system).         |

Cargoship writes each inline module to `/var/lib/cargoship/selinux/<name>.cil` on the host and installs it from there. A module whose file already matches and which `semodule` already lists is left alone, so a second apply changes nothing. Modules go on before booleans and file contexts, because a module can define the type a file context refers to.

A module cargoship installed on a host and no longer finds for it is removed on the next apply: `semodule -r` at the priority it was installed with, and its file deleted. That covers a module dropped from the package, one whose `selector` stopped matching the host, and one whose `priority` changed, which is removed at the old priority and installed at the new one. It goes by the record described under [What reset undoes](#what-reset-undoes), so a module nothing recorded - one installed by hand, or by an RPM - is never touched.

## Selecting a module by operating system

SELinux policy is the part of a package most likely to differ between operating systems, because a module links against the base policy of the host it is installed on. `selector.os` says which hosts an entry is for:

```yaml
modules:
  - name: engine
    cil: |
      (allow container_t self (capability (sys_admin)))
    selector:
      os:
        - id: rhel
          major: 9
  - name: engine
    cil: |
      (allow container_t self (capability (sys_admin sys_resource)))
    selector:
      os:
        - id: rhel
          major: 10
```

An entry applies to a host when any of its `os` items matches. An item matches like this:

- `id` is compared with the `ID` in the host's `/etc/os-release` first, then with each word of its `ID_LIKE` in order. So `id: rhel` also covers Rocky Linux and AlmaLinux, whose `ID_LIKE` names `rhel`, without listing them.
- `major` is compared with the part of the host's `VERSION_ID` before the first dot. An item without `major` matches every version.

An entry with no selector applies to every host that takes a policy, which is how a module behaves when the key is left out.

Several entries may share a `name`, so that one module has a build per operating system. Which one a host gets is decided by how specifically it matches: an entry naming the host's own `ID` wins over one naming a word of its `ID_LIKE`, and an earlier `ID_LIKE` word wins over a later one. That makes this pair legal, with a Rocky Linux host taking the second entry and every other Enterprise Linux host the first:

```yaml
modules:
  - name: engine
    cil: |
      (allow container_t self (capability (sys_admin)))
    selector:
      os:
        - id: rhel
  - name: engine
    cil: |
      (allow container_t self (capability (sys_admin sys_resource)))
    selector:
      os:
        - id: rocky
```

`cargoship create` refuses entries of one name that could both match a host at the same rank, because nothing would then decide between them:

| Two entries named the same, where                                | Result                                                               |
| ---------------------------------------------------------------- | -------------------------------------------------------------------- |
| both select the same `id` and the same `major`                   | refused: `two entries select os "rhel" for the same version`         |
| both select the same `id` and either one leaves `major` out      | refused, with the same message                                       |
| either one has no selector                                       | refused: `is listed more than once, so every entry needs a selector` |
| they select the same `id` with different `major` values          | accepted                                                             |
| they select different `id` values, such as `rhel` beside `rocky` | accepted                                                             |

### When no entry matches a host

A host that no entry of a given name matches is skipped for that module. The phase carries on, the other modules, the booleans and the file contexts still apply, and the skip is reported twice: logged as a warning when it happens, and carried in the run's result and its receipt as `selinux module <name> skipped, no entry matches <id> <version>`.

It is a warning rather than a failure because a selector is the package saying which hosts a build is for. Read the warning all the same: a mistyped `id` produces exactly this, and leaves an enforcing host running the workload without its module.

## Loading a module from a source

Inline CIL suits a module written for the package. Policy that already exists as a published artifact - the usual case for an engine, whose policy project ships a compiled `.pp` - can be named instead of pasted:

```yaml
modules:
  - name: rke2
    source: https://example.com/releases/v1.2.3/engine-selinux.tar.gz
    extractPath: selinux/el9/rke2.pp
    shasum: 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
    selector:
      os:
        - id: rhel
          major: 9
  - name: storage-local
    source: policy/storage-local.cil
```

The fields mean what they mean on a `spec.config.os.files` entry:

| Key           | Meaning                                                                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `source`      | A path relative to the definition, an `http://` or `https://` URL, or an `oci://` reference. The file it resolves to must end in `.cil` or `.pp`. |
| `extractPath` | The member to take out of a source that is an archive or an RPM package.                                                                          |
| `layer`       | Which layer of an `oci://` source to take, by its `org.opencontainers.image.title` annotation.                                                    |
| `shasum`      | The sha256 the fetched file must have. Package creation fails on a mismatch.                                                                      |

The module is fetched by `cargoship create` and carried in the package, so an air-gapped apply needs nothing the package does not hold. `--file-override`, `--registry-override` and a content store apply to a module source as they do to a file source.

### Taking a module out of an RPM

Engine policy is usually published as an RPM per operating system release. A source whose name ends in `.rpm` is read as one, and `extractPath` names a file in its payload, without the leading `/`:

```yaml
modules:
  - name: k3s
    source: https://github.com/k3s-io/k3s-selinux/releases/download/v1.6.stable.1/k3s-selinux-1.6-1.el9.noarch.rpm
    extractPath: usr/share/selinux/packages/k3s.pp
    selector:
      os:
        - id: rhel
          major: 9
```

Only the file is taken. The package's scriptlets are not run and its dependencies are not checked, so a host still needs whatever the RPM requires - `container-selinux`, for an engine's policy - or `semodule` refuses the module. The same works for a `spec.config.files` or `spec.config.os.files` entry.

### `.cil` or `.pp`

`semodule -i` takes either and decides which by extension, so cargoship keeps the extension the source came with: the file on the host is `/var/lib/cargoship/selinux/<name>.cil` or `<name>.pp`. The extension is read from `extractPath` when it is set, otherwise from `layer`, otherwise from `source`. A source that names neither kind of file - an archive with no `extractPath`, or an `oci://` reference with no `layer` - is refused at package creation with `must name a .cil or .pp file`.

Two things are different about a `.pp`:

- **It is bound to the policy it was built against.** A compiled module links on the hosts whose base policy matches and fails on the rest, and a failure to install is fatal. Give every `.pp` entry a `selector`, with one entry per operating system release the package supports, unless the package is for exactly one. Cargoship does not check beforehand that the host has what the module links against. When `semodule` refuses a compiled module, the error cargoship reports ends by naming the usual causes: a missing base policy such as `container-selinux`, or a module format the host's `semodule` cannot read.
- **It is written in a module format the host has to be new enough to read.** `checkmodule` defaults to the newest format it knows, and an older `semodule` refuses that outright: a module built on a current Fedora loads on Enterprise Linux 10 and fails on Enterprise Linux 9 with `Child process /usr/libexec/selinux/hll/pp failed`. Build on the oldest release the module is for, or pass `checkmodule -c <version>`; format 19 loads on both. A policy project's published per-release builds already do this.
- **`name` must be the module's own name.** `semodule` names a CIL module after its file, but reads a compiled module's name from inside the `.pp`. Cargoship checks after installing a `.pp` that the module is listed under the entry's `name`. If it is not, cargoship removes the module it just installed, under the name it actually has, and fails the phase naming it - a module installed under a name nothing recorded is one a reset would never remove.

### How a sourced module is compared

A sourced module is compared by sha256 rather than by content: when the file on the host has the digest of the file in the package and `semodule` lists the module, nothing is done. The state file records each module's file name and digest beside its priority.

### Limits of an `oci://` source

- A multi-platform artifact needs no architecture named. Policy is not architecture-specific, so a module has no `selector.arch` and is treated as [`noarch`](multi-architecture.md#files-that-are-the-same-on-every-architecture): `create` reads the module from each of the package's architectures the artifact offers, and fails when they differ. An artifact offering none of them is read from its first platform by name.
- The reference is not rewritten to its digest in the packaged definition the way a file entry's is. What was fetched is still recorded under `build.fileSources`.

## Booleans

`booleans` maps a boolean name to the value cargoship sets persistently, with `setsebool -P`:

```yaml
booleans:
  container_manage_cgroup: true
  virt_use_nfs: false
```

Before changing anything, cargoship records the value each boolean held on the host, so a reset can put it back. A boolean the host does not define fails the phase.

A boolean an earlier apply set and the package no longer lists is put back to that recorded value on the next apply, and dropped from the record.

## File contexts

`fileContexts` adds file context mappings with `semanage fcontext`, then relabels what they cover with `restorecon`:

```yaml
fileContexts:
  - path: /var/lib/local-path(/.*)?
    type: container_file_t
    create:
      - /var/lib/local-path
  - path: /etc/kubernetes/admin\.conf
    type: container_file_t
    fileType: file
```

| Key        | Meaning                                                                                                                        |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------ |
| `path`     | The path regular expression the mapping applies to.                                                                            |
| `type`     | The SELinux type matching paths are labeled with.                                                                              |
| `fileType` | Restricts the mapping to one kind of object: `all` (the default), `file`, `dir`, `symlink`, `pipe`, `socket`, `block`, `char`. |
| `create`   | Directories cargoship creates if they are missing, mode `0755`, and labels. It needs `fileType` to be `all` or `dir`.          |

A file context needs `semanage` on the host; cargoship does not install it.

A mapping labels nothing when its directory does not exist yet, and the package's files are uploaded after this phase. `create` closes that gap: list the directories that must carry the type before anything is written beneath them. Each entry must be a clean absolute path other than `/`. `cargoship create` warns when a listed directory is not matched by the mapping's own `path`, since it would then be created and left unlabeled.

A directory cargoship has just created is relabeled with `restorecon -R -F`. Everything else a mapping covers is relabeled with `restorecon -R`, without `-F`, so that live volume data keeps the MCS categories its pods wrote.

A mapping an earlier apply added and the package no longer declares is deleted on the next apply, and what it covered is relabeled with `restorecon -R`. That relabel is not forced either, for the same reason, so files already carrying a customizable type such as `container_file_t` keep it until a reset or a relabel by hand; new files get the policy's default. A mapping whose `type` changed is modified in place rather than removed.

## Labels on uploaded files and symlinks

A file takes its SELinux type from the directory it is created in and keeps it when it is renamed, so a file cargoship uploads does not get the type the host's policy holds for its path by landing there. An engine binary staged under `/usr/local/bin` stays `bin_t` whatever a policy module says about it, and the engine then starts in the wrong domain.

So on a host that takes a policy, cargoship relabels what a run placed, with `restorecon -i -R`, once each host's files are at their final paths and before its engine starts. There is nothing to declare for it:

- It covers every file the run uploaded, every symlink a file entry's `symlinks` created, and the topmost directory cargoship had to create to hold one of them, descending into it.
- It is not forced. Without `-F` a relabel changes the type and leaves the rest of the context alone, so data carrying MCS categories its pods wrote keeps them.
- A failure is a warning, not an error. The files keep the type of their directory, and the run carries on.

The relabel applies the policy the host has at that moment, which is why modules and file contexts go on first. A path no module or mapping covers is relabeled to the default for its directory, which is what it already had.

A symlink carries a label of its own, apart from its target's, and is relabeled as itself. A link at a path that already exists and is not a symlink is refused rather than replaced, and the upload fails naming it.

## What reset undoes

`cargoship reset` loads no package, so it cannot read `spec.config.os.selinux`. It works from a record the apply left on each host, at `/var/lib/cargoship/selinux/cargoship-state.json`, which lists the modules installed on that host with their priorities, the file context mappings added, and the value each boolean held beforehand.

From that record, reset:

- deletes each file context mapping and relabels the paths it covered back to the policy's default
- sets each boolean back to the value the host held before cargoship changed it
- removes each module, and the `.cil` or `.pp` file cargoship wrote for it
- deletes the record

Because the record is written per host from the entries that host's operating system selected, reset removes what was installed there and nothing else. A host with no record is skipped. Removal warns and carries on rather than stopping, so a reset can be run again after a module or mapping was already removed by hand.

Reset does not delete the directories a `create` list made. They may hold workload data, and a reset unwinds policy rather than data.
