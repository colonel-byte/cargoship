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
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	"github.com/colonel-byte/cargoship/pkg/engineconfig/gen"
	"github.com/colonel-byte/cargoship/pkg/riglogger"
	"github.com/k0sproject/dig"
	"github.com/zarf-dev/zarf/src/pkg/logger"
	"github.com/zarf-dev/zarf/src/pkg/transform"
	"gopkg.in/yaml.v3"
)

// RancherCommon is a parent object for both RKE2 and k3s distros
type RancherCommon struct {
	Common
}

var (
	// rancherVersionRegex matches the version rke2 and k3s print, which always carries a
	// distro suffix -- v1.36.4+k3s1, v1.35.8+rke2r1. Other distros print their version
	// differently and parse it themselves.
	rancherVersionRegex = regexp.MustCompile(`v?[0-9]+\.[0-9]+\.[0-9]+\+[a-z0-9]+`)

	controllerArgs = []string{
		keyKubeAPI,
		keyKubeConMan,
		keyKubeScheduler,
		keyETCD,
	}
)

const (
	// modeConfigFile is the mode of an engine config file cargoship writes. Only root reads
	// these: they carry the cluster's audit and admission policy, and the CA certificates the
	// engine verifies registries with.
	modeConfigFile = "0600"
	// modeRegistries is the mode of registries.yaml. It is group readable, since the engine is
	// not the only thing on a node that pulls images -- a debugging `crictl pull` run under the
	// engine's group needs the same mirror list -- while the credentials in it stay off limits
	// to everyone else.
	modeRegistries = "0640"
)

// helmChartConfigSuffix is what cargoship names the HelmChartConfig it writes for a chart, and
// what tells its files apart from the engine's own in the same directory.
const helmChartConfigSuffix = "-config.yaml"

// registryTLSDir is where cargoship writes CA certificates given inline in the cluster
// configuration. It is cargoship's own directory rather than the engine's, since these files
// are cargoship's to create, replace, and remove.
const registryTLSDir = "/etc/cargoship/tls"

// Keys used in the files this file writes, kept in one place so a rename cannot silently
// change what an engine reads. Three files are involved: config.yaml (engine flags), the
// manifests written under the data directory, and registries.yaml (mirrors and credentials,
// documented at https://docs.rke2.io/install/private_registry). Names are sorted, so keys for
// different files sit next to each other.
const (
	// keyAPIVersion is the apiVersion of a manifest cargoship writes: a HelmChartConfig, the
	// audit policy, or the pod security admission configuration.
	keyAPIVersion = "apiVersion"
	// keyAgentToken points config.yaml at the file holding the token an agent joins with.
	keyAgentToken = "agent-token-file"
	// keyAudit points config.yaml at the audit policy file the apiserver loads.
	keyAudit = "audit-policy-file"
	// keyAuth names both the auth section of a configs entry and, inside it, the base64
	// "username:password" credential. The engines spell both the same way.
	keyAuth = "auth"
	// keyCAFile is the tls key holding the path on the host to the CA bundle that verifies the
	// registry certificate.
	keyCAFile = "ca_file"
	// keyCIDRPod is the config.yaml key holding the pod network range.
	keyCIDRPod = "cluster-cidr"
	// keyCIDRSVC is the config.yaml key holding the service network range.
	keyCIDRSVC = "service-cidr"
	// keyCertFile is the tls key holding the path on the host to the client certificate the
	// registry authenticates the host with.
	keyCertFile = "cert_file"
	// keyConfigs is the registries.yaml section holding auth and tls per mirror, keyed by the
	// mirror's host and port rather than by the registry name.
	keyConfigs = "configs"
	// keyDataDir is the config.yaml key holding the directory the engine keeps its state in.
	keyDataDir = "data-dir"
	// keyDisable is the config.yaml key naming the bundled charts the engine must not install.
	// Both engines accept it on a server only, so validateEngineConfig drops it from an agent's
	// config.yaml on its own.
	keyDisable = "disable"
	// keyETCD passes flags through to etcd. Controllers only.
	keyETCD = "etcd-arg"
	// keyEmbeddedRegistry is the config.yaml key that turns on the engine's embedded registry
	// mirror (Spegel). Servers only.
	keyEmbeddedRegistry = "embedded-registry"
	// keyEndpoint is the mirrors key holding the addresses to pull from, in order.
	keyEndpoint = "endpoint"
	// keyIdentityToken is the auth key holding a token the registry issued, as opposed to a
	// password. The engine exchanges it with the registry for a bearer token.
	keyIdentityToken = "identity_token"
	// keyInsecureSkipVerify is the tls key that turns certificate verification off for one
	// registry.
	keyInsecureSkipVerify = "insecure_skip_verify"
	// keyKeyFile is the tls key holding the path on the host to the client private key that goes
	// with keyCertFile.
	keyKeyFile = "key_file"
	// keyKind is the kind of a manifest cargoship writes, alongside keyAPIVersion.
	keyKind = "kind"
	// keyKubeAPI passes flags through to the apiserver. Controllers only.
	keyKubeAPI = "kube-apiserver-arg"
	// keyKubeConMan passes flags through to the controller manager. Controllers only.
	keyKubeConMan = "kube-controller-manager-arg"
	// keyKubeScheduler passes flags through to the scheduler. Controllers only.
	keyKubeScheduler = "kube-scheduler-arg"
	// keyKubeletArg passes flags through to the kubelet.
	keyKubeletArg = "kubelet-arg"
	// keyMetadata is the metadata of a manifest cargoship writes: its name and namespace.
	keyMetadata = "metadata"
	// keyMirrors is the registries.yaml section mapping a registry name to where pulls for it
	// go instead.
	keyMirrors = "mirrors"
	// keyNodeLabel is the config.yaml key holding the labels the node registers with.
	keyNodeLabel = "node-label"
	// keyNodeIP is the config.yaml key holding the address the node registers under, and the
	// one its etcd member advertises to its peers.
	keyNodeIP = "node-ip"
	// keyNodeName is the config.yaml key holding the name the node registers under.
	keyNodeName = "node-name"
	// keyNodeTaint is the config.yaml key holding the taints the node registers with.
	keyNodeTaint = "node-taint"
	// keyPassword is the auth key holding a registry password. Written only when there is no
	// username to pair it with, since a pair is encoded under keyAuth instead.
	keyPassword = "password"
	// keyPodSec points config.yaml at the pod security admission configuration file.
	keyPodSec = "pod-security-admission-config-file"
	// keyRewrite is the mirrors key mapping a regex to a replacement, applied to the image name
	// before it is pulled from that mirror.
	keyRewrite = "rewrite"
	// keyServer is the config.yaml key holding the URL of the controller a joining node
	// registers with.
	keyServer = "server"
	// keySpec is the spec of a manifest cargoship writes, holding the Helm values.
	keySpec = "spec"
	// keyTLS is the config.yaml key listing the extra names and addresses that go on the
	// controller's TLS certificate.
	keyTLS = "tls-san"
	// keyTLSConfig is the configs section holding one registry's TLS settings.
	keyTLSConfig = "tls"
	// keyTokenFile points config.yaml at the file holding the token a controller joins with.
	keyTokenFile = "token-file"
	// keyUsername is the auth key holding a registry username. Written only when there is no
	// password to pair it with, since a pair is encoded under keyAuth instead.
	keyUsername = "username"
)

// Both RKE2 and k3s share similar logic on how to configure the Kubernetes Engine.
// config.yaml:
// we look at `.spec.config.engine.config`, to determine the the globally shared config across all nodes
// audit-config.yaml:
// we look at `.spec.config.engine.audit`, to determine the kubelet audit settings. There is no validation done at this time, please reference: https://kubernetes.io/docs/reference/config-api/apiserver-audit.v1/#audit-k8s-io-v1-Policy
// if `.spec.config.engine.audit` is present we will add/overwrite "audit-policy-file" with the value of "/etc/rancher/rke2/audit.yaml"
// pss.yaml:
// we look at `.spec.config.engine.podSecurity`, to determine the "pod security admission" that will be enforced by the kubelet. There is no validation done at this time, please reference: https://kubernetes.io/docs/concepts/security/pod-security-admission/
// if `.spec.config.engine.podSecurity` is present we will add/overwrite "pod-security-admission-config-file" with the value of "/etc/rancher/rke2/pss.yaml"
// k3s has no such keys, so there both become API server flags in "/etc/rancher/k3s/config.yaml.d/cargoship-api-policy.yaml"
// if `.spec.config.engine.manifest` is present we will create files under
// registries.yaml:
// we look at the cluster document's `.spec.config.registries`, to determine registry mirrors and their credentials.
// if any are present we write "/etc/rancher/(rke2|k3s)/registries.yaml" with a "mirrors" entry per registry, a
// "rewrite" entry per mirror when `.proxy.rewrite` is set, and a "configs" entry with auth when credentials are set.

// ConfigureEngine does distro specific configuration on a host
func (d *RancherCommon) ConfigureEngine(ctx context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) error {
	nodeConfig := dis.Spec.Config.Engine.Dup()

	nodeConfig.DigMapping(config.EngineConfig)[keyNodeName] = host.Hostname
	nodeConfig.DigMapping(config.EngineConfig)[keyDataDir] = d.Data
	setNodeIP(nodeConfig.DigMapping(config.EngineConfig), host)

	if len(host.Engine.NodeLabels) > 0 {
		nodeConfig.DigMapping(config.EngineConfig)[keyNodeLabel] = NodeLabelsMapToList(host.Engine.NodeLabels)
	}
	if len(host.Engine.NodeTaints) > 0 {
		nodeConfig.DigMapping(config.EngineConfig)[keyNodeTaint] = host.Engine.NodeTaints
	}
	setProviderID(nodeConfig.DigMapping(config.EngineConfig), host)

	if host.IsController() {
		nodeConfig.DigMapping(config.EngineConfig)[keyTLS] = run.ControllerTLS
		nodeConfig.DigMapping(config.EngineConfig)[keyTokenFile] = d.JoinTokenPath()
		nodeConfig.DigMapping(config.EngineConfig)[keyAgentToken] = d.JoinTokenPathAgent()

		if !host.FileExist(d.JoinTokenPath()) {
			if err := host.WriteFile(d.JoinTokenPath(), run.ControllerToken, "0600"); err != nil {
				logger.From(ctx).Warn("failed to write file", "host", host)
				return err
			}
		} else {
			if value, err := host.ReadFile(d.JoinTokenPath()); err == nil {
				run.ControllerToken = value
			}
		}

		if !host.Metadata.IsLeader {
			nodeConfig.DigMapping(config.EngineConfig)[keyServer] = d.SupervisorURL(run.Leader.Configurer.LongHostname(run.Leader))
		}

		if nodeConfig.DigString(config.EngineConfig, "profile") != "" {
			if v, err := host.ExecOutput("getent passwd etcd"); err != nil && v == "" {
				logger.From(ctx).Info("need to create an etcd user for profile", "host", host.String())
				// need to relook into how to structure the `sudo` section
				err := host.Exec("sudo useradd --no-create-home --shell /sbin/nologin --system --user-group etcd")
				if err != nil {
					logger.From(ctx).Warn("failed to create", "user", "etcd")
				}
			}
		}
	} else {
		nodeConfig.DigMapping(config.EngineConfig)[keyTokenFile] = d.JoinTokenPathAgent()
		for _, v := range controllerArgs {
			delete(nodeConfig.DigMapping(config.EngineConfig), v)
		}
		nodeConfig.DigMapping(config.EngineConfig)[keyServer] = d.SupervisorURL(run.LoadBalancer)
	}
	if !host.FileExist(d.JoinTokenPathAgent()) {
		if err := host.WriteFile(d.JoinTokenPathAgent(), run.AgentToken, "0600"); err != nil {
			logger.From(ctx).Warn("failed to write file", "host", host)
			return err
		}
	} else {
		if value, err := host.ReadFile(d.JoinTokenPathAgent()); err == nil {
			run.AgentToken = value
		}
	}

	// k3s has neither key; apiPolicyDropIn sets its API server flags instead.
	if d.ID != DistroK3S && len(nodeConfig.DigMapping(config.EngineAudit)) > 0 {
		nodeConfig.DigMapping(config.EngineConfig)[keyAudit] = filepath.Join(filepath.Dir(d.Config), "audit.yaml")
	}
	if d.ID != DistroK3S && len(nodeConfig.DigMapping(config.EnginePSS)) > 0 {
		nodeConfig.DigMapping(config.EngineConfig)[keyPodSec] = filepath.Join(filepath.Dir(d.Config), "pss.yaml")
	}

	// Nodes that already have the engine running are left alone here; config drift
	// (registries/audit/pss) on those is rolled out via the engine-config-sync phases,
	// which pair the write with a drain/restart/uncordon of the node.
	if !d.engineServiceRunning(ctx, host) {
		desired, err := d.DesiredFiles(ctx, host, run, dis)
		if err != nil {
			// Returned rather than warned past: desired is nil here, and the prune below
			// treats a nil map as "the package wants none of these", which empties the
			// registry TLS and state directories of every file they hold.
			return fmt.Errorf("failed to render the desired files for %s: %w", host, err)
		}
		if err := RemoveStaleFiles(host, desired); err != nil {
			logger.From(ctx).Warn("failed to remove stale files", "host", host, "error", err)
		}
		for path, file := range desired {
			if err := host.WriteFile(path, string(file.Content), file.Mode); err != nil {
				logger.From(ctx).Warn("failed to write", "file", path)
			}
		}
	}

	d.validateEngineConfig(ctx, dis.Spec.Version, host.IsController(), nodeConfig.DigMapping(config.EngineConfig))

	return d.writeYAML(ctx, host, nodeConfig.DigMapping(config.EngineConfig), d.Config)
}

// helmValuesContent renders one `.spec.config.engine.manifest` entry into the valuesContent
// string a HelmChartConfig carries. The section holds Helm values, so an entry is written either
// as a YAML block string -- which is already the values file's contents and is passed through
// untouched -- or as a YAML mapping, which is marshalled back to YAML here. Anything else
// (a bare number, a list) is marshalled the same way rather than guessed at.
func helmValuesContent(v any) (string, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}

	buf := bytes.Buffer{}
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// validateEngineConfig drops any config.yaml keys that aren't part of the flag set
// mage generate:engineConfig extracted for this distro at the given engine version's minor
// release (see src/pkg/engineconfig/gen), logging each one removed at debug. If no generated
// config exists for this distro/version -- e.g. a version nobody has pulled/generated yet --
// there's nothing to check against, so it warns once and leaves cfg untouched, falling back to
// writing it exactly as before this check existed.
func (d *RancherCommon) validateEngineConfig(ctx context.Context, version string, isController bool, cfg dig.Mapping) {
	entry, ok := gen.Lookup(d.ID, version)
	if !ok {
		logger.From(ctx).Warn("no generated engine config schema for this distro/version, skipping config key validation", "distro", d.ID, "version", version)
		return
	}

	target := entry.Agent
	if isController {
		target = entry.Server
	}

	valid := gen.Keys(target)
	for k := range cfg {
		if _, ok := valid[k]; !ok {
			logger.From(ctx).Debug("engine config key not recognized for this distro/version, dropping it from config.yaml", "distro", d.ID, "version", version, "key", k)
			delete(cfg, k)
		}
	}

	if isController {
		d.warnUnknownAddons(ctx, version, entry.Addons, cfg)
	}
}

// warnUnknownAddons warns about any `disable:` entry that isn't a packaged component of this
// distro/version. Unlike an unrecognized key, the value is left in place: the addon vocabulary
// is composed (RKE2's, in particular, is derived from its CNI and ingress chart names rather
// than read off a single declaration), so a false positive here is more likely than in the key
// check -- and dropping the entry would silently deploy a component the user asked to be
// without. An empty Addons means that version's component source was never pulled, so there is
// nothing to check against.
func (d *RancherCommon) warnUnknownAddons(ctx context.Context, version string, addons []string, cfg dig.Mapping) {
	for _, name := range gen.UnknownAddons(cfg[keyDisable], addons) {
		logger.From(ctx).Warn("engine config disables a component this distro/version does not package, leaving it in config.yaml",
			"distro", d.ID, "version", version, "component", name)
	}
}

func (d *RancherCommon) engineServiceRunning(ctx context.Context, h *cluster.Host) bool {
	service := d.GetWorkerService()
	if h.IsController() {
		service = d.GetControllerService()
	}
	return h.ServiceIsRunning(ctx, service)
}

// DesiredFiles returns the desired content of registries.yaml, audit.yaml, and pss.yaml for
// the given host/run/dis, keyed by their full destination path. Content is identical across
// hosts of the same run (no host-varying fields are involved), unlike config.yaml.
func (d *RancherCommon) DesiredFiles(_ context.Context, host *cluster.Host, run cluster.RuntimeMeta, dis distro.Distro) (map[string]DesiredFile, error) {
	files := map[string]DesiredFile{}

	var mirrorHosts []string
	if run.ImagesControllersOnly {
		hosts, err := embeddedRegistryMirrorHosts(dis)
		if err != nil {
			return nil, err
		}
		mirrorHosts = hosts
	}

	if len(run.Registries) > 0 || len(mirrorHosts) > 0 {
		b, err := marshalRegistriesYAML(buildRegistriesConfig(run.Registries, mirrorHosts))
		if err != nil {
			return nil, err
		}
		files[filepath.Join(filepath.Dir(d.Config), "registries.yaml")] = DesiredFile{Content: b, Mode: modeRegistries}

		for path, ca := range registryCAFiles(run.Registries) {
			files[path] = DesiredFile{Content: ca, Mode: modeConfigFile}
		}
	}

	nodeConfig := dis.Spec.Config.Engine.Dup()

	if audit := nodeConfig.DigMapping(config.EngineAudit); len(audit) > 0 {
		audit[keyKind] = "Policy"
		audit[keyAPIVersion] = "audit.k8s.io/v1"
		b, err := marshalYAML(audit)
		if err != nil {
			return nil, err
		}
		files[filepath.Join(filepath.Dir(d.Config), "audit.yaml")] = DesiredFile{Content: b, Mode: modeConfigFile}
	}

	if pss := nodeConfig.DigMapping(config.EnginePSS); len(pss) > 0 {
		pss[keyKind] = "AdmissionConfiguration"
		pss[keyAPIVersion] = "apiserver.config.k8s.io/v1"
		b, err := marshalYAML(pss)
		if err != nil {
			return nil, err
		}
		files[filepath.Join(filepath.Dir(d.Config), "pss.yaml")] = DesiredFile{Content: b, Mode: modeConfigFile}
	}

	if host.IsController() && d.ID == DistroK3S {
		b, err := d.apiPolicyDropIn(nodeConfig)
		if err != nil {
			return nil, err
		}
		if b != nil {
			files[filepath.Join(d.Config+".d", "cargoship-api-policy.yaml")] = DesiredFile{Content: b, Mode: modeConfigFile}
		}
	}

	if host.IsController() {
		manifests, err := d.helmChartConfigs(nodeConfig)
		if err != nil {
			return nil, err
		}
		for path, df := range manifests {
			files[path] = df
		}
		charts, err := d.helmCharts(dis.Spec.Config)
		if err != nil {
			return nil, err
		}
		for path, df := range charts {
			files[path] = df
		}
	}

	if path, df, ok, err := DistroReleaseDesiredFile(dis, files); err != nil {
		return nil, err
	} else if ok {
		files[path] = df
	}

	return files, nil
}

// apiPolicyDropIn renders the k3s config drop-in that points the API server at audit.yaml and pss.yaml, or nil
// when the package sets neither. k3s has no config key of its own for them, unlike RKE2.
//
// It is a drop-in and not part of config.yaml so that it is synced and removed together with the files it
// names: engine-config-sync never writes config.yaml, and k3s does not start when a named file is gone.
func (d *RancherCommon) apiPolicyDropIn(nodeConfig dig.Mapping) ([]byte, error) {
	dir := filepath.Dir(d.Config)
	var flags [][2]string
	if len(nodeConfig.DigMapping(config.EngineAudit)) > 0 {
		// Without a log path nothing is recorded. These are RKE2's defaults, so the log also rotates.
		flags = append(flags,
			[2]string{"audit-policy-file", filepath.Join(dir, "audit.yaml")},
			[2]string{"audit-log-path", filepath.Join(d.Data, "server", "logs", "audit.log")},
			[2]string{"audit-log-maxage", "30"},
			[2]string{"audit-log-maxbackup", "10"},
			[2]string{"audit-log-maxsize", "100"},
		)
	}
	if len(nodeConfig.DigMapping(config.EnginePSS)) > 0 {
		flags = append(flags, [2]string{"admission-control-config-file", filepath.Join(dir, "pss.yaml")})
	}

	set := map[string]bool{}
	for _, arg := range stringValues(nodeConfig.Dig(config.EngineConfig, keyKubeAPI)) {
		name, _, _ := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		set[strings.TrimRight(name, "+-")] = true
	}

	// A flag the package already passes wins.
	var args []string
	for _, flag := range flags {
		if !set[flag[0]] {
			args = append(args, flag[0]+"="+flag[1])
		}
	}
	if len(args) == 0 {
		return nil, nil
	}
	// The trailing + adds to the list in config.yaml, which the drop-in would otherwise replace.
	return marshalYAML(dig.Mapping{keyKubeAPI + "+": args})
}

// manifestDir is where the engine reads the manifests it applies on startup and watches for
// changes afterwards. Only controllers have one.
func (d *RancherCommon) manifestDir() string {
	return filepath.Join(d.Data, "server", "manifests")
}

// helmChartConfigs renders `.spec.config.engine.manifest` into one HelmChartConfig file per
// chart, keyed by the path it is written to.
//
// These are the only files cargoship writes that something else acts on: the engine's own helm
// controller reads them and reconciles the chart, at whatever point in its startup it gets to
// them. That makes them safe to rewrite under a running engine -- a changed value reaches the
// chart without the node being drained -- which is what NoRestart says here.
func (d *RancherCommon) helmChartConfigs(nodeConfig dig.Mapping) (map[string]DesiredFile, error) {
	manifests := distro.ChartManifests(nodeConfig)
	if len(manifests) == 0 {
		return nil, nil
	}
	disabled := disabledCharts(nodeConfig)

	files := make(map[string]DesiredFile, len(manifests))
	for chart, m := range manifests {
		// A chart the engine was told not to install has nothing to configure, and neither
		// has one whose images were never uploaded. Leaving the file out of the desired set
		// is also what gets one written by an earlier run removed, since the manifest
		// directory is pruned against that set.
		if disabled[chart] || !m.Enabled {
			continue
		}
		values, err := helmValuesContent(m.Values)
		if err != nil {
			return nil, fmt.Errorf("rendering helm values for chart %s: %w", chart, err)
		}
		b, err := marshalYAML(dig.Mapping{
			keyAPIVersion: "helm.cattle.io/v1",
			keyKind:       "HelmChartConfig",
			keyMetadata: map[string]string{
				"name":      chart,
				"namespace": "kube-system",
			},
			keySpec: map[string]string{
				"valuesContent": values,
			},
		})
		if err != nil {
			return nil, fmt.Errorf("rendering HelmChartConfig for chart %s: %w", chart, err)
		}
		files[filepath.Join(d.manifestDir(), chart+helmChartConfigSuffix)] = DesiredFile{
			Content:   b,
			Mode:      modeConfigFile,
			NoRestart: true,
		}
	}
	return files, nil
}

// helmCharts renders `.spec.config.charts` into one HelmChart file per chart, keyed by the path
// it is written to.
//
// The chart travels inside the resource, base64-encoded in chartContent, rather than being
// uploaded to the node and pointed at. That is the helm controller's own airgap mechanism and
// it is what makes a chart need nothing on a host's filesystem: the bytes are read out of the
// extracted package on the management node, the resource carries them to the API server, and
// the install job reads them from there. The chart ends up in etcd either way -- the release's
// own Secret holds it once installed -- so the cost is one more copy of it, and the ceiling is
// etcd's value limit; see distro.MaxChartContentBytes.
//
// Like a HelmChartConfig, the engine's helm controller is what acts on the result, so a changed
// value reaches the chart without the node being drained. Unlike one, the resource owns the
// release: a chart dropped from the package has its file pruned from the manifest directory,
// and the helm controller answers a deleted HelmChart by uninstalling the workload. That is the
// intended behaviour -- a package is the description of what the cluster runs -- but it is the
// reason this file is recorded and pruned rather than left for a human to clean up.
func (d *RancherCommon) helmCharts(cfg distro.Config) (map[string]DesiredFile, error) {
	charts := cfg.DeliveredCharts()
	if len(charts) == 0 {
		return nil, nil
	}

	files := make(map[string]DesiredFile, len(charts))
	for _, chart := range charts {
		// Skipped rather than failed. An error here is an error out of DesiredFiles, and a
		// chart nobody can write is not a reason to stop describing the rest of the host --
		// the build refuses an empty tarball, so reaching this is a bug rather than input.
		if len(chart.Content) == 0 {
			logger.Default().Warn("skipping a chart that carries no content: its tarball was not read out of the package", "chart", chart.Name)
			continue
		}
		spec := dig.Mapping{
			"chartContent": base64.StdEncoding.EncodeToString(chart.Content),
		}
		if chart.TargetNamespace != "" {
			spec["targetNamespace"] = chart.TargetNamespace
		}
		if chart.CreateNamespace {
			spec["createNamespace"] = true
		}
		if chart.Bootstrap {
			spec["bootstrap"] = true
		}
		if chart.Values != nil {
			values, err := helmValuesContent(chart.Values)
			if err != nil {
				return nil, fmt.Errorf("rendering helm values for chart %s: %w", chart.Name, err)
			}
			spec["valuesContent"] = values
		}

		b, err := marshalYAML(dig.Mapping{
			keyAPIVersion: "helm.cattle.io/v1",
			keyKind:       "HelmChart",
			keyMetadata: map[string]string{
				"name": chart.Name,
				// The resource lives in kube-system whatever it installs into, because
				// that is where the helm controller watches; targetNamespace is what
				// decides where the release lands.
				"namespace": "kube-system",
			},
			keySpec: spec,
		})
		if err != nil {
			return nil, fmt.Errorf("rendering HelmChart for chart %s: %w", chart.Name, err)
		}
		files[filepath.Join(d.manifestDir(), chart.ManifestName())] = DesiredFile{
			Content:   b,
			Mode:      modeConfigFile,
			NoRestart: true,
		}
	}
	return files, nil
}

// disabledCharts reads the charts named under the engine configuration's disable key, which is
// how both engines are told to leave a bundled chart uninstalled.
//
// The key is a list in every configuration cargoship generates, and that is what a values mapping
// onto `.config.disable` produces, but both engines also accept it written once as a bare string.
// Both are read here so a package that spells it either way behaves the same.
func disabledCharts(nodeConfig dig.Mapping) map[string]bool {
	disabled := map[string]bool{}
	for _, name := range stringValues(nodeConfig.DigMapping(config.EngineConfig)[keyDisable]) {
		if name = strings.TrimSpace(name); name != "" {
			disabled[name] = true
		}
	}
	return disabled
}

// stringValues returns the strings in an engine setting, which may be written as one value or as a list.
func stringValues(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []string:
		return v
	case []any:
		var values []string
		for _, el := range v {
			if s, ok := el.(string); ok {
				values = append(values, s)
			}
		}
		return values
	}
	return nil
}

// EmbeddedRegistryEnabled reports whether the package's engine config turns on the engine's
// embedded registry mirror (Spegel). A string value is read the way the engine reads a boolean
// flag; anything else is off.
func EmbeddedRegistryEnabled(dis distro.Distro) bool {
	// Dig rather than DigMapping: the latter writes missing levels into the shared mapping,
	// and panics when the engine config is absent entirely.
	cfg, ok := dis.Spec.Config.Engine.Dig(config.EngineConfig).(dig.Mapping)
	if !ok {
		return false
	}
	switch v := cfg[keyEmbeddedRegistry].(type) {
	case bool:
		return v
	case string:
		on, err := strconv.ParseBool(v)
		return err == nil && on
	default:
		return false
	}
}

// embeddedRegistryMirrorHosts returns the distinct registry hosts of the package's enabled
// images, sorted. The embedded registry mirror only serves registries listed under mirrors in
// registries.yaml, so each of these must be there for a node to pull the package's images
// through it.
func embeddedRegistryMirrorHosts(dis distro.Distro) ([]string, error) {
	hosts := map[string]struct{}{}
	for _, ref := range dis.Spec.Config.EnabledImages() {
		img, err := transform.ParseImageRef(ref)
		if err != nil {
			return nil, fmt.Errorf("parsing image reference %q: %w", ref, err)
		}
		hosts[img.Host] = struct{}{}
	}
	return slices.Sorted(maps.Keys(hosts)), nil
}

// buildRegistriesConfig builds the registry mapping (mirrors/configs) rke2 and k3s read from
// registries.yaml, based on the registry mirrors configured in `.spec.config.registries`.
// mirrorHosts lists registries the embedded registry mirror must serve; each gets an empty
// mirrors entry unless the operator already configured a mirror for it, which wins.
//
// The key names are the ones wharfie -- the library both engines parse this file with --
// unmarshals: auth, username, password, and identity_token under auth, and ca_file, cert_file, key_file,
// and insecure_skip_verify under tls, as documented at
// https://docs.rke2.io/install/private_registry. Unmarshalling is not strict, so a key spelled
// any other way is dropped silently and the engine goes on to pull anonymously, which surfaces
// far away from here as a 401.
func buildRegistriesConfig(registries []cluster.Registries, mirrorHosts []string) dig.Mapping {
	mirrors := dig.Mapping{}
	configs := dig.Mapping{}

	for _, reg := range registries {
		// Credentials belong to whichever host the pull actually goes to: the mirror when there
		// is one, and the registry itself when there is not. A registry with credentials but no
		// mirror is still worth writing -- it authenticates a direct pull -- so it gets a configs
		// entry without a mirrors entry rather than one keyed by an empty host.
		host := reg.ConfigHost()
		if endpoint := reg.MirrorEndpoint(); endpoint != "" {
			mirror := dig.Mapping{
				keyEndpoint: []string{endpoint},
			}
			if len(reg.Proxy.Rewrite) > 0 {
				mirror[keyRewrite] = reg.Proxy.Rewrite
			}
			mirrors[string(reg.Name)] = mirror
		}

		entry := dig.Mapping{}
		if auth := registryAuth(reg.Authentication); len(auth) > 0 {
			entry[keyAuth] = auth
		}
		if tls := registryTLS(reg.TLS, host); len(tls) > 0 {
			entry[keyTLSConfig] = tls
		}
		if len(entry) > 0 {
			configs[host] = entry
		}
	}

	// A bare entry is all the embedded registry mirror needs: the engine keeps the registry's
	// own endpoint and consults the mirror first.
	for _, host := range mirrorHosts {
		if _, ok := mirrors[host]; !ok {
			mirrors[host] = dig.Mapping{}
		}
	}

	result := dig.Mapping{}
	if len(mirrors) > 0 {
		result[keyMirrors] = mirrors
	}
	if len(configs) > 0 {
		result[keyConfigs] = configs
	}
	return result
}

// registryAuth renders one registry's credentials for a configs entry.
//
// A username and password are encoded into a single credential -- base64 of "username:password"
// -- and written under the "auth" key, which is what both engines document as "authentication
// token of the private registry basic auth". Encoding here keeps one spelling of a credential on
// the node rather than two, and keeps a password from sitting in registries.yaml as plain text.
// Base64 is an encoding rather than encryption, so the file is still a secret either way.
//
// A token given directly is a different credential -- the registry issues it, and it is not a
// base64 pair -- so it is written under identity_token, the key the engine exchanges for a
// bearer token, instead of being passed off as basic auth.
//
// A username without a password (or the reverse) cannot be encoded into a pair, so it is written
// under its own key and left for the engine to complete or reject.
func registryAuth(a cluster.RegistryAuth) dig.Mapping {
	auth := dig.Mapping{}
	switch {
	case a.Token != "":
		auth[keyIdentityToken] = a.Token
	case a.Username != "" && a.Password != "":
		auth[keyAuth] = base64.StdEncoding.EncodeToString([]byte(a.Username + ":" + a.Password))
	default:
		if a.Username != "" {
			auth[keyUsername] = a.Username
		}
		if a.Password != "" {
			auth[keyPassword] = a.Password
		}
	}
	return auth
}

// registryTLS renders one registry's TLS settings for a configs entry. An inline CA is not
// written here -- it goes to its own file on the host (see registryCAFiles), and ca_file points
// at that path. insecure_skip_verify is written only when it is on, since the engine's own
// default is to verify.
func registryTLS(t *cluster.RegistryTLS, host string) dig.Mapping {
	tls := dig.Mapping{}
	if t == nil {
		return tls
	}
	switch {
	case t.CA != "":
		tls[keyCAFile] = registryCAPath(host)
	case t.CAFile != "":
		tls[keyCAFile] = t.CAFile
	}
	if t.CertFile != "" {
		tls[keyCertFile] = t.CertFile
	}
	if t.KeyFile != "" {
		tls[keyKeyFile] = t.KeyFile
	}
	if t.InsecureSkipVerify {
		tls[keyInsecureSkipVerify] = t.InsecureSkipVerify
	}
	return tls
}

// registryCAFiles returns the CA certificate files to write on the host, keyed by path, for
// every registry that carries an inline PEM CA. Writing them alongside registries.yaml keeps
// the certificate and the configuration that references it in one place, so the engine-config
// sync phases notice a changed certificate the same way they notice a changed mirror.
func registryCAFiles(registries []cluster.Registries) map[string][]byte {
	files := map[string][]byte{}
	for _, reg := range registries {
		if reg.TLS == nil || reg.TLS.CA == "" {
			continue
		}
		files[registryCAPath(reg.ConfigHost())] = []byte(reg.TLS.CA)
	}
	return files
}

// registryCAPath returns where a registry's inline CA certificate is written on the host. The
// host can carry a port and, in the no-mirror case, whatever the registry is named, so anything
// outside a conservative set is replaced rather than trusted to be path-safe.
func registryCAPath(host string) string {
	return filepath.Join(registryTLSDir, sanitizeRegistryFilename(host)+".crt")
}

// sanitizeRegistryFilename replaces every character outside [A-Za-z0-9._-] with an underscore,
// so a host like "mirror.example.com:5000" becomes one path element.
func sanitizeRegistryFilename(host string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '.', r == '_', r == '-':
			return r
		default:
			return '_'
		}
	}, host)
}

// GetClusterCIDR returns a string array with the all the known cluster cidr blocks
func (d *RancherCommon) GetClusterCIDR(dis distro.Distro) []string {
	nodeConfig := dis.Spec.Config.Engine.Dup()
	pod := nodeConfig.DigString(config.EngineConfig, keyCIDRPod)
	if pod == "" {
		pod = "10.42.0.0/16"
	}
	svc := nodeConfig.DigString(config.EngineConfig, keyCIDRSVC)
	if svc == "" {
		svc = "10.43.0.0/16"
	}

	return []string{
		pod,
		svc,
	}
}

// ManagedDirs returns the directories cargoship created on a host: the one holding CA certificates
// and the one holding state metadata.
func (d *RancherCommon) ManagedDirs() []ManagedDir {
	return []ManagedDir{
		{Path: registryTLSDir},
		{Path: StateDir},
	}
}

// CleanupPaths returns the paths an uninstall removes from a host: the engine data
// directory and the config directory, both of which rke2 and k3s own outright, plus the node
// directory beside the config one.
//
// The node directory is the engine's own -- it holds the password the node registers under -- and
// a reset that leaves it behind leaves a credential for the cluster on a machine that is no longer
// in it. It is derived from the config directory's parent rather than spelled out, so a config
// path pointed somewhere other than /etc/rancher takes its node directory with it.
func (d *RancherCommon) CleanupPaths() []string {
	configDir := filepath.Dir(d.Config)
	paths := []string{d.DataDirPath(), configDir}
	// filepath.Dir of an unset config is ".", and of "/config.yaml" is "/", so the node directory
	// is only derived from a config directory that sits somewhere below the root. Without the
	// guard a half-configured distro hands a recursive remove "node" or "/node", which is the
	// failure removablePaths exists to prevent.
	if parent := filepath.Dir(configDir); parent != "." && parent != "/" {
		paths = append(paths, filepath.Join(parent, "node"))
	}

	engine := removablePaths(paths...)
	if len(engine) == 0 {
		// None of the engine's own paths survived, so this distro is half-configured and the
		// kubelet directory is not its to remove on that basis alone.
		return engine
	}
	// The kubelet keeps its per-pod bookkeeping outside both of the engine's directories, so a
	// reset that removed only those left it behind: stale pod directories and their configmap
	// contents, waiting on a machine that is no longer in the cluster. The upstream distro
	// already removes it, as its own data directory.
	return removablePaths(append(engine, kubeletDir)...)
}

// JoinTokenPathAgent returns the path of the token to join the cluster.
// Distro's like RKE2 and K3S allow for agent tokens, so this allows for some level of access control if a node is allowed to be a controller or an agent.
func (d *RancherCommon) JoinTokenPathAgent() string {
	return filepath.Join(filepath.Dir(d.Token), "agent-token")
}

// setNodeIP writes the address the node registers under, from the host's private address.
//
// Without it the engine picks its own node address from whichever interface holds the default
// route, which on a multi-homed host is usually not the one the cluster talks over. Everything
// else cargoship renders already treats the private address as that interface -- it goes into
// the engine's tls-san, into the firewall's node ipset and into /etc/hosts -- and the engine's
// own node address was the one place it did not reach.
//
// The consequence was not only a wrong address in `kubectl get nodes -o wide`. A node's etcd
// member advertises its peer URL from this address, so on a fleet where the default route is a
// management interface every controller advertised the same one and a second could never be
// added: `MemberAdd request timed out`, repeated until the apply gave up. A single-controller
// cluster hides it, because single-member etcd needs no peer addressing.
//
// A value already in the configuration wins. node-name above is assigned unconditionally
// because cargoship owns it -- it comes from the inventory's hostname -- but an operator
// setting node-ip in a package has said something specific about a host's addressing, and a
// one-node package is a reasonable place to do it.
//
// The value is a list because that is what the generated schema says the key holds, for both
// the server and the agent config of every supported version. The engines accept a bare string
// too; matching the schema keeps what cargoship writes consistent with what it validates a
// package against.
func setNodeIP(cfg dig.Mapping, host *cluster.Host) {
	if host.PrivateAddress == "" {
		return
	}
	if existing, ok := cfg[keyNodeIP]; ok && existing != nil {
		return
	}
	cfg[keyNodeIP] = []string{host.PrivateAddress}
}

// setProviderID appends provider-id=<id> to the kubelet-arg list when the host's inventory
// carries one. The package's kubelet-arg entries are kept -- this appends rather than assigns,
// unlike node-label and node-taint above, because the key carries unrelated flags too. An
// operator who already wrote a provider-id entry in the package has said something specific
// about the node's identity, so that value wins, the same contract setNodeIP keeps for node-ip.
// The engine accepts the key spelled as a bare string as well as a list, so both are read, the
// same way disabledCharts reads the disable key.
func setProviderID(cfg dig.Mapping, host *cluster.Host) {
	if host.Engine.ProviderID == "" {
		return
	}
	var args []string
	switch v := cfg[keyKubeletArg].(type) {
	case string:
		args = []string{v}
	case []string:
		args = v
	case []any:
		for _, a := range v {
			if s, ok := a.(string); ok {
				args = append(args, s)
			}
		}
	}
	for _, a := range args {
		if strings.HasPrefix(a, "provider-id=") {
			return
		}
	}
	cfg[keyKubeletArg] = append(args, "provider-id="+host.Engine.ProviderID)
}

// DistroCmdf returns a string that can be used to execute commands on the core engine binary
func (d *RancherCommon) DistroCmdf(template string, args ...any) string {
	return fmt.Sprintf("%s %s", d.BinaryPath(), fmt.Sprintf(template, args...))
}

// RunningVersion returns the version of the distro being ran, if the engine is not running it throws an "ErrVersionNotDetected" error
func (d *RancherCommon) RunningVersion(host *cluster.Host) (string, error) {
	bin, err := host.FS().LookPath(d.Binary)
	if err != nil {
		return "", ErrVersionNotDetected
	}
	out, err := host.ExecOutput(fmt.Sprintf(`%s --version`, bin))
	if err != nil {
		return "", ErrVersionNotDetected
	}
	match := rancherVersionRegex.FindString(out)
	if match == "" {
		return "", ErrVersionNotDetected
	}
	return match, nil
}

func (d *RancherCommon) stopService(h *cluster.Host, ser string, killall string) error {
	ctx := context.Background()
	riglogger.Logger().Debug("trying to stop service", "service", ser)
	if h.ServiceIsRunning(ctx, ser) {
		if err := h.StopService(ctx, ser); err != nil {
			return err
		}
	}
	cache := false
	cacheFile := fmt.Sprintf("%s/agent/images/.cache.json", d.Data)
	if h.FileExist(cacheFile) {
		cache = true
		if err := h.DeleteFile(cacheFile); err != nil {
			return err
		}
	}
	if h.FS().CommandExist(killall) {
		return h.SudoExec(killall)
	}
	if cache {
		if err := h.Touch(cacheFile, time.Unix(0, 0)); err != nil {
			riglogger.Logger().Debug("failed to reset image cache timestamp", "path", cacheFile, "error", err)
		}
	}
	return nil
}
