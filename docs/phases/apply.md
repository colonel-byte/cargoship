## apply phases
With `--dry-run`, cargoship connects to every host and runs the preflight checks for real, then reports the phases it would have run instead of running them. Each phase below is labelled with what a dry run does with it. A phase is only run when it declares that it is safe to, so a phase added later is reported until someone says otherwise.

The report is not a static list. Every phase still prepares itself and checks whether it has anything to do, and both only read, so work that is already done is filtered out against the live hosts. A phase that could not be assessed, because it reads state an earlier reported phase would have created, is reported as `unassessed`.

A dry run takes no cluster lock, so it does not block a real run, and it can report state that a concurrent run is already changing. It does not need `--confirm`.

1. Connect to hosts
    - Connects to a remote host via `github.com/k0sproject/rig`
    - Dry run: runs, reads only. Connects opens the SSH session to each host and does nothing else. A dry run needs it, because a preflight that never reached a host would report on a cluster it never looked at.
1. Detect host operating systems
    - Gathers information about the remote host, including: OS and OS version
    - Dry run: runs, reads only. Reads `/etc/os-release` and the kernel to pick a configurer for the host. Reporting what each host runs is half of what makes a dry run worth running.
1. Gather host facts
    - Gathers network related information about the remote host, including: Hostname, Private Address, Private Interface. Will also update the hosts based off the profile if configured in the config file.
    - Dry run: runs, reads only. Gather facts about each host by asking for its hostname, private interface and private address. All three are reads, and the rest of the run decides what it would do from them.
1. Validate hosts
    - Verifying that each node in the cluster has a unique name and private address, that its CPU architecture is one the package carries, and that its firewall rules are usable, 
    - Dry run: runs, reads only. Validate the hosts is the preflight itself: sudo, unique hostnames and addresses, host architecture, firewall rules and clock skew. A dry run that skipped it would check nothing.
1. Gathering facts about the distro installed
    - Gathers information relating to the specific distro being installed, including: if the distro is installed, and what version it is running
    - Dry run: runs, reads only. Gather distro related facts reads the engine version already on each host. That is what tells an upgrade apart from an install, and what catches a downgrade before a real run starts one.
1. Checking for nodes no longer in the config
    - Compares the nodes joined to the cluster against the hosts in the config and stops the apply when the cluster holds a node the config does not, since nothing later in an apply removes a node
    - Dry run: runs, reads only. Checking for removed nodes lists the nodes joined to the cluster and compares them to the config. It writes nothing, and a dry run is exactly when an operator wants to be told that a host they deleted from the config is still running.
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
1. Updating hosts file for clusters nodes
    - If enabled, then this will modify the `/etc/hosts` file on the remote nodes with the fully qualified domain name for each node in the cluster, and remove the entries it added for hosts no longer in the config
    - Dry run: reported, not run
1. Updating hosts firewall
    - If enabled, this configures the firewall on each node that runs one, firewalld, ufw, or nftables, preferring the front end the node's OS ships. It trusts every other node in the cluster along with the engine's pod and service CIDRs, opens the ports in the `.host.ports` section, and applies the rules in the `.host.firewall.rules` section
    - Dry run: reported, not run
1. Upload files to hosts
    - Uploads the distro agnostic files and image tarballs to each remote node, and removes image tarballs it did not upload unless the image directory carries a cargoship-keep-images file
    - Dry run: reported, not run
1. Upload files to hosts -- RPM
    - If the remote node is an Enterprise Linux and the Distro package includes any files for those systems
    - Dry run: reported, not run
1. Upload files to hosts -- APT
    - If the remote node is a Debian based Operating System and the Distro package includes any files for those systems
    - Dry run: reported, not run
1. Upload files to hosts -- Binaries
    - Catch-all phase for when the combination of Operating System and Distro has no other install method
    - Dry run: reported, not run
1. Import images
    - For a distro whose engine does not import uploaded image tarballs on its own, imports them into the engine's image store on every host that already joined the cluster. A host that has not joined gets its images when it is initialized
    - Dry run: reported, not run
1. Configure engine
    - Runs distro specific operations
    - Dry run: reported, not run
1. Start stopped engines
    - Starts the engine on any host that has it installed and is not running it, such as one an interrupted upgrade stopped. One that does not start is only warned about here, since a later phase may replace what is wrong with it
    - Dry run: reported, not run
1. Initialize Controller
    - If the remote node does not have a running controller service, and is a controller, install the engine and start each service sequentially. A k3s package with more than one controller is refused first unless it sets `cluster-init` or `datastore-endpoint`, or the controller the others join through already holds an etcd member
    - Dry run: reported, not run
1. Apply manifests
    - For a distro whose package declares raw manifests -- a CNI, typically -- kubectl applies each one from the leader
    - Dry run: reported, not run
1. Initialize Worker
    - If the remote node does not have a running worker service, and is not a controller, install the engine and start each service by the set concurrency limit
    - Dry run: reported, not run
1. Upgrade Controller
    - If the remote node is a controller and is running an older version of the engine, wait for any other package manager on the host, run the distro's own upgrade step if it has one, drain the node, stop the service, upgrade the engine, write any file its config names that is not there yet, start the service, and uncordon the node sequentially. A controller that is down goes first, unless the distro has to upgrade another one before it, which stops the run. One that is down and not up for an upgrade stops the run too, before anything else is taken down
    - Dry run: reported, not run
1. Upgrade Worker
    - If the remote node is a worker and is running an older version of the engine, wait for any other package manager on the host, run the distro's own upgrade step if it has one, drain the node, stop the service, upgrade the engine, write any file its config names that is not there yet, start the service, and uncordon the node by the set concurrency limit
    - Dry run: reported, not run
1. Install staged files
    - Moves staged engine files into place on any host the initialize and upgrade phases did not install
    - Dry run: reported, not run
1. Sync Registry Config Controller
    - If the remote node is a controller and its engine config (registries/audit/pss) has drifted from the desired state, drain the node, stop the service, write the new config, restart the container runtime if it is a service of its own, start the service, and uncordon the node sequentially. Chart values are written in place instead, since the engine reconciles them without a restart. A controller that is down goes first, and one that is down and whose config has not drifted stops the run before anything else is taken down
    - Dry run: reported, not run
1. Sync Registry Config Worker
    - If the remote node is a worker and its engine config (registries/audit/pss) has drifted from the desired state, drain the node, stop the service, write the new config, restart the container runtime if it is a service of its own, start the service, and uncordon the node by the set concurrency limit
    - Dry run: reported, not run
1. Uncordon drained nodes
    - Waits for each node an interrupted run drained to be ready, then uncordons it. A node cordoned by anything other than Cargoship is left alone. Fails when a host still has an installed engine that is not running
    - Dry run: reported, not run
1. Updating kubeconfig file with the current cluster
    - If enabled, this will update the local kubeconfig with the admin creds for the current distro
    - Dry run: reported, not run
1. Labeling nodes with their profile group
    - If enabled, this checks each node's `node-role.kubernetes.io/<profile>` label and adds it, set to "true", when missing or set to anything else
    - Dry run: reported, not run
1. Release exclusive host lock
    - Deletes the lock file from each node, allowing other `cargoships` to run
    - Dry run: reported, not run
1. Disconnect from hosts
    - Deletes any lingering temp files and disconnects from the remote node
    - Dry run: runs its own dry-run path
