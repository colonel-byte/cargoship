## prepare phases
With `--dry-run`, cargoship connects to every host and runs the preflight checks for real, then reports the phases it would have run instead of running them. Each phase below is labelled with what a dry run does with it. A phase is only run when it declares that it is safe to, so a phase added later is reported until someone says otherwise.

The report is not a static list. Every phase still prepares itself and checks whether it has anything to do, and both only read, so work that is already done is filtered out against the live hosts. A phase that could not be assessed, because it reads state an earlier reported phase would have created, is reported as `unassessed`.

A dry run takes no cluster lock, so it does not block a real run, and it can report state that a concurrent run is already changing. It does not need `--confirm`.

1. Connect to hosts
    - Connects to a remote host via `github.com/k0sproject/rig`
    - Dry run: runs, reads only. Connects opens the SSH session to each host and does nothing else. A dry run needs it, because a preflight that never reached a host would report on a cluster it never looked at.
1. Detect host operating systems
    - Gathers information about the remote host, including: OS and OS version
    - Dry run: runs, reads only. Reads `/etc/os-release` and the kernel to pick a configurer for the host. Reporting what each host runs is half of what makes a dry run worth running.
1. Acquire exclusive host lock
    - Runs a background task that touches a file every 30 seconds on each remote node. This prevents other `cargoships` from making any changes until the lock file has not been touched for over a minute
    - Dry run: reported, not run
1. Prepare hosts
    - Updates the remote nodes; environment variables and sysctl
    - Dry run: reported, not run
1. Prepare hosts - Enterprise Linux support
    - Installs container-selinux on systems that have SELinux enabled on them
    - Dry run: reported, not run
1. Prepare hosts - Enterprise Linux support - Fapolicyd
    - Writes the distro-supplied FAPolicy rules to /etc/fapolicyd/rules.d/31-cargoship.rules and executable rules to /etc/fapolicyd/rules.d/32-cargoship-executable.rules. An upstream package also gets /etc/fapolicyd/rules.d/29-cargoship-runc.rules, which lets containerd's runc start
    - Dry run: reported, not run
1. Prepare hosts - Enterprise Linux support - SELinux policy
    - Installs the policy modules the host's operating system selects, and the booleans and file contexts, from spec.config.os.selinux, creating the directories a file context lists, on hosts running SELinux in enforcing mode, using semodule, setsebool and semanage fcontext
    - Dry run: reported, not run
1. Enable the requested kernel modules
    - Turns on the list of requested modules on the host, then reboots the box if modules are added. Hosts are taken one at a time, and each has to come back before the next one goes down. An apply drains a host that is already in the cluster first, and reboots no controller while another one is down, unless that one needs the reboot too. A host whose reboot failed is rebooted by the next run
    - Dry run: reported, not run
1. Release exclusive host lock
    - Deletes the lock file from each node, allowing other `cargoships` to run
    - Dry run: reported, not run
1. Disconnect from hosts
    - Deletes any lingering temp files and disconnects from the remote node
    - Dry run: runs its own dry-run path
