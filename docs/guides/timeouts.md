# Timeouts and interrupted installs

`--timeout` (`timeout` in the config file, 60 minutes by default) is how long one batch of hosts may spend on a step before the run fails. Installing packages, draining a node and starting the engine are all under it. Uploading files and images is not; see [image tarballs](image-tarballs.md).

When it passes, the run fails with `timed out after 45m0s: <step>`. The first Ctrl-C ends a run in the same way. Both interrupt the command that is running on the host if it is one that can be interrupted:

| What is running                                                                                                    | When the timeout passes                                           |
| ------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------- |
| Installing packages, draining a node, waiting for a node or service, SELinux changes                               | Interrupted.                                                      |
| `kubeadm init`, `join` and `upgrade`                                                                               | Left to finish, because `kubeadm` cannot resume. The log says so. |
| Stopping an engine, importing images, pinning packages with `dnf versionlock`, applying manifests, `kubeadm reset` | Left to finish, however long it takes.                            |

`reset` has no `--timeout`, so only Ctrl-C interrupts a drain there.

## An interrupted upgrade

An upgrade drains a node and stops its engine before it installs anything, so a run that ends partway can leave a node drained, stopped or both. Run the same apply again: it starts an engine it finds stopped, and uncordons the nodes an earlier run drained once they are ready.

Do not uncordon such a node by hand, since cargoship's own mark stays on it; [the overview](../index.md#3-deploy-or-upgrade-a-cluster) has the details and how to remove the mark.

## Package installs

| Host                                | When the install is interrupted                                                                       | What the next run does                                    |
| ----------------------------------- | ----------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| Enterprise Linux and Fedora (`dnf`) | `dnf` stops if it has not begun installing. Once it has, it ignores the interrupt and finishes alone. | Waits for it to finish, then installs.                    |
| Debian and Ubuntu (`apt-get`)       | `apt-get` stops, and can leave packages unpacked but not configured.                                  | Finishes those with `dpkg --configure -a`, then installs. |

**Do not kill a `dnf` or `rpm` that is still installing.** That can leave the package database damaged. Let it finish, or start the next run, which waits for it.

On these hosts cargoship waits for any `dnf`, `yum`, `rpm`, `apt` or `dpkg`, not only one it started, so an administrator's `dnf upgrade` holds an install back rather than breaking it. An upgrade waits before it drains the node, which keeps serving meanwhile. The wait counts against `--timeout`. A package manager inside a container is ignored.

`unattended-upgrades` is not named in the log when `apt-get` waits for it: its background service always runs, so seeing it says nothing about whether it is upgrading. An install on Ubuntu that seems to hang may be waiting for it.

SUSE, Arch, Alpine and Slackware hosts have none of this. Make sure no other package manager is running there.

## What the log says

| Message                                                                                                       | Meaning                                                                                    |
| ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `the install was interrupted but is still running on the host, leave it to finish; the next run waits for it` | `dnf` is finishing alone. `process` has its PID.                                           |
| `the interrupted install left packages unconfigured on the host, the next run finishes them`                  | `apt-get` stopped partway. Nothing to do before the next run.                              |
| `another package manager is running on the host, waiting for it before installing`                            | The install has not started. Repeated every 30 seconds, with the PID in `process`.         |
| `another process has the dpkg lock on the host, waiting for it`                                               | Packages are about to be pinned or unpinned. `error` has the PID of the other process.     |
| `interrupted, but kubeadm has to finish first`                                                                | Nothing to do. The run ends once `kubeadm` has.                                            |
| `an earlier install on the host was interrupted, finishing it with dpkg --configure -a`                       | The next run is repairing what the interrupted one left.                                   |
| `another package manager is still running on the host (1358 dnf): context deadline exceeded`                  | It ran for longer than `--timeout`. Look at that process on the host before running again. |

These are warnings, apart from the last, which fails the run.

## Before running again

Run the same command again. To see whether an install is still going first:

```bash
ssh node-01 'ps -C dnf,rpm,apt-get,dpkg -o pid,etime,args'
```
