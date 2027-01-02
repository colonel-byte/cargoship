## etcd-snapshot-restore phases
1. Connect to hosts
    - Connects to a remote host via `github.com/k0sproject/rig`
1. Detect host operating systems
    - Gathers information about the remote host, including: OS and OS version
1. Acquire exclusive host lock
    - Runs a background task that touches a file every 10 seconds on each remote node. This prevents other `cargoships` from making any changes until the lock file has not been touched for 30 seconds
1. Gather host facts
    - Gathers network related information about the remote host, including: Hostname, Private Address, Private Interface. Will also update the hosts based off the profile if configured in the config file.
1. Restoring an etcd snapshot on one controller
    - Experimental. Stops etcd and the API server on every controller, restores a snapshot on the one that holds it as a one-member cluster, and starts that controller again. Every other controller is left stopped, to be reset and joined again
1. Release exclusive host lock
    - Deletes the lock file from each node, allowing other `cargoships` to run
1. Disconnect from hosts
    - Deletes any lingering temp files and disconnects from the remote node
