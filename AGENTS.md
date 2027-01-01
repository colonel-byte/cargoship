# Legal

- All contributions to this repository must be compatible with the Apache 2.0 license.
- Specifically (but not limited to), contributions cannot include code licensed under the terms of the GPL, AGPL or LGPL licenses.
- Only human beings are allowed to sign the Developer Certificate of Ownership (DCO / Signed-off-by).
- Only human beings can ever be credited within commit messages.

# Formatting

- Code comments should be no longer than one line, unless they are required to cover complex unintuitive logic.

## Shell that runs on a host is readable at a glance

Cargoship runs these scripts on somebody's hosts, usually as root, so a reviewer has to be able to tell what one does from a quick read.

- Write anything longer than a simple command as a multi-line raw string, one statement per line, not a one-liner chained with `;` and `&&`.
- Give variables real names: `process_dir`, not `p`.
- Say in a comment what each non-obvious step does and why, and whether the script changes anything on the host. This is the complex logic the one-line comment rule above makes an exception for.

`findProcesses` in [`types/os/linux/package_manager.go`](types/os/linux/package_manager.go) is an example.

# Working in this repository

Cargoship is a Go CLI for building offline Kubernetes distro packages (K3s, RKE2, and upstream Kubernetes through kubeadm) and for running the whole cluster lifecycle - `prepare`, `apply`, `kube-config`, `reset` - against target hosts over SSH. It also ships as an Ansible collection, `colonel_byte.cargoship`, so the same phases run as playbook tasks. See [`README.md`](README.md) for the full pitch, and [`docs/dev/e2e-tests.md`](docs/dev/e2e-tests.md) / [`docs/dev/e2e-phase-tests.md`](docs/dev/e2e-phase-tests.md) for how the phase model is exercised end to end. An OpenTofu provider drives the same phases from [`colonel-byte/terraform-provider-cargoship`](https://github.com/colonel-byte/terraform-provider-cargoship), which consumes this module as a library; see [`docs/agent/choice-tofu-provider-removal.md`](docs/agent/choice-tofu-provider-removal.md) for what moved and what stayed.

It runs from a management node, not on the hosts it manages: cargoship opens the SSH connections itself, and the management node is typically air-gapped, staged with everything it needs (including a vendored `vendor/` tree) ahead of time. Nothing is installed on the target hosts beyond what a phase explicitly uploads.

## Layout

| Path                              | What lives there                                                                                                                                                                                                                             |
| --------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/`                            | Cobra commands, and `cmd/cargoship`, the released binary's `main`. The root `main.go` is a `go run .` convenience; see its package comment                                                                                                   |
| `pkg/`                            | Packages usable from anywhere in the module                                                                                                                                                                                                  |
| `internal/`                       | Go packages private to this module - `ansiblemod`, `ansibleinv`, `clustercfg`, `cfg`, `dns`, `heartbeat`, `logging`, `receipt`                                                                                                               |
| `fuzz/`                           | Fuzz targets - see [`fuzz/AGENTS.md`](fuzz/AGENTS.md)                                                                                                                                                                                        |
| `config/lang/`                    | User-facing command strings - see [`config/lang/AGENTS.md`](config/lang/AGENTS.md)                                                                                                                                                           |
| `test/`                           | The shared e2e harness - the fleet bring-up in `microvm/`, and the helpers in the root `test` package. Importable, because the provider's suite consumes it from another module                                                              |
| `test/e2e/`                       | The end-to-end suites: `cluster/` (needs a bootloose cluster) and `noncluster/` (misc/package commands, plus `testdata/` fixtures)                                                                                                           |
| `magefiles/`                      | The mage task runner's source - build, test, and generate targets. See [`magefiles/AGENTS.md`](magefiles/AGENTS.md) and [`docs/dev/mage.md`](docs/dev/mage.md)                                                                               |
| `docs/`                           | The mdBook source. Eight subpaths are generated and must not be hand-edited - see [`docs/AGENTS.md`](docs/AGENTS.md)                                                                                                                         |
| `docs/agent/choice-*.md`          | Records of non-obvious decisions and the tradeoffs behind them - read before reversing one                                                                                                                                                   |
| `ansible/colonel_byte/cargoship/` | The Ansible collection: action plugins, modules, roles                                                                                                                                                                                       |
| `example/`                        | Generated example packages - see [`example/AGENTS.md`](example/AGENTS.md)                                                                                                                                                                    |
| `schema/`                         | Generated JSON schemas for the YAML configs, from `mage generate:schema`                                                                                                                                                                     |
| `thirdparty-src/`                 | Pinned upstream k3s/RKE2 source, pulled by `mage generate:pullEngineSource`                                                                                                                                                                  |

Several directories carry their own `AGENTS.md` with rules specific to that directory. Check the closest one before editing. Keep this table in sync when adding or removing one -- add a row for a new `AGENTS.md` and a `CLAUDE.md` symlink beside it (`ln -s AGENTS.md CLAUDE.md`), and remove both when the file goes away.

| `AGENTS.md`                                                                            | Covers                                                                                                              |
| -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| [`docs/AGENTS.md`](docs/AGENTS.md)                                                     | Markdown formatting, generated pages                                                                                |
| [`.github/AGENTS.md`](.github/AGENTS.md)                                               | Scorecard-safe workflow changes, PR description format                                                              |
| [`test/AGENTS.md`](test/AGENTS.md)                                                     | What the three e2e backends do and do not cover, and which one to reach for                                         |
| [`test/e2e/AGENTS.md`](test/e2e/AGENTS.md)                                             | Fixtures belong in files, not Go string constants                                                                   |
| [`example/AGENTS.md`](example/AGENTS.md)                                               | Generated versus hand-written                                                                                       |
| [`ansible/AGENTS.md`](ansible/AGENTS.md)                                               | Markdown/string formatting rules that feed generated docs                                                           |
| [`ansible/colonel_byte/cargoship/AGENTS.md`](ansible/colonel_byte/cargoship/AGENTS.md) | Scope of the Ansible collection: drives cargoship from the management node, does not configure fleet hosts directly |
| [`config/lang/AGENTS.md`](config/lang/AGENTS.md)                                       | String formatting rules that feed generated docs; why help names a guide by its published URL                       |
| [`fuzz/AGENTS.md`](fuzz/AGENTS.md)                                                     | Don't name two `Fuzz*` functions where one is a prefix of the other                                                 |
| [`magefiles/AGENTS.md`](magefiles/AGENTS.md)                                           | Mage target layout and structure rules; how pinned versions, digests, and checksums are kept current                |

`CLAUDE.md` in the repository root is a symlink to this file, so a Claude Code session started there loads these rules without being asked. Each directory in the table above carries the same symlink beside its `AGENTS.md`, which is what makes Claude Code load that file when it first reads or edits something in the directory - with a root `CLAUDE.md` present it does not pick up a bare nested `AGENTS.md` at all. That load is on demand and tied to a file tool: a change made purely through a shell command does not trigger it, and other agents may not load nested files either. So do not treat "nothing was loaded for me" as "there are no rules here", and do not grep a rules file for the one thing you thought to ask about. If the closest `AGENTS.md` is not already in context, open it and read it before writing anything in that directory.

## Building and testing

Build and test targets run through mage, not a Makefile. `magefiles/` itself does not build with a plain `go build` - it needs mage's special build tag - so drive it through the `mage` CLI or `go run ./magefiles/core <namespace>:<target>`. The latter form needs only the Go toolchain and works on a host with no `mage` binary installed, except that `generate:document` calls `mage` itself unless `CARGOSHIP_MAGE_DOCS_CHILD=1 CARGOSHIP_CONFIG=hack/config.yaml` is set; it's what CI and pre-commit hooks use.

```sh
mage build:binary                           # build for this host's OS/arch
mage test:endToEndNonCluster                # misc/package suites, no cluster needed
mage test:endToEndCluster                   # install suite, needs Docker + bootloose
go run ./magefiles/core generate:document   # regenerate docs/commands, docs/phases, docs/schema, docs/ansible, docs/index.md, docs/security.md, docs/SUMMARY.md
```

See [`docs/dev/mage.md`](docs/dev/mage.md) for the full namespace reference (`Build`, `Dev`, `Test`, `Generate`) and what each target reads and writes.

Plain Go commands work for anything mage doesn't wrap - `go build ./...`, `go vet ./...`, `go test ./api/... ./cmd/... ./config/... ./fuzz/... ./internal/... ./pkg/... ./types/...` - but exclude `./magefiles/...` from those, since it fails a bare build for the reason above.

Never run `go test ./...` (or any of the paths above) without `-short`. Without it, the suite pulls in the full e2e tests, including the cluster suite that needs Docker + bootloose. Always pass `-short`, or use the mage targets above which scope things correctly.

### The binary has a size budget

`cargoship` is carried onto air-gapped networks by hand. It crosses on removable media, through a one-way diode, or over a link metered by the hour, and it is staged alongside the distro packages, the container images and everything else the management node needs before it is disconnected. Every mebibyte is one somebody physically moves, often repeatedly, often without a resumable transfer.

So the binary has a budget, and it is a design constraint rather than a nice-to-have:

| Size (MiB, `mage build:binary`, linux/amd64) | What it means                                                                                            |
| -------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| **50-60**                                    | The target. Comfortable to carry, and the range to aim for when weighing a dependency.                   |
| 60-100                                       | Acceptable, and worth a look. Something large is linked; find out what before adding more.               |
| **over 100**                                 | **Warn, and say so in the change.** Not a hard failure, but a number nobody should discover by accident. |

There is no enforced limit, and this is deliberate: a hard gate in CI would get raised the first time it blocked something urgent, and the useful behaviour is a human noticing rather than a threshold being edited. What is expected is that a change which moves the binary materially says so, with a measured before and after.

It was **100.71 MiB** as of `f3678071b` and **39.48 MiB** once the trim in [#846](https://github.com/colonel-byte/cargoship/issues/846) landed, which records where the 61 MiB went and what is left. It measured **43.19 MiB** as of `95211e50f`, with go 1.27.5 - a figure to rebuild rather than quote, for the reason the section below gives. That history is the argument for the budget: nothing in it was a deliberate decision to ship a 100 MiB binary. It was four dependency trees carried for features unreachable from an air-gapped host - containerd's image exporter, the docker-socket image pull, cosign's cloud KMS and CLI command structs, and the Kubernetes typed clientset - each arriving transitively, none visible from the code that pulled it in.

Which is the practical rule: **the cost of a dependency is what it links, not what you call.** One import of a helper package for four symbols pulled `docker/cli` and the Docker daemon client; one typed Kubernetes client registered all 59 API groups; one `actions.Run` call linked `kubectl` and `kustomize`. Check with `go list -deps ./cmd/cargoship` before adding an import, and read the section below before quoting any number.

Note the units. These are **MiB** - what `ls`, `du` and `ls -la | awk '{$5/1048576}'` report - not decimal megabytes. The difference is about 5% at this size, which is enough to argue past each other over.

### The cluster suite runs on four backends, and they cover different things

`mage test:endToEndCluster` provisions privileged containers with bootloose. `CARGOSHIP_E2E_BACKEND=microvm` provisions Rocky virtual machines, which run the SELinux, fapolicyd and firewalld phases as the paths they are rather than as gates that correctly do nothing. `CARGOSHIP_E2E_BACKEND=incus` provisions mixed-family virtual machines on an Incus daemon, local or named by `INCUS_REMOTE` - real VMs and both OS families at once. `CARGOSHIP_E2E_BACKEND=inventory` runs against hosts that already exist and provisions nothing.

They are not interchangeable, and a walk that passed on one says less than it looks about the others:

- the **container** backend carries several OS families, so it is what exercises the family-routed branches, and it reports no SELinux, runs no fapolicyd and has no firewall of its own
- the **VM** backend runs one distribution and cannot reach the cluster API from the host, so every step that talks to Kubernetes skips there
- the **incus** backend covers both of those gaps, and on a remote daemon everything depends on this machine routing to the fleet's bridge addresses; it also has no upload-only musl node. `mage test:endToEndClusterLXC` runs it on system containers instead, which is quicker and covers no more of the host than the container backend does
- the **external** backend provisions nothing, so the join walk is skipped rather than failed

A result is only as good as the backend that produced it. Before reporting a suite run, check which steps **skipped** rather than only which failed - a skip on this suite usually means a capability the backend does not have, and reading a run with fifteen of them as a pass is the mistake this section exists to prevent. [`test/AGENTS.md`](test/AGENTS.md) has the per-backend detail and the gaps each one leaves.

None of them need elevation, and neither does inspecting one. The suite brings its fleet up and tears it down itself, and a whole run logs no `sudo`, no polkit and no `modprobe` - so read the run's own log to tell whether it is healthy. In particular **do not reach for `virsh`**: `virsh -c qemu:///system` goes through polkit and interrupts whoever is at the keyboard with an authentication prompt, to answer a question the log already answers. A fleet a killed run left behind comes down with `mage dev:vmDown -fleet=<name>` (`mage dev:incusDown` for an Incus one), which needs no prompt either.

### Measuring binary size means building the way a release does

Checking the budget above means producing a number that means something, which is easy to get wrong, because a plain `go build` of this repo is about 35% larger than the shipped artifact and the gap is not uniform: `CGO_ENABLED=0` alone accounts for most of it, and `-gcflags=all="-l"` for another 13%.

Read [`docs/dev/build-flags.md`](docs/dev/build-flags.md) before quoting a number. It documents every flag, why it is set, and what each one measured. The flags themselves live in `pkg/utils/build/utils.go` (`LDFlags`, `GCFLags`), which `magefiles/pkg/build/build.go` calls - so the one safe way to build a comparable binary is `mage build:binary`, and the one safe way to spell it by hand is to read those two functions rather than to remember them.

```sh
mage build:binary                        # the shipped flags, no remembering required
```

A size measured with different flags than the baseline it is compared against is worse than no measurement, because it looks like a result. Two further traps, both of which have produced wrong numbers in this repo:

- **Compare like with like, across the whole set.** Rebuild the baseline with the same flags in the same session rather than reusing a figure from a document or an earlier run. `docs/dev/build-flags.md` records a flag comparison at one point in history, not a size to diff against today; toolchain and dependency drift move the absolute number without anybody editing the file.
- **Vendor size is not binary size, and neither is module count.** Dropping a module from `go.mod` shrinks `vendor/` and the dependency surface whether or not the linker was keeping any of it. Removing `containerd/containerd/v2` deleted 5065 vendored lines and moved the binary by 30KB. Both facts are worth reporting; reporting the first as though it were the second is not. Use `go list -deps ./cmd/cargoship` to see what is actually linked, and attribute weight with `go mod why -vendor <pkg>`.

## Keeping `.gitattributes` in sync with the generators

Everything a generator writes is marked `linguist-generated` in [`.gitattributes`](.gitattributes), which is what collapses it in a GitHub diff and keeps it out of the repository's language statistics. A generated file that is not marked shows up as hand-written work in every review, and a thousand-line regenerated page buries the twenty lines that were actually written.

So a change to what a generator produces is a change to `.gitattributes` as well. That means all three of:

- **a new generator, or a new output path** - add the path. `mage generate:examples` writes `values.yaml` and `values.schema.json` beside each `distro.yaml`, so all three are marked; a pattern covering only the first leaves the other two looking hand-written.
- **a generator that writes into a new subdirectory** - widen the pattern rather than adding a sibling entry, where the directory depth is the only difference. `docs/ansible/**/module_*.md` covers a second collection's pages under `docs/ansible/<collection>/` without another line.
- **a generator removed, or its output moved** - delete the entry. A pattern matching nothing is not an error anybody sees.

Patterns are grouped by the mage target that writes them, with the target named in a comment, so the file reads as a list of what each generator owns.

Hand-written files inside a generated tree stay unmarked, and there are several: `docs/ansible/<collection>/collection.md`, `modules.md` and `roles.md` are written by hand beside generated module and role pages, and `pkg/engineconfig/gen/` holds hand-written Go next to the generated `zz_*.go`. Mark the pattern the generator writes, not the directory it writes into.

Check a specific file rather than reasoning about the patterns:

```sh
git check-attr linguist-generated -- docs/ansible/cargoship/module_apply.md
```

## Keeping `README.md` current

[`README.md`](README.md) is the repository's front page and the pitch: what cargoship does, which distros it supports, how to install it, and one example per phase. It is also the source for the book's landing page - `magefiles/pkg/gen/docs/book.go` copies it to `docs/index.md` - so a stale README is stale in two places.

Treat it as part of the change, not a follow-up:

- **a feature lands** - add it where a reader would look for it. A new phase or command belongs in `Usage Examples` with a runnable snippet; a new distro in `Supported Distributions`; a new install channel in `Installation`; a new config file or schema in `Configuration and Schemas`.
- **a feature is removed or renamed** - delete or rename every mention, including the example that exercised it. A documented flag that no longer exists is worse than no documentation.
- **behaviour changes under an existing heading** - fix the prose and the snippet together. Commands shown in `README.md` are copied and pasted; they should work as written against the current build.

The generated command and phase reference under `docs/` comes from the code, so it corrects itself on `go run ./magefiles/core generate:document`. `README.md` does not - it is hand-written, and nothing fails if it drifts. After editing it, run that target so `docs/index.md` matches.

## Say so when you notice user-facing drift, even out of scope

Documentation and user-facing strings drift silently. Nothing fails, no test goes red, and the generated pages under `docs/` regenerate the stale text faithfully - so a string that describes a capability the code removed can survive several releases, looking authoritative the whole time. The `--signing-key` flag help advertised `awskms://`, `gcpkms://`, `azurekms://` and `hashivault://` for months after `pkg/signing` had been rewritten to reject all four by name, because the wording lived in a cobra flag string and a `jsonschema` tag rather than in prose anybody reread.

So drift noticed is drift reported. When work in one corner of the tree turns up a stale user-facing surface somewhere else - a flag description, a `Long` or example string in `config/lang/`, a `jsonschema` example in `types/config.go`, an Ansible module doc block, a README snippet, a key missing from `cargoship-config.yaml` - name it in the change description, with the file and what is wrong. Do not quietly widen the change to fix it, and do not stay silent because it is out of scope: the operator deciding whether it is worth a follow-up is the point, and an unfixed drift they know about is a fine state to leave the tree in.

Two things make this worth a rule rather than a habit:

- **the stale copy is usually upstream of several generated files**, so what looks like one wrong line in `docs/` is one wrong line in a Go string plus four regenerated pages, and a reader who corrects the page by hand loses the fix on the next `generate:document`. Chase the wording back to the string that produced it before reporting where it lives.
- **a vendored string can be the source.** Several flag descriptions come from `vendor/github.com/zarf-dev/zarf/src/config/lang`, which describes zarf's capabilities rather than cargoship's. Where cargoship's behaviour has diverged, the fix is a constant in `config/lang/` and nothing else - see the `--signing-key` strings for the pattern.

## A doc's claims are checkable, so check them

The section above is about wording that has gone stale. This one is about the harder case: a document that is confidently, verifiably wrong, because the thing it describes no longer exists. A dead reference reads exactly like a live one. `mdbook build` does not fail on a dead relative link, `go vet` never opens a Markdown file, and no test asserts that a path, symbol, flag, or module named in prose is still in the tree - so these survive indefinitely, and the longer they survive the more authoritative they look.

The cost is not spread evenly. A wrong count in an internal design note costs a reader a minute of confusion. A command printed in `docs/guides/` that cannot run costs an operator an afternoon, because they will assume they typed it wrong before they assume the guide is wrong. Weight the checking accordingly.

So when a change touches something a document describes, check what that document says about it. Each of these is one command, and each has produced a real defect here:

| Failure mode                                   | How to check it                                                                                                                                                     |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A path, file, or directory that moved or went  | `ls`/`find` the path as written                                                                                                                                     |
| A Go symbol that was renamed or unexported     | `grep -rn --include='*.go' '<name>' . `, or `go doc`. An unexported-to-exported rename is the easy one to miss                                                      |
| A module asserted to be present or absent      | `grep -n '<module>' go.mod vendor/modules.txt`, and `go list -deps ./cmd/cargoship` for whether it is linked                                                        |
| A mage target that does not exist              | `go run ./magefiles/core -l`                                                                                                                                        |
| A command or flag that does not exist          | `grep -rn '<flag>' cmd/ config/lang/`. Check the command's `Use:` line, not your memory of the command tree                                                         |
| A config key with no backing field             | It must be in all of `types/config.go`, `cmd/viper.go`, and `cargoship-config.yaml`                                                                                 |
| A quoted error or log string                   | `grep -rn '<fragment>'` for the literal. Quoting these from memory is how `cargoship install reset` got printed in a guide for an error that says `cargoship reset` |
| A relative link between pages                  | `ls` the target. Nothing in the build catches a dead one                                                                                                            |
| A count, version, or pin given as current fact | Read the thing being counted. A number that was measured once and never re-measured is the default state of every count in this tree                                |

### Flag it, and say whether it should be removed rather than fixed

Report what you find the way the section above says: name the file, the line, and what is actually true, and leave the decision with the operator rather than quietly widening the change. The one thing to add is a recommendation on **removal**, because that is the call a reader cannot make for themselves and the one that is easy to get wrong in both directions.

- **A dead reference inside a live document** is a fix: correct it, or delete the sentence if what it pointed at is gone and nothing replaced it. An orphaned heading with no body, left behind when its content was removed, is the same case.
- **A document whose entire subject was removed** is not a deletion. `docs/agent/choice-*.md` are constraints rather than history, and the reasoning in one usually still explains something that is still here - a Renovate ignore rule, a `.github/scorecard.yml` annotation, the shape of a package. Mark it superseded, name the change that superseded it, and leave the argument in place. Deleting it loses the answer to "why is this odd thing still configured".
- **A configuration entry a removed document justified** is a separate question with its own blast radius, and it is not yours to fold into a documentation change. A stale Scorecard annotation or Renovate ignore is doing nothing, but removing it changes what CI measures. Flag it and let the operator decide.

When a change removes a module, moves a package out of the tree, or renames a type, the documentation sweep is part of it - and `grep -rn '<old-name>' --include='*.md' .` is the whole technique.

## A new flag belongs in the config file too

A flag on a cobra command is one half of how cargoship is configured. The other half is [`types/config.go`](types/config.go), the struct `v.Unmarshal(&resolvedConfig)` decodes the config file, the environment and the viper defaults into - and `resolvedConfig` is what a flag registration reads for its default value. A flag wired only into cobra works, which is why it is easy to stop there, and it leaves an operator restating on every invocation something their whole fleet has one answer to.

So adding a flag that carries a setting rather than a one-off instruction means all of:

- **a field in the right section of `types/config.go`**, with the `json` and `mapstructure` tags that name its key. The doc comment is the generated schema's description, so write it for an operator authoring YAML, and say which commands honour it when not all of them do.
- **a `v.SetDefault(configPath(...), ...)` in [`cmd/viper.go`](cmd/viper.go)**, even when the default is the Go zero value. Read the comment above the zero-value block before deciding to skip one: `Unmarshal` builds its result from `v.AllKeys()`, so a key with no default registered is invisible to it and silently loses environment-variable support.
- **the flag's default read from `resolvedConfig`**, not a literal - `cmd.Flags().StringVar(&o.thing, InstallThing, resolvedConfig.DistroOpts.Thing, lang.CmdInstallFlagThing)`. This is the line that makes the config file take effect, and the ordering falls out of it for free: flag beats config beats default.
- **an entry in `expandHomePaths`, for a path-valued field.** A shell expands a leading `~` in a flag value before cargoship sees it; nothing expands one in a config file or an environment variable, so `~/.cache/cargoship/...` reaches `os.Open` as a literal and fails naming a path a shell would have found. Add the field to the slice in `expandHomePaths` and a case to `TestExpandHomePaths`, which compares the whole struct and so fails until the expectation is written out.
- **a line in [`cargoship-config.yaml`](cargoship-config.yaml)**, the sample config at the repository root. It is what an operator copies and what the `README.md` examples all point `--config` at, so a key missing from it is a key nobody discovers. Add it commented out, with its one-line explanation, where the setting should not be on by default - a sample that writes files or changes host state on a first run is worse than one that is incomplete. `test/e2e/cargoship-config.yaml` is a fixture rather than a sample: change it only when a suite needs the key.
- **a `README.md` snippet showing the config-file form**, per the section above, and a regenerated schema - `go run ./magefiles/core generate:schema`.

Not every flag qualifies. `--confirm` and `--dry-run` are decisions about one invocation, and a config file that answered them standingly would be a hazard rather than a convenience; they stay cobra-only. The test is whether an operator would give the same answer every time they run the command.

**Where the key goes is a question for the person, not a guess.** The section a field lands in is the key an operator types, it ships in a generated schema, and moving it later breaks every config file that set it - while from inside the code two or three placements usually look equally defensible. Say which one you think is right and why, show the YAML it produces, and ask before writing it.

## A new setting belongs in the Ansible collection too

The collection under [`ansible/colonel_byte/cargoship/`](ansible/colonel_byte/cargoship/) is a second front end to the same phases, and it does not pick up a new setting by itself. A module takes only the parameters its Go struct names and rejects any other by name, and a host variable under `cargoship_` that `internal/ansibleinv` does not know is refused the same way. So a flag or a Cluster field that lands in the CLI alone works there and is unreachable from a playbook - which nobody notices until an operator who drives cargoship through Ansible asks for it.

So a change that adds, renames or removes a setting says what it means for the collection, and carries that part with it:

| What changed                                                                                                                                 | What the collection needs                                                                                                                                                                                                                                                                                                                       |
| -------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A flag on `prepare`, `apply`, `kube-config`, `reset` or `engine-config-sync`                                                                 | A field on the action's struct in `internal/ansiblemod/<action>.go` (or a shared embed in `params.go`), its `flag*` constant, and an option with `cli_flag:` in the `DOCUMENTATION` block of `plugins/action/cargoship_<action>.py`. Make an optional switch a pointer, so an unset parameter renders no flag and the config file still applies |
| A per-host field on the Cluster document                                                                                                     | A `cargoship_<name>` variable: the `Var*` constant, the `known` list and the read in `internal/ansibleinv/vars.go`, and the field on `HostVars` in `hostvars.go`, which is what `schema/ansible-hostvars-schema.json` is generated from                                                                                                         |
| A cluster-level key on the Cluster document                                                                                                  | A field on `ClusterMeta` in `internal/ansibleinv/ansibleinv.go`, and the matching option under `cargoship_cluster` in `roles/cluster/meta/argument_specs.yml`                                                                                                                                                                                   |
| A field inside a type the collection already carries whole (`cluster.HostConfig`, `cluster.Profiles`, `cluster.Registries`, `cluster.Files`) | Nothing to write - it decodes through. Regenerate the schema so an editor completes it                                                                                                                                                                                                                                                          |
| A new fleet command                                                                                                                          | A module: the `internal/ansiblemod` action and its dispatch entry, the action plugin, and `roles/cluster/tasks/<action>.yml`. Only a command that acts on the fleet qualifies - see the scope rule in the collection's `AGENTS.md`                                                                                                              |

The mechanics - the `DOCUMENTATION` block rules, quoting, the generator - are in [`ansible/colonel_byte/cargoship/AGENTS.md`](ansible/colonel_byte/cargoship/AGENTS.md); read it before writing there. A module parameter needs no role change to be usable, because the `cluster` role passes `cargoship_args` through to the module. Give it a role variable of its own, in `meta/argument_specs.yml` and `defaults/main.yml`, only where an operator would set it fleet-wide in `group_vars`.

Most of this is held by tests, so run them rather than reasoning about it, then regenerate:

```sh
go test -short ./internal/ansiblemod/... ./internal/ansibleinv/... ./cmd/...
go run ./magefiles/core generate:schema
go run ./magefiles/core generate:document
```

`TestActionPluginDocsMatchModuleParams` holds a plugin's documented options to its Go struct, `TestModuleArgsParse` parses each module's widest argument vector against the real command so a renamed flag fails a test rather than a playbook, and `TestHostVarsCoverKnownVariables` holds `HostVars` to `known`. What no test catches is the setting that was never added: nothing compares the CLI's flags to the modules' parameters, so the omission is silent.

Where a setting is deliberately left out of the collection - a one-invocation decision, or a command that never touches the fleet - say so in the change description rather than leaving it to be read as an oversight. And where the collection side is more than the change can reasonably carry, recommend it as a follow-up and name what is missing; an unexposed setting the operator knows about is a fine state to leave the tree in.

## Help text has a budget, and flag help has a hard cap

`--help` is the whole interface. Cargoship runs from a terminal on an air-gapped management node - there is no UI, no hosted docs to tab over to, and often no second screen - so what `--help` prints is what an operator has. It is also the one surface nothing tests: a 600-character flag description compiles, generates clean documentation, and passes every hook.

### Flag help: 125 characters, hard cap

One sentence. It has to fit the hanging-indent column of an 80-column terminal, which is about a line and a half. Over the cap, the detail goes into a guide under `docs/guides/` and the flag string names the published page, `https://colonel-byte.github.io/cargoship/guides/NAME.html`. A bare `docs/guides/NAME.md` path means nothing to an operator who has only the binary, and the URL takes about 72 of the 125 characters, so the sentence in front of it is short. [`config/lang/AGENTS.md`](config/lang/AGENTS.md#name-a-guide-by-its-published-url-not-its-path-in-this-repository) has the reasoning and what it commits a guide's file name to:

```go
// Good: one sentence, then where the rest lives.
CmdPackageCreateFlagContentStore = "`PATH` of a content store to use, not the network. See https://colonel-byte.github.io/cargoship/guides/content-store.html"
```

**The trap is that the cap is invisible from where the string is written.** The same constant feeds `--help` and the generated page under `docs/commands/`, and the page renders 600 characters as a tidy paragraph. Nobody writing one of these was being careless - they were reading the Markdown. So check the terminal, not the page:

```sh
COLUMNS=80 go run . create --help
```

Before truncating a string, check that the guide says what you are about to delete, and move across anything it does not.

Three descriptions come from `vendor/github.com/zarf-dev/zarf/src/config/lang`, written for zarf's help output and well over the cap. `vendor/` cannot be edited, so the fix is a constant in `config/lang/` and a changed reference - see `CmdFlagPlainHTTP`, `CmdFlagInsecureSkipTLSVerify` and `CmdPackageSignFlagOutput`, which exist only for this.

Two more things about the measurement:

- **Cobra appends `(default ...)` to the rendered line**, so a string at 120 characters can still produce a 130-character line. Where the default is long or machine-specific, leave room for it.
- **The constant name is not a reliable filter.** Some flag help has no `Flag` in its constant name - `CmdInstallAllowDowngrade`, `CmdInstallAllowUnmanagedNodes`, `CmdInstallLabelNodes` and `CmdInstallKubeConfigPath`, for example - so a grep for `Flag\w* = "` misses it entirely. Measure the rendered `--help`, which cannot be fooled.

### `Long` and `Example`: a budget, not a number

These are deliberately not capped. A `Long` has real work to do, and several in this tree are good prose that would lose information if trimmed to fit an arbitrary count. What matters is whether the whole of `--help` can be read without scrolling, because what gets scrolled past does not get read.

- **Aim for the whole `--help` under about 45 lines.** Check it after changing a `Long`, an `Example`, or a flag string - the number to watch is the total, not any one part. `create` was 56 lines before the truncations above.
- **Three to five examples.** `create` had seven, two of them near-identical `--file-override` variants that are one example plus a sentence in `docs/guides/file-override.md`. Pick the common cases; an example per flag combination belongs in a guide. The house form is two lines each, a `#` comment then a runnable `$ cargoship ...` line, and it is worth keeping.
- **`Long` says what the command does and what an operator must know before running it.** A walkthrough, a worked scenario, or an enumeration of how several flags interact is a guide. `dev sha256sum` is the cautionary example: the interplay of `--layer`, `--arch` and `--extract-path` was documented only in Go comments in `cmd/misc_sha.go` and crammed into three flag strings, on the one leaf command that has no `Long` at all.

### None of this is enforced in CI, on purpose

The same reasoning as the binary size budget above: a gate would be raised the first time it blocked something urgent, and the useful behaviour is a person noticing. Measure it when you touch it:

```sh
go run . <command> --help | sed -n 's/^  *-\{1,2\}[^ ]*.*  \{2,\}\(.*\)$/\1/p' | awk 'length > 125'
```

## Exit codes are a compatibility promise

`cmd/exit.go` maps an error to a process exit code, and `README.md` publishes the table. Cargoship is driven from scripts on the management node, and `5` in particular tells a wrapper that nothing on any host was touched and a retry is safe - so the numbers are an interface, not an implementation detail.

Adding a classification means adding a code. Do not repurpose or renumber an existing one, and update `ExitCode`, the `README.md` table and `TestExitCode` together. A new error that nobody classified falls through to `1`, which is the right default: a caller sees "something failed" rather than a wrong promise.

## Pinned versions, digests, and checksums

Pins live all over the tree - container image digests in `containers/*/Dockerfile`, `dnf` package versions, upstream distro tags in `thirdparty-src/pins.json`, cloud image checksums in Go constants - but the machinery that moves them is mage and Renovate. Every pin needs one of those owning it, or a written bump procedure where neither fits. Before adding a pinned value anywhere, read the rule and the worked examples in [`magefiles/AGENTS.md`](magefiles/AGENTS.md#every-pin-needs-an-owner).

## Working trees

A git worktree for parallel or isolated work goes in `.agents/worktrees/<1-2 relevant words>` under the repository root - `git worktree add .agents/worktrees/exit-codes -b <branch>`. Name it in kebab case for the work it holds, not for the agent or the date. `.agents/worktrees/` is in [`.gitignore`](.gitignore), so a worktree there never shows up as untracked in the main checkout; remove it with `git worktree remove` when the work has landed.

### Look at a branch before opening it in an agent

Everything under `.agents/skills/` can run as code. Claude Code loads it through the `.claude/skills` link in any checkout it trusts, worktrees included, and picks up a changed plugin as soon as a branch is checked out, without asking. `.claude/settings.json` can hold hooks as well. So before checking out a branch from someone else where an agent is running, or starting one in a worktree of it, read what it changes there:

```sh
git fetch origin pull/<number>/head && git diff origin/main...FETCH_HEAD -- .agents .claude
```

Any change there deserves the same review as a script that runs on your own machine, because it is one.

## Committing changes

Run the hooks over the whole tree before every commit and fix anything they flag. Prefer [`prek`](https://github.com/j178/prek) - `prek run --all-files` - if it is on `PATH`; it reads the same [`.pre-commit-config.yaml`](.pre-commit-config.yaml) and runs the same hooks, just faster. Fall back to `pre-commit run --all-files` when it isn't. Several of the hooks rewrite files (`end-of-file-fixer`, `trailing-whitespace`, `keep-sorted`, `addlicense`, doc/schema generators) - re-stage after the run. Don't skip hooks with `--no-verify` or `SKIP=`.

## Go test formatting

Do not condense struct literals in table-driven test cases onto single lines (such as `{name: "...", input: "...", want: "..."}`). Format each field on its own line within the struct literal to keep test cases legible and easy to review, diff, and edit.

```go
// Do not condense:
{name: "unconstrained release", release: "", want: true},

// Prefer multi-line:
{
	name:    "unconstrained release",
	release: "",
	want:    true,
},
```

## Writing style

Use `-` (hyphen), not `—` (em dash), wherever a hyphen reads fine.

## Commit messages

Keep commit messages to a short title only - no body paragraph explaining the change.

```
test(fuzz): add fuzz targets for cfg, clustercfg, and identify source
```

## Pull requests

Before creating or updating a pull request description, read [`.github/pull_request_template.md`](.github/pull_request_template.md) and follow the format rules in [`.github/AGENTS.md`](.github/AGENTS.md#writing-a-pull-request-description).

Follow that template to the letter - its headings, in its order, with nothing added. Do NOT include the `🤖 Generated with [Claude Code](https://claude.com/claude-code)` footer, or any other generated-by attribution, in a pull request description.

### An agent never merges

Merging is a human's decision, every time. An agent takes a change as far as a pull request and stops there, and says it is ready. That holds when the checks are green, when the change is one line, when it is the agent's own pull request, and when the instruction was to "land" or "finish" something - none of those is a person pressing merge.

So an agent does not run any of these, in this repository or against it:

- `gh pr merge`, or `gh stack merge` on a stack
- anything that turns on auto-merge, or adds a pull request to a merge queue
- a push to `main`, or to a release branch, by any route - a direct push, a fast-forward, or the API

Marking a draft ready for review is the same kind of decision and is the operator's too: it notifies reviewers and says the work is finished. Open pull requests as drafts and leave them that way until a person says otherwise.

A later instruction lifts this only if it is about merging, by name. A general go-ahead - "carry on", "do whatever it needs", approval to open pull requests without asking - does not.

### Generated examples go in a pull request of their own

A change that adds or re-renders anything under [`example/`](example/) does not share a pull request with the code change that prompted it. Where both are needed, they are two layers of a stacked PR: the generator, template, or package-format change first, then the rendered output on top of it.

This is about what a reviewer can see. One new flavor is twenty-odd directories and several thousand lines of rendered YAML, and a `generate:examples` run that touches an existing template re-renders every directory already on disk - so the twenty lines that were actually written end up buried in a diff nobody can read to the end. GitHub collapses `linguist-generated` files, which helps with the file list and not at all with the review: the reasoning that needs checking is in the template and the generator, and it is the thing that disappears.

So:

- **A generator or template change, and the examples it renders, are separate layers.** The lower layer carries `magefiles/`, the API types, the writers - whatever was reasoned about. The upper layer carries `example/` and nothing else.
- **A render that is only a re-render is its own pull request.** Bumping a pin, backfilling a release line, refreshing a cached asset: there is no code to review, so there is nothing for it to be mixed with.
- **Check the split before pushing, not after.** `git show --stat <branch> -- example/` on the lower layer should print nothing. It is easy to leave rendered output in the wrong layer by running `mage generate:examples` while the wrong branch is checked out, and the fix once a reviewer is reading is a rebase of everything above it.

The one thing that does belong with the code is a *fixture* a test reads - those live under `test/`, not `example/`, and the rule does not reach them.

### Naming the branches in a stacked PR

Every branch in a stack is named `stack/<n>-<2-3 word header>`:

```
stack/01-color-tty
stack/02-strict-config
stack/03-verify-flags
```

**`<n>` counts within the stack, from 1.** It is the layer's position, bottom to top, so a nine-layer stack runs `stack/01-...` to `stack/09-...` and the next stack starts again at `stack/01-...`. A stack is self-contained; the number says where a branch sits in its own chain and nothing about any other work.

**`<n>` is always two digits, with a leading zero below ten** - `stack/01-...`, never `stack/1-...`. A stack of ten or more layers then sorts in order in `git branch` and the branch picker, where `stack/10-...` would otherwise land between `stack/1-...` and `stack/2-...`.

This is the part worth stating, because the repository's history reads the other way. `stack/11-k3s-oci-example`, `stack/12-image-source-per-platform` and `stack/13-repeatable-content-store` ran consecutively across more than one effort, so the numbering looks like a running counter and the obvious next move is to carry on from the highest one seen. That is wrong - it couples unrelated stacks to each other, and it means a branch name cannot be read without knowing the repository's whole branch history. `stack/14-color-tty` through `stack/22-help-discovery` were opened that way; they are the last ones numbered like that.

**`<2-3 word header>`** is the layer's concern in kebab case, not a sentence: `exit-codes`, `flag-shorthands`, `phase-progress`. Two or three words, matching the one-sentence description the layer should already have - a layer whose concern will not fit in three words is usually two layers. Do not restate the stack's topic in every branch; the chain supplies that.

Because the number restarts, two live stacks can both hold a `stack/01-`, and uniqueness rests entirely on the header - `stack/01-role-parameter-gating` and `stack/01-color-tty` coexist happily. Pick a header that names this layer's concern and the clash does not arise; `gh stack add` fails outright on a branch that already exists, so a collision is loud rather than silent.

Names are used verbatim by `gh stack add`, so there is nothing to correct afterwards. Renaming a branch once its PR is open is not worth it: `gh stack` tracks the chain by branch, so the fix is to delete the stack and re-open it, which discards any review already left on it.

## Tracking work in issues

Work here is tracked in issues on the main repository, [`colonel-byte/cargoship`](https://github.com/colonel-byte/cargoship). Before starting a task, check for a related issue - someone may already have filed it, or filed something that overlaps enough to change the approach:

```sh
gh issue list --repo colonel-byte/cargoship --search "<keywords>" --state all
```

If there is no issue covering the work, carry on with the work and offer to submit one when you report back. Don't open one unprompted: an issue is public and notifies people.

When work is being broken up into a stacked PR, the issue structure should mirror the stack: the parent issue describes the whole change, and each layer of the stack gets a subissue created off that parent. Link each PR in the stack to its own subissue, not to the parent.

Only the top-most PR in the stack closes the parent issue - each lower PR closes its own subissue and nothing more, so the parent stays open until the whole change has landed. Don't move that closing reference to an earlier PR unless the operator asks for it.

## Do not cross-reference issues outside this organization

GitHub turns a reference to another repository's issue, pull request, discussion or commit into an event on that page, and can notify the people following it. So in anything posted to GitHub - an issue, a pull request description, a review, a comment, a commit message - do not write `owner/repo#123` or a plain `https://github.com/owner/repo/issues/123` link for a repository outside `colonel-byte`. A Markdown link does not help: the URL behind the text still counts.

Keep the context, since a reader often needs it, and link through `redirect.github.com`, which reaches the same page without the backlink:

```markdown
<!-- Yes. -->
[spegel 1469](https://redirect.github.com/spegel-org/spegel/issues/1469)

<!-- No. -->
[spegel#1469](https://github.com/spegel-org/spegel/issues/1469)
spegel-org/spegel#1469
```

A commit message is a title only, so leave the upstream reference out of it and put it in the pull request. References within `colonel-byte` are wanted, and links in committed files such as `docs/` and code comments notify nobody, so both stay as plain `github.com` links. Create a real cross-reference to another organization only when the operator asks for one.

## Quirks worth knowing

### Relative-path fixture constants don't move themselves

Test files and YAML fixtures across the repo hand-encode `../` depth to reach the repository root or a shared `testdata/` directory (e.g. `internal/ansiblemod/collection_test.go`'s `collectionRoot`, `cmd/misc_validate_test.go`'s `valuesSchemaPackageDir`, the `$schema=` headers in `test/e2e/noncluster/testdata/*.yaml`). Moving either endpoint of one of these paths changes the required `../` count by exactly the number of levels moved, and nothing catches a wrong count except actually running the test - `go vet` only compiles, it doesn't execute. Recompute depth from the final location of both the file and its target, not from an intermediate state, if the move happens in more than one step.

### Scorecard does not skip `test/`

OpenSSF Scorecard's `isTestdataFile` logic excludes anything under a `src/test/` or `testdata/` prefix from every check, by path convention. `test/` is not such a prefix, so the e2e suite is scored. Keep fuzz targets out of the excluded prefixes: excluding them would zero the Fuzzing check rather than help it. Don't rely on a path to hide something from Scorecard - check `isTestdataFile` in `checks/fileparser/listing.go` upstream if it matters.

### `docs/agent/choice-*.md` are constraints, not history

When a decision looks reversible from the code alone - four generated `osv-scanner.toml` files inside `vendor/`, a firewall backend picked by the node's OS rather than by what is running on it, an in-memory OCI registry in the test suite - check `docs/agent/` first. These are usually the record of a tradeoff already made on purpose, not an oversight waiting to be cleaned up.

# Markdown line formatting

## Do not hard-wrap lines in Markdown documents

Markdown files should NOT have hard-wrapped or truncated lines. Instead, write full paragraphs and list items on single, continuous lines without manual line breaks, letting editors and renderers handle line wrapping dynamically.

- Write entire paragraphs or list items on a single line without manual line breaks / hard wraps.
- Let editors and rendering tools handle line wrapping dynamically.

## Pad table cells so the columns line up

Tables are written in their aligned form, so that the source reads as a table and a reviewer can see the columns without rendering the file. Pad every cell with spaces to the width of the widest cell in its column, keep one space of padding inside each pipe, and run the dashes of the delimiter row out to that same width. Every line of the table then has the same length.

Write this:

```markdown
| Path                                   | What it holds     |
| -------------------------------------- | ----------------- |
| `.spec.config.registries[N].auth.user` | Registry username |
```

Not this:

```markdown
| Path | What it holds |
| --- | --- |
| `.spec.config.registries[N].auth.user` | Registry username |
```

Adding a row that is wider than the column repads the whole table, which is expected - the alignment is part of the content, not a one-time cleanup.
