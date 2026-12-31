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

package distrocfg

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/types/distrocfg/registry"
	"github.com/k0sproject/dig"
)

const (
	// DistroUpstream id
	DistroUpstream = "upstream"

	// upstreamKubeconfig is the fixed path kubeadm writes the cluster admin kubeconfig to.
	upstreamKubeconfig = upstreamConfigDir + "/admin.conf"
	// upstreamConfigDir is the tree kubeadm owns -- pki, the component kubeconfigs, the static
	// pod manifests, kubeadm-config.yaml -- and the whole of what an uninstall removes. Named
	// rather than taken as filepath.Dir of ConfigPath: a Config SetPath moved elsewhere would
	// hand a recursive remove the parent of wherever it was moved to.
	upstreamConfigDir = "/etc/kubernetes"

	// upstreamAPIPort is kubeadm's default apiserver port. A join endpoint has to spell it out, where
	// controlPlaneEndpoint falls back to it.
	upstreamAPIPort = 6443

	// upstreamServiceCIDR is kubeadm's default service subnet, used when the engine config does
	// not set one. Unlike the pod subnet, kubeadm always has this default.
	upstreamServiceCIDR = "10.96.0.0/12"

	// keyPodSubnet and keyServiceSubnet are the engine config keys upstream reads its cluster
	// CIDRs from. There is no cross-engine standard for these names, so they are upstream's own.
	keyPodSubnet     = "podSubnet"
	keyServiceSubnet = "serviceSubnet"
)

// upstreamVersionRegex matches the version kubelet --version prints, e.g. "Kubernetes v1.35.3".
// Unlike rke2/k3s, upstream kubelet carries no engine suffix.
var upstreamVersionRegex = regexp.MustCompile(`v?[0-9]+\.[0-9]+\.[0-9]+`)

// Upstream distro struct. It targets a kubeadm-bootstrapped cluster: plain kubelet/kubeadm/
// kubectl packages and upstream containerd, none of which share rke2/k3s's single config.yaml or
// wharfie registries.yaml, so it implements Distro directly rather than embedding RancherCommon.
type Upstream struct {
	Common
}

var (
	_ Distro               = (*Upstream)(nil)
	_ ImageImporter        = (*Upstream)(nil)
	_ Bootstrapper         = (*Upstream)(nil)
	_ ManifestApplier      = (*Upstream)(nil)
	_ PreStartUpgrader     = (*Upstream)(nil)
	_ PreUninstallResetter = (*Upstream)(nil)
	_ PostUninstallCleaner = (*Upstream)(nil)
	_ RuntimeRestarter     = (*Upstream)(nil)
	_ Snapshotter          = (*Upstream)(nil)
)

func init() {
	registry.RegisterDistroModule(
		func(dis string) bool {
			return dis == DistroUpstream
		},
		func() any {
			return &Upstream{
				Common{
					ID:         DistroUpstream,
					BinaryDir:  "/usr/bin",
					Binary:     "kubectl",
					Config:     kubeadmConfigPath,
					Data:       "/var/lib/kubelet",
					PackageDir: "/var/lib/kubernetes",
					// kubeadm has no separate supervisor; a node joins through the apiserver.
					Supervisor:        upstreamAPIPort,
					ServiceController: "kubelet",
					ServiceWorker:     "kubelet",
				},
			}
		},
	)
}

// AdminCredentials returns the cluster CA certificate and the admin client key pair, read out of
// the admin kubeconfig kubeadm writes on a controller host.
func (d *Upstream) AdminCredentials(host *cluster.Host, dataDir string) (AdminCredentials, error) {
	return adminCredentials(host, d.KubeconfigPath(host, dataDir))
}

// KubeconfigPath returns the path to the admin config kubeadm writes. Unlike rke2/k3s, this path
// does not vary by host or data directory.
func (d *Upstream) KubeconfigPath(_ *cluster.Host, _ string) string {
	return upstreamKubeconfig
}

// KubectlCmdf returns a string that can be executed to interact with the kubernetes cluster.
// kubectl is a plain host binary here, not reached through an engine wrapper.
func (d *Upstream) KubectlCmdf(host *cluster.Host, dataDir string, s string, args ...any) string {
	return fmt.Sprintf(`env "KUBECONFIG=%s" kubectl %s`, d.KubeconfigPath(host, dataDir), fmt.Sprintf(s, args...))
}

// DistroCmdf returns a string that can be used to execute a command directly. Upstream has no
// single engine binary to wrap a command through -- kubeadm, kubelet, and kubectl are three
// separate packages -- so the template is formatted as-is.
func (d *Upstream) DistroCmdf(template string, args ...any) string {
	return fmt.Sprintf(template, args...)
}

// RunningVersion returns the version of kubelet running on the host, if the engine is not
// running it throws an "ErrVersionNotDetected" error
func (d *Upstream) RunningVersion(host *cluster.Host) (string, error) {
	bin, err := host.FS().LookPath("kubelet")
	if err != nil {
		return "", ErrVersionNotDetected
	}
	out, err := host.ExecOutput(fmt.Sprintf(`%s --version`, bin))
	if err != nil {
		return "", ErrVersionNotDetected
	}
	match := upstreamVersionRegex.FindString(out)
	if match == "" {
		return "", ErrVersionNotDetected
	}
	return match, nil
}

// GetClusterCIDR returns the known cluster CIDR blocks. kubeadm's service subnet defaults to
// 10.96.0.0/12 when unset, but it has no pod subnet default -- that is entirely CNI dependent --
// so one is only returned when the engine config sets podSubnet. Trusting nothing is safer here
// than inventing a value the firewall phase would treat as authoritative.
func (d *Upstream) GetClusterCIDR(dis distro.Distro) []string {
	nodeConfig := dis.Spec.Config.Engine.Dup()

	svc := nodeConfig.DigString(config.EngineConfig, keyNetworking, keyServiceSubnet)
	if svc == "" {
		svc = upstreamServiceCIDR
	}

	cidrs := []string{svc}
	if pod := nodeConfig.DigString(config.EngineConfig, keyNetworking, keyPodSubnet); pod != "" {
		cidrs = append(cidrs, pod)
	}
	return cidrs
}

// ConfigureEngine writes the kubeadm-config.yaml this host's role needs, and DesiredFiles' output on
// a host that has yet to join. A node already in the cluster is left to the engine-config-sync phases,
// which find the drift and pair the write with a drain and a restart: writing it here would hide the
// drift from them, and containerd would go on running with the old config.
//
// kubeadm-config.yaml stays out of DesiredFiles because it names the host: the config sync renders
// DesiredFiles once for the whole fleet and would write one node's file over all of them.
func (d *Upstream) ConfigureEngine(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error {
	if !d.IsBootstrapped(host) {
		desired, err := d.DesiredFiles(ctx, host, run, dis)
		if err != nil {
			return err
		}
		for path, file := range desired {
			if err := host.WriteFile(path, string(file.Content), file.Mode); err != nil {
				return fmt.Errorf("writing %s: %w", path, err)
			}
		}
	}

	docs := []dig.Mapping{buildJoinConfiguration(host, run), buildKubeletConfiguration()}
	if host.Metadata.IsLeader {
		docs = []dig.Mapping{buildClusterConfiguration(ctx, dis, run), buildInitConfiguration(host), buildKubeletConfiguration()}
	}
	content, err := marshalYAMLDocs(docs...)
	if err != nil {
		return err
	}
	if err := host.WriteFile(kubeadmConfigPath, string(content), modeConfigFile); err != nil {
		return fmt.Errorf("writing %s: %w", kubeadmConfigPath, err)
	}
	return nil
}

// RestartRuntime enables the container runtime and starts it on the config now on the host.
//
// Unlike rke2 and k3s, whose agent embeds its own containerd and starts it, an upstream host
// depends on a runtime cargoship installs from the package and nothing else brings up. Without it
// `kubeadm init` fails its own preflight -- "could not connect to the container runtime ... dial
// unix /run/containerd/containerd.sock: connect: no such file or directory" -- having installed
// the package and written its configuration, which reads as a cargoship failure rather than as
// the missing service it is.
//
// It is called from Bootstrap rather than from ConfigureEngine, which is the earlier and more
// obvious place and the wrong one: the packages are installed by the Initialize phases, per role,
// after every configuration file has been written, so a host reaching ConfigureEngine has no
// containerd.service to enable yet. A worker shows this plainly -- its packages are not installed
// until the controller is up.
//
// containerd reads config.toml only when it starts, so one that is already running is restarted. That
// is also what the engine-config-sync phases call this for. Containers outlive the restart.
func (d *Upstream) RestartRuntime(ctx context.Context, host *cluster.Host) error {
	if err := host.EnableService(ctx, containerdService); err != nil {
		return fmt.Errorf("enabling %s: %w", containerdService, err)
	}
	if host.ServiceIsRunning(ctx, containerdService) {
		if err := host.RestartService(ctx, containerdService); err != nil {
			return fmt.Errorf("restarting %s: %w", containerdService, err)
		}
		return nil
	}
	if err := host.StartService(ctx, containerdService); err != nil {
		return fmt.Errorf("starting %s: %w", containerdService, err)
	}
	return nil
}

// DesiredFiles returns the full set of engine config files this distro would write: containerd's
// config.toml, crictl.yaml, and a hosts.toml plus any CA certificate per registry cargoship
// configures a mirror, credential, or TLS setting for.
func (d *Upstream) DesiredFiles(_ context.Context, _ *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) (map[string]DesiredFile, error) {
	files := map[string]DesiredFile{}

	configTOML, err := marshalTOML(buildContainerdConfig(dis))
	if err != nil {
		return nil, err
	}
	files[containerdConfigPath] = DesiredFile{Content: configTOML, Mode: modeConfigFile}

	crictlYAML, err := marshalYAML(buildCrictlConfig())
	if err != nil {
		return nil, err
	}
	files[crictlConfigPath] = DesiredFile{Content: crictlYAML, Mode: modeConfigFile}

	for name, hostsConfig := range buildContainerdHostsConfigs(run.Registries) {
		hostsTOML, err := marshalTOML(hostsConfig)
		if err != nil {
			return nil, err
		}
		files[containerdHostsPath(name)] = DesiredFile{Content: hostsTOML, Mode: modeRegistries}
	}

	for path, ca := range registryCAFiles(run.Registries) {
		files[path] = DesiredFile{Content: ca, Mode: modeConfigFile}
	}

	nodeConfig := dis.Spec.Config.Engine.Dup()

	if audit := nodeConfig.DigMapping(config.EngineAudit); len(audit) > 0 {
		audit[keyKind] = "Policy"
		audit[keyAPIVersion] = "audit.k8s.io/v1"
		b, err := marshalYAML(audit)
		if err != nil {
			return nil, err
		}
		files[upstreamAuditFilePath] = DesiredFile{Content: b, Mode: modeConfigFile}
	}

	if pss := nodeConfig.DigMapping(config.EnginePSS); len(pss) > 0 {
		pss[keyKind] = "AdmissionConfiguration"
		pss[keyAPIVersion] = "apiserver.config.k8s.io/v1"
		b, err := marshalYAML(pss)
		if err != nil {
			return nil, err
		}
		files[upstreamPSSFilePath] = DesiredFile{Content: b, Mode: modeConfigFile}
	}

	if path, df, ok, err := DistroReleaseDesiredFile(dis, files); err != nil {
		return nil, err
	} else if ok {
		files[path] = df
	}

	return files, nil
}

// ManagedDirs returns the directories cargoship created on a host: the shared CA directory
// registryCAFiles writes to.
func (d *Upstream) ManagedDirs() []ManagedDir {
	return []ManagedDir{
		{Path: registryTLSDir},
	}
}

// ImportImages imports every image tarball staged under path into containerd's k8s.io image
// store. Unlike rke2/k3s, upstream's containerd has no agent watching that directory on its own,
// so cargoship has to trigger the import itself.
func (d *Upstream) ImportImages(host *cluster.Host, path string) error {
	tarballs, err := imageTarballs(host, path)
	if err != nil {
		return err
	}
	for _, tarball := range tarballs {
		if _, err := host.SudoExecOutput("ctr -n k8s.io images import " + tarball); err != nil {
			return fmt.Errorf("importing image tarball %s: %w", tarball, err)
		}
	}
	return nil
}

// imageTarballs lists the image tarballs staged in dir, or none when the package staged no images.
func imageTarballs(host *cluster.Host, dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	// Stat, because ReadDir reports a directory that is not there as a failed command.
	if _, err := host.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	entries, err := host.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("listing the images staged in %s: %w", dir, err)
	}
	var tarballs []string
	for _, entry := range entries {
		// The directory also holds the marker file phase 50 honours, which is not an image.
		if !entry.IsDir() && strings.Contains(entry.Name(), ".tar") {
			tarballs = append(tarballs, filepath.Join(dir, entry.Name()))
		}
	}
	return tarballs, nil
}

// ManifestPaths returns the on-host manifest paths the package declares for cargoship to kubectl
// apply, e.g. a CNI. Delivery of those files is Config.Files' job; this is only the list of what
// to apply.
func (d *Upstream) ManifestPaths(dis distro.Distro) []string {
	return dis.Spec.Config.Manifests
}

// CleanupPaths returns the paths an uninstall removes from a host: the kubernetes config
// directory, the kubelet data directory, and the staged package directory, all of which
// upstream owns outright.
func (d *Upstream) CleanupPaths() []string {
	return removablePaths(d.DataDirPath(), upstreamConfigDir, d.PackageStagingDir(), "/etc/cni/net.d")
}

// JoinTokenPathAgent returns the path of the token to join the cluster as a worker. kubeadm has
// no static agent-join-token file -- tokens are short-lived and minted on demand with
// `kubeadm token create` -- so there is nothing to point at yet.
func (d *Upstream) JoinTokenPathAgent() string {
	return ""
}

// StopControllerService stops the controller service on the host. Controller and worker are the
// same kubelet service, and unlike rke2/k3s there is no embedded containerd or killall script to
// account for.
func (d *Upstream) StopControllerService(h *cluster.Host) error {
	return stopIfRunning(h, d.GetControllerService())
}

// StopWorkerService stops the worker service on the host.
func (d *Upstream) StopWorkerService(h *cluster.Host) error {
	return stopIfRunning(h, d.GetWorkerService())
}

// stopIfRunning stops the named service only when it is running, so a reset over a host that
// never got that far is a no-op rather than a failure.
//
// systemd exits 5 with "Unit kubelet.service not loaded" for a service whose package was never
// installed, and that is the ordinary state of a worker when a run failed before the controller
// came up: its packages are staged under the package directory and nothing has been installed
// from them. A reset has to be re-runnable over exactly that host -- it is the one an operator
// reaches for when an apply failed half way -- and the uninstall that follows still has files to
// remove whether or not a service was ever loaded. The rancher modules take the same guard, in
// RancherCommon.stopService.
func stopIfRunning(h *cluster.Host, service string) error {
	ctx := context.Background()
	if !h.ServiceIsRunning(ctx, service) {
		return nil
	}
	return h.StopService(ctx, service)
}
