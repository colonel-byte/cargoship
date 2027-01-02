// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package distrocfg defines the standard interface that all distro config settings
package distrocfg

import (
	"context"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
)

// DesiredFile is one engine config file a distro wants on a host: its content, and the mode it
// is written with. The mode travels with the content because it varies per file -- a file the
// engine reads as a group member is not written like one holding credentials.
type DesiredFile struct {
	// Content is the full desired content of the file.
	Content []byte
	// Mode is the file mode as chmod spells it, e.g. "0600".
	Mode string
	// NoRestart indicates changes to this file do not require draining or restarting the engine.
	NoRestart bool
}

// Distro interface for any distro object
type Distro interface {
	// AdminCredentials returns the cluster CA certificate and the admin client key pair
	// for a given controller host and data directory
	AdminCredentials(*cluster.Host, string) (AdminCredentials, error)
	// BinaryName returns the engine binary name
	BinaryName() string
	// BinaryPath returns the full path to the engine binary
	BinaryPath() string
	// CleanupPaths returns every path on a host the engine owns outright, for an uninstall
	// to remove recursively. Paths that are unset or too broad to safely remove are left out.
	CleanupPaths() []string
	// ConfigPath returns the full path of the engine's own config file. The directory holding
	// it is filepath.Dir of this -- there is no separate accessor for it.
	ConfigPath() string
	// SupervisorPort returns the port a joining node registers with the cluster on.
	SupervisorPort() int
	// SupervisorURL returns the URL a node joins the cluster through, for the host serving it.
	SupervisorURL(name string) string
	// ConfigureEngine does distro specific configuration on a host
	ConfigureEngine(context.Context, *cluster.Host, cluster.RuntimeMeta, distro.Distro) error
	// DataDirPath returns the full path for the data directory used by the engine
	DataDirPath() string
	// DesiredFiles returns the full set of engine config files (path -> desired file) this
	// distro would write for the given host/run/dis state -- e.g. registries.yaml, audit.yaml,
	// pss.yaml -- used both to pre-seed a fresh host and, by the engine-config-sync phases, to
	// detect drift on an already-running host.
	DesiredFiles(context.Context, *cluster.Host, cluster.RuntimeMeta, distro.Distro) (map[string]DesiredFile, error)
	// ManagedDirs returns the directories cargoship created on a host and owns outright, which an
	// uninstall removes. A distro that keeps no such directory returns nil.
	ManagedDirs() []ManagedDir
	// PackageStagingDir returns the directory staged .rpm/.deb package files are uploaded to,
	// so the uninstall phase knows where to recover installed package names from. A distro that
	// installs from a single binary rather than staged package files shares this with
	// DataDirPath, since nothing else uses the value.
	PackageStagingDir() string
	// DistroCmdf returns a string that can be used to execute commands on the core engine binary
	DistroCmdf(string, ...any) string
	// GetClusterCIDR returns a string array with the all the known cluster cidr blocks
	GetClusterCIDR(distro.Distro) []string
	// GetControllerService returns the name of the controller service
	GetControllerService() string
	// GetWorkerService returns the name of the worker service
	GetWorkerService() string
	// JoinTokenPath returns the path of the token to join the cluster
	JoinTokenPath() string
	// JoinTokenPathAgent returns the path of the token to join the cluster.
	// Distro's like RKE2 and K3S allow for agent tokens, so this allows for some level of access control if a node is allowed to be a controller or an agent.
	JoinTokenPathAgent() string
	// KubeconfigPath returns the path to the admin config for a given
	KubeconfigPath(*cluster.Host, string) string
	// KubectlCmdf returns a string with that can be executed to interact with the kubernetes cluster
	KubectlCmdf(*cluster.Host, string, string, ...any) string
	// RunningVersion returns the version of the distro being ran, if the engine is not running it throws an "ErrVersionNotDetected" error
	RunningVersion(*cluster.Host) (string, error)
	// StopControllerService stops the controller service on the host
	StopControllerService(*cluster.Host) error
	// StopWorkerService stops the controller service on the host
	StopWorkerService(*cluster.Host) error
}

// ImageImporter is implemented by a distro whose engine does not import uploaded image tarballs
// on its own, so cargoship must trigger the import itself. rke2 and k3s's own agents import
// automatically outside cargoship's control and do not implement this; a distro without an
// agent to do that -- plain kubeadm's upstream containerd, say -- does.
type ImageImporter interface {
	// ImportImages imports every image tarball staged under path into the engine's image store. The
	// runtime has to be running, so a Bootstrapper calls it itself on a host that has yet to join.
	ImportImages(host *cluster.Host, path string) error
}

// Bootstrapper is implemented by a distro whose cluster formation is a one-shot command rather
// than a service to start -- kubeadm init/join, unlike rke2/k3s's single config.yaml + systemd
// service. InitializeControllers/InitializeWorkers call Bootstrap instead of starting the
// service, and ask IsBootstrapped instead of checking service state, when a distro implements
// this, the same optional-interface pattern ImageImporter uses.
type Bootstrapper interface {
	// IsBootstrapped reports whether host has already formed or joined the cluster, so a re-run
	// is a no-op instead of re-running the bootstrap command.
	IsBootstrapped(host *cluster.Host) bool
	// Bootstrap forms the cluster (the leader) or joins it (every other host).
	Bootstrap(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error
}

// PreStartUpgrader is implemented by a distro whose upgrade needs a step of its own before the
// service moves to the new version -- kubeadm upgrade, unlike rke2/k3s where a plain restart on the
// new binary is enough. UpgradeHosts calls it, when implemented, before the node is drained and its
// service stopped. Same optional-interface pattern as Bootstrapper.
type PreStartUpgrader interface {
	// PreStartUpgrade runs with the new packages uploaded and the old service still running.
	PreStartUpgrade(ctx context.Context, host *cluster.Host, dis distro.Distro) error
}

// PreUninstallResetter is implemented by a distro that must tear down its own cluster membership
// before its packages are removed -- kubeadm reset, unlike rke2/k3s where uninstalling the package
// is the whole story. UninstallEngine calls it, when implemented, before resolving package names
// and removing them. Same optional-interface pattern as PreStartUpgrader.
type PreUninstallResetter interface {
	// PreUninstallReset runs before packages are resolved and removed.
	PreUninstallReset(ctx context.Context, host *cluster.Host) error
}

// PostUninstallCleaner is implemented by a distro whose packages leave files behind that are only
// safe to remove once the package is gone. UninstallEngine calls it after removing the packages.
type PostUninstallCleaner interface {
	// PostUninstallClean runs after packages are removed.
	PostUninstallClean(host *cluster.Host) error
}

// RuntimeRestarter is implemented by a distro whose container runtime is a service of its own, so
// restarting the engine does not make it read a changed config. The engine-config-sync phases call it
// between writing the files and starting the engine.
type RuntimeRestarter interface {
	// RestartRuntime leaves the runtime running on the config now on the host.
	RestartRuntime(ctx context.Context, host *cluster.Host) error
}

// ManifestApplier is implemented by a distro whose package can declare raw manifests -- typically
// a CNI -- that cargoship applies with kubectl once the leader is reachable, instead of rendering
// them into a HelmChartConfig an embedded controller reconciles (rancher_common.go's
// helmChartConfigs). Same optional-interface pattern as ImageImporter/Bootstrapper.
type ManifestApplier interface {
	// ManifestPaths returns the on-host paths to kubectl apply, in order. Empty when the package
	// declares none.
	ManifestPaths(dis distro.Distro) []string
}

// MemberRemover is implemented by a distro whose controllers keep their etcd membership when their
// node is deleted. The delete phase calls it, when implemented, on a controller that stays: a
// member asked to remove itself can shut down before it answers. Same optional-interface pattern
// as PreUninstallResetter, which runs after it.
type MemberRemover interface {
	// RemoveMember takes host out of the etcd cluster through leader. A host that has already left is not an error.
	RemoveMember(ctx context.Context, leader, host *cluster.Host) error
}

// Snapshotter is implemented by a distro cargoship can take an etcd snapshot of on demand. k0s does
// not implement it yet. Same optional-interface pattern as MemberRemover.
type Snapshotter interface {
	// SaveSnapshot saves a snapshot of host's etcd member under name, which must pass
	// ValidateSnapshotName, and returns the engine's own output.
	SaveSnapshot(ctx context.Context, host *cluster.Host, name string) (string, error)
	// ListSnapshots returns the engine's own listing of the snapshots host holds. It changes nothing.
	ListSnapshots(ctx context.Context, host *cluster.Host) (string, error)
}

// Restorer is implemented by a distro cargoship can restore an etcd snapshot on, in place, as a
// one-member cluster. Experimental. k0s does not implement it. Same optional-interface pattern as Snapshotter.
type Restorer interface {
	// CheckSnapshot reports whether host can restore the snapshot file at path. It changes nothing,
	// and is run before anything is stopped.
	CheckSnapshot(ctx context.Context, host *cluster.Host, path string) error
	// StopDatastore stops etcd and the API server on host, so that no controller serves the state
	// being replaced. It is run on every controller before RestoreSnapshot is run on one of them.
	StopDatastore(ctx context.Context, host *cluster.Host) error
	// RestoreSnapshot replaces host's etcd data with the snapshot file at path on that host, which
	// must pass ValidateSnapshotPath, and returns the engine's own output. The host is left as the
	// only etcd member; every other controller has to be reset and joined again.
	RestoreSnapshot(ctx context.Context, host *cluster.Host, path string) (string, error)
}
