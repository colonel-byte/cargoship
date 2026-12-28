# Timeouts and interrupted installs

`--timeout` (`timeout` in the config file, 60 minutes by default) is how long one batch of hosts may spend on a step before the run fails. Installing packages, draining a node and starting the engine are all under it. Uploading files and images is not; see [image tarballs](image-tarballs.md).

When it passes, cargoship interrupts the command it is waiting on and the run fails with `timed out after 45m0s: <step>`. The first Ctrl-C interrupts the command in the same way. What that leaves on a host depends on what was running.

## Package installs

| Host                                | When the install is interrupted                                                                       | What the next run does                                    |
| ----------------------------------- | ----------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| Enterprise Linux and Fedora (`dnf`) | `dnf` stops if it has not begun installing. Once it has, it ignores the interrupt and finishes alone. | Waits for it to finish, then installs.                    |
| Debian and Ubuntu (`apt-get`)       | `apt-get` stops, and can leave packages unpacked but not configured.                                  | Finishes those with `dpkg --configure -a`, then installs. |

**Do not kill a `dnf` or `rpm` that is still installing.** That can leave the package database damaged. Let it finish, or start the next run, which waits for it.

The wait before an install is for any package manager on the host, not only one cargoship started, so an administrator's `dnf upgrade` holds an install back rather than breaking it. It counts against `--timeout`. A package manager inside a container is ignored.

## What the log says

| Message                                                                                                       | Meaning                                                                                    |
| ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `the install was interrupted but is still running on the host, leave it to finish; the next run waits for it` | `dnf` is finishing alone. `process` has its PID.                                           |
| `the interrupted install left packages unconfigured on the host, the next run finishes them`                  | `apt-get` stopped partway. Nothing to do before the next run.                              |
| `another package manager is running on the host, waiting for it before installing`                            | The install has not started. Repeated every 30 seconds, with the PID in `process`.         |
| `an earlier install on the host was interrupted, finishing it with dpkg --configure -a`                       | The next run is repairing what the interrupted one left.                                   |
| `another package manager is still running on the host (1358 dnf): context deadline exceeded`                  | It ran for longer than `--timeout`. Look at that process on the host before running again. |

These are warnings, apart from the last, which fails the run.

## Before running again

Run the same command again. To see whether an install is still going first:

```bash
ssh node-01 'ps -C dnf,rpm,apt-get,dpkg -o pid,etime,args'
```
