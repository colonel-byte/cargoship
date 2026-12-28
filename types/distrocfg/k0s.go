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
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/types/distrocfg/registry"
	"github.com/k0sproject/dig"
	"github.com/zarf-dev/zarf/src/pkg/logger"
)

const (
	// DistroK0s id
	DistroK0s = "k0s"

	k0sConfigDir = "/etc/k0s"
	k0sDataDir   = "/var/lib/k0s"
	k0sRunDir    = "/run/k0s"

	// k0sAuditFilePath and k0sPSSFilePath are world-readable: the API server runs as its own user.
	k0sAuditFilePath = k0sConfigDir + "/audit.yaml"
	k0sPSSFilePath   = k0sConfigDir + "/pss.yaml"
	modeK0sAPIServer = "0644"

	// k0sRegistryDropIn points k0s's containerd at the hosts.toml files under k0sCertsDir.
	k0sRegistryDropIn = k0sConfigDir + "/containerd.d/cargoship-registry.toml"
	k0sCertsDir       = k0sConfigDir + "/containerd.d/certs.d"

	// k0sJoinPort is where a controller serves the API another controller joins through.
	k0sJoinPort = 9443

	k0sPodCIDR     = "10.244.0.0/16"
	k0sServiceCIDR = "10.96.0.0/12"
)

// k0sVersionRegex matches what `k0s version` prints, e.g. "v1.37.4+k0s.0".
var k0sVersionRegex = regexp.MustCompile(`v[0-9]+\.[0-9]+\.[0-9]+\S*`)

// ErrK0sRegistriesNeedContainerd2 is returned when registries are configured for a k0s too old for them.
var ErrK0sRegistriesNeedContainerd2 = errors.New("registries need k0s 1.36 or newer")

// K0s targets a cluster run by the single k0s binary, which embeds containerd and the control
// plane. Its `.spec.config.engine.config` is the body of k0s's own ClusterConfig `spec`.
type K0s struct {
	Common
}

var (
	_ Distro               = (*K0s)(nil)
	_ Bootstrapper         = (*K0s)(nil)
	_ PreUninstallResetter = (*K0s)(nil)
	_ MemberRemover        = (*K0s)(nil)
)

func newK0s() *K0s {
	return &K0s{
		Common{
			ID:                DistroK0s,
			BinaryDir:         "/usr/local/bin",
			Binary:            "k0s",
			Config:            k0sConfigDir + "/k0s.yaml",
			Data:              k0sDataDir,
			Supervisor:        k0sJoinPort,
			ServiceController: "k0scontroller",
			ServiceWorker:     "k0sworker",
		},
	}
}

func init() {
	registry.RegisterDistroModule(
		func(dis string) bool {
			return dis == DistroK0s
		},
		func() any {
			return newK0s()
		},
	)
}

// AdminCredentials returns the cluster CA certificate and the admin client key pair from a controller.
func (d *K0s) AdminCredentials(host *cluster.Host, dataDir string) (AdminCredentials, error) {
	return adminCredentials(host, d.KubeconfigPath(host, dataDir))
}

// KubeconfigPath returns the path of the admin kubeconfig k0s writes on a controller.
func (d *K0s) KubeconfigPath(_ *cluster.Host, _ string) string {
	return d.Data + "/pki/admin.conf"
}

// KubectlCmdf returns a kubectl command run through the k0s binary, which embeds it.
func (d *K0s) KubectlCmdf(host *cluster.Host, dataDir string, s string, args ...any) string {
	return fmt.Sprintf(`env "KUBECONFIG=%s" %s kubectl %s`, d.KubeconfigPath(host, dataDir), d.BinaryPath(), fmt.Sprintf(s, args...))
}

// DistroCmdf returns a command run through the k0s binary, by its full path: sudo's PATH on an
// enterprise Linux host leaves /usr/local/bin out.
func (d *K0s) DistroCmdf(template string, args ...any) string {
	return d.BinaryPath() + " " + fmt.Sprintf(template, args...)
}

// RunningVersion returns the version of the k0s binary on the host, or ErrVersionNotDetected.
func (d *K0s) RunningVersion(host *cluster.Host) (string, error) {
	if !host.FileExist(d.BinaryPath()) {
		return "", ErrVersionNotDetected
	}
	out, err := host.ExecOutput(d.DistroCmdf("version"))
	if err != nil {
		return "", ErrVersionNotDetected
	}
	if v := k0sVersionRegex.FindString(out); v != "" {
		return v, nil
	}
	return "", ErrVersionNotDetected
}

// GetClusterCIDR returns the service and pod networks, with k0s's defaults for the ones not set.
func (d *K0s) GetClusterCIDR(dis distro.Distro) []string {
	engine := dis.Spec.Config.Engine.Dup()
	network := func(keys ...string) string {
		return engine.DigString(append([]string{config.EngineConfig, "network"}, keys...)...)
	}
	cidrs := []string{
		orDefault(network("serviceCIDR"), k0sServiceCIDR),
		orDefault(network("podCIDR"), k0sPodCIDR),
	}
	for _, key := range []string{"IPv6serviceCIDR", "IPv6podCIDR"} {
		if v6 := network("dualStack", key); v6 != "" {
			cidrs = append(cidrs, v6)
		}
	}
	return cidrs
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// ConfigureEngine writes DesiredFiles and, on a controller, this host's k0s.yaml.
//
// DesiredFiles is skipped on a running node: k0s reloads its containerd drop-ins on change, so
// they are left to the engine-config-sync phases, which drain the node first.
func (d *K0s) ConfigureEngine(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error {
	if host.IsController() {
		// The API server's user has to reach its files in here, whatever umask the host sets.
		if err := host.SudoExec("install -d -m 0755 " + k0sConfigDir); err != nil {
			return fmt.Errorf("creating %s: %w", k0sConfigDir, err)
		}
	}
	if !host.ServiceIsRunning(ctx, d.serviceFor(host)) {
		desired, err := d.DesiredFiles(ctx, host, run, dis)
		if err != nil {
			return err
		}
		if err := RemoveStaleFiles(host, desired); err != nil {
			logger.From(ctx).Warn("failed to remove stale files", "host", host, "error", err)
		}
		for path, file := range desired {
			if err := host.WriteFile(path, string(file.Content), file.Mode); err != nil {
				return fmt.Errorf("writing %s: %w", path, err)
			}
		}
	}

	if !host.IsController() {
		return nil
	}
	content, err := marshalYAML(buildK0sConfig(ctx, host, run, dis))
	if err != nil {
		return err
	}
	if err := host.WriteFile(d.ConfigPath(), string(content), modeConfigFile); err != nil {
		return fmt.Errorf("writing %s: %w", d.ConfigPath(), err)
	}
	return nil
}

// buildK0sConfig renders the ClusterConfig for one controller: the package's own keys, plus the
// addresses and certificate names cargoship knows from the inventory. A key the package set wins.
func buildK0sConfig(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) dig.Mapping {
	engine := dis.Spec.Config.Engine.Dup()
	spec := engine.DigMapping(config.EngineConfig)
	validateNestedEngineConfig(ctx, DistroK0s, dis.Spec.Version, spec)

	api := spec.DigMapping("api")
	setIfUnset(api, "address", host.PrivateAddress)
	// k0s rejects an external address alongside its own node-local load balancer.
	if spec.Dig("network", "nodeLocalLoadBalancing", "enabled") != true {
		setIfUnset(api, "externalAddress", run.LoadBalancer)
	}
	if sans := k0sSANs(api["sans"], run.ControllerTLS); len(sans) > 0 {
		api["sans"] = sans
	}

	if len(engine.DigMapping(config.EngineAudit)) > 0 {
		args := api.DigMapping("extraArgs")
		args["audit-policy-file"] = k0sAuditFilePath
		setIfUnset(args, "audit-log-path", "-")
	}
	if len(engine.DigMapping(config.EnginePSS)) > 0 {
		api.DigMapping("extraArgs")["admission-control-config-file"] = k0sPSSFilePath
	}

	// Without a peer address, etcd advertises the default route's, which a multi-homed fleet can share.
	if host.PrivateAddress != "" && orDefault(spec.DigString("storage", "type"), "etcd") == "etcd" {
		setIfUnset(spec.DigMapping("storage", "etcd"), "peerAddress", host.PrivateAddress)
	}

	return dig.Mapping{
		keyAPIVersion: "k0s.k0sproject.io/v1beta1",
		keyKind:       "ClusterConfig",
		"metadata":    dig.Mapping{"name": "k0s"},
		"spec":        spec,
	}
}

func setIfUnset(m dig.Mapping, key, value string) {
	if _, ok := m[key]; !ok && value != "" {
		m[key] = value
	}
}

// k0sSANs merges the package's certificate names with cargoship's, without blanks or repeats.
func k0sSANs(packaged any, names []string) []string {
	var sans []string
	add := func(name string) {
		if name != "" && !slices.Contains(sans, name) {
			sans = append(sans, name)
		}
	}
	switch v := packaged.(type) {
	case []any:
		for _, name := range v {
			add(fmt.Sprint(name))
		}
	case []string:
		for _, name := range v {
			add(name)
		}
	}
	for _, name := range names {
		add(name)
	}
	return sans
}

// DesiredFiles returns the registry settings every host carries, and the API server's audit and
// pod security files on a controller.
func (d *K0s) DesiredFiles(_ context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) (map[string]DesiredFile, error) {
	files := map[string]DesiredFile{}

	if hosts := buildContainerdHostsConfigs(run.Registries); len(hosts) > 0 {
		// shortcut: k0s 1.35 carries containerd 1.7, whose drop-in would stop an upgraded node; drop this check with 1.35.
		if v, err := semver.NewVersion(dis.Spec.Version); err == nil && v.Minor() < 36 {
			return nil, fmt.Errorf("%w, this package carries %s", ErrK0sRegistriesNeedContainerd2, dis.Spec.Version)
		}
		dropIn, err := marshalTOML(dig.Mapping{
			"version": 3,
			"plugins": dig.Mapping{
				"io.containerd.cri.v1.images": dig.Mapping{
					"registry": dig.Mapping{"config_path": k0sCertsDir},
				},
			},
		})
		if err != nil {
			return nil, err
		}
		files[k0sRegistryDropIn] = DesiredFile{Content: dropIn, Mode: modeConfigFile}

		for name, hostsConfig := range hosts {
			hostsTOML, err := marshalTOML(hostsConfig)
			if err != nil {
				return nil, err
			}
			files[filepath.Join(k0sCertsDir, name, "hosts.toml")] = DesiredFile{Content: hostsTOML, Mode: modeRegistries}
		}
	}

	for path, ca := range registryCAFiles(run.Registries) {
		files[path] = DesiredFile{Content: ca, Mode: modeConfigFile}
	}

	if host.IsController() {
		engine := dis.Spec.Config.Engine.Dup()
		for _, doc := range []struct {
			key, path, kind, apiVersion string
		}{
			{config.EngineAudit, k0sAuditFilePath, "Policy", "audit.k8s.io/v1"},
			{config.EnginePSS, k0sPSSFilePath, "AdmissionConfiguration", "apiserver.config.k8s.io/v1"},
		} {
			body := engine.DigMapping(doc.key)
			if len(body) == 0 {
				continue
			}
			body[keyKind] = doc.kind
			body[keyAPIVersion] = doc.apiVersion
			b, err := marshalYAML(body)
			if err != nil {
				return nil, err
			}
			files[doc.path] = DesiredFile{Content: b, Mode: modeK0sAPIServer}
		}
	}

	if path, df, ok, err := DistroReleaseDesiredFile(dis, files); err != nil {
		return nil, err
	} else if ok {
		files[path] = df
	}

	return files, nil
}

// ManagedDirs returns the shared CA directory registryCAFiles writes to.
func (d *K0s) ManagedDirs() []ManagedDir {
	return []ManagedDir{
		{Path: registryTLSDir},
	}
}

// CleanupPaths returns what `k0s reset` leaves behind, and its own directories in case it did not run.
func (d *K0s) CleanupPaths() []string {
	return removablePaths(d.DataDirPath(), k0sConfigDir, k0sRunDir, kubeletDir, "/etc/cni/net.d")
}

// JoinTokenPathAgent is empty: k0s mints a join token on demand, so no file holds one.
func (d *K0s) JoinTokenPathAgent() string {
	return ""
}

// StopControllerService stops the controller service on the host.
func (d *K0s) StopControllerService(h *cluster.Host) error {
	return stopIfRunning(h, d.GetControllerService())
}

// StopWorkerService stops the worker service on the host.
func (d *K0s) StopWorkerService(h *cluster.Host) error {
	return stopIfRunning(h, d.GetWorkerService())
}

func (d *K0s) serviceFor(host *cluster.Host) string {
	if host.IsController() {
		return d.GetControllerService()
	}
	return d.GetWorkerService()
}

// k0sNodeName is the name the host's node registers under. Kubernetes lowercases node names.
func k0sNodeName(host *cluster.Host) string {
	return strings.ToLower(host.Metadata.Hostname)
}
