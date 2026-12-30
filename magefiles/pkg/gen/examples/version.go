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

// This file holds what the example templates render against -- one tag plus one flavor
// resolved into every field a distro.yaml needs -- and the derivation that gets it there.

package examples

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/colonel-byte/cargoship/magefiles/pkg/gen/engineconfig"
	"github.com/colonel-byte/cargoship/pkg/engineconfig/gen"
)

// exampleVersion is what the templates render against. Every field is derived from one tag
// and the flavor being rendered, so a whole example follows from pins.json plus the flavor.
type exampleVersion struct {
	Version           string // 1.36.4-rke2r1 -- metadata.version and spec.version
	Minor             string // 1.36 -- the channel in the rpm.rancher.io paths
	RPMVersion        string // 1.36.4~rke2r1 -- RPM file names
	TagURL            string // v1.36.4%2Brke2r1 -- the release download path segment
	CNI               string // cilium
	Name              string // flannel -- what the example's metadata.name ends in
	ReplacesKubeProxy bool   // whether to set disable-kube-proxy
	LXC               bool   // whether the hardening and the host-wide settings are left out
	CloudProvider     string // rancher-vsphere -- what cloud-provider-name selects, when the flavor sets one

	// BinaryOCI says the engine binary is taken out of an OCI artifact rather than
	// downloaded from a release, and BinaryOCIRef is the reference it comes from - pinned to
	// the digest the tag resolved to, so the example names bytes rather than a moving tag.
	// One reference serves every architecture: the entry's arch selector picks the platform.
	BinaryOCI    bool
	BinaryOCIRef string
	CoreImages   []string // the release's own image manifest
	// CoreImagesAsset overrides the distro's coreImages for a version that names that manifest differently.
	CoreImagesAsset string
	CNIImages       []string // the flavor's own manifests, concatenated, for the lists no chart claims
	// ChartImages maps a chart entry's name to the images it declares under
	// spec.config.engine.manifest. A chart that is disabled has none of them uploaded, so an
	// image belongs here rather than in CNIImages whenever a chart owns it.
	ChartImages map[string][]string

	// Addons is every packaged component this distro/version advertises under `disable:`,
	// read from the vocabulary mage generate:engineConfig extracts from the engine's own
	// source. A flavor's values schema offers these as suggestions for addons.disabled, so
	// what a package proposes is what that build actually packages -- v1.37 of RKE2 knows
	// rke2-gateway-api-crd and v1.34 does not, and each version's schema says so. The
	// engine's own help text is not exhaustive (rke2 bundles rke2-runtimeclasses without
	// listing it), so the schema suggests rather than restricts.
	Addons []string

	// Arches is every architecture the example targets, and the files each of them installs.
	// MultiArch says whether there is more than one, which is what decides both how the
	// example declares its architectures and whether its files need an arch selector at all.
	Arches    []exampleArch
	MultiArch bool

	// The selinux policy RPM both distros share, and the one file neither publishes per
	// architecture. It is built here rather than in the templates so that the URL checked
	// against upstream is the same one the example carries.
	SelinuxRPM string

	// SelinuxModules is the policy module a host loads, one entry per operating system release.
	SelinuxModules []exampleSelinuxModule

	// EtcdVersion is the release tag of etcd for optional debug tooling.
	EtcdVersion string

	// KubeVip is the control-plane VIP block, set only for a flavor that carries kube-vip
	// and nil for every other one -- so a template guards the whole feature with one
	// `{{ with .KubeVip }}`.
	KubeVip *exampleKubeVip

	// Charts are the packaged Helm chart blocks, in the order the definition declares them.
	// Empty for every flavor that carries none, so a template needs one guard. It is a list
	// because a chart is rarely alone in practice: kube-vip's Service load balancer is the
	// chart plus the cloud provider that hands it an address pool, and a package that
	// carried one without the other would install a controller with nothing to allocate.
	Charts []*exampleChart
	// ChartKind is where this flavor's charts come from, which is what the values templates
	// branch on -- the knobs a flavor exposes are its charts' vocabulary, not cargoship's.
	ChartKind chartSource
}

// exampleArch is one architecture's share of an example: the files a distro publishes once
// per architecture, at the URLs that architecture publishes them under. A single-architecture
// flavor has one of these, so the templates range over them either way.
type exampleArch struct {
	Arch    string // amd64 -- what a file's arch selector names
	RPMArch string // x86_64 -- what rpm.rancher.io calls the same architecture

	// RKE2 installs from RPMs, plus a release tarball its binaries, scripts and unit files
	// are extracted from. The tarball is named and addressed here rather than in the
	// templates so that the URL hashed is the same one the example carries.
	CommonRPM   string
	ServerRPM   string
	AgentRPM    string
	Tarball     string // rke2.linux-amd64.tar.gz
	TarballURL  string // https://github.com/rancher/rke2/releases/download/<tag>/<tarball>
	EtcdTarball string // etcd-v3.5.17-linux-amd64.tar.gz
	EtcdURL     string // https://github.com/etcd-io/etcd/releases/download/<version>/<tarball>

	// k3s installs a single binary, whose digest the release publishes for us.
	BinaryURL string
	BinarySHA string
	// BinaryLayer is the image layer the binary is in, for a flavor that takes it from one.
	BinaryLayer string
}

// newExampleVersion derives every version-varying field of an example from one tag and the
// flavor being rendered, except what has to be fetched -- the image lists, and whatever the
// distro's own fetch hook adds.
func newExampleVersion(tag string, spec exampleDistroSpec, f exampleFlavor, sums *exampleShasums) (exampleVersion, error) {
	semver, err := engineconfig.TagVersion(tag)
	if err != nil {
		return exampleVersion{}, err
	}

	// v1.36.4+rke2r1 -> 1.36.4-rke2r1 / 1.36.4~rke2r1 / v1.36.4%2Brke2r1
	trimmed := strings.TrimPrefix(tag, "v")
	v := exampleVersion{
		Version:           strings.ReplaceAll(trimmed, "+", "-"),
		Minor:             fmt.Sprintf("%d.%d", semver[0], semver[1]),
		RPMVersion:        strings.ReplaceAll(trimmed, "+", "~"),
		TagURL:            strings.ReplaceAll(tag, "+", "%2B"),
		CNI:               f.cni,
		BinaryOCI:         f.binaryOCI,
		Name:              f.flavorName(),
		ReplacesKubeProxy: f.replacesKubeProxy,
		CloudProvider:     f.cloudProvider,
		LXC:               f.lxc,
	}
	for _, arch := range f.architectures() {
		rpmArch, ok := exampleRPMArches[arch]
		if !ok {
			return exampleVersion{}, fmt.Errorf("no rpm architecture known for %s", arch)
		}
		v.Arches = append(v.Arches, exampleArch{Arch: arch, RPMArch: rpmArch})
	}
	v.MultiArch = len(v.Arches) > 1

	// The kube-vip block is the distro's rather than the version's -- the static pod does not
	// vary by Kubernetes release -- so a flavor that asks for one takes the distro's as it
	// stands. Nothing writes through it, which is what makes sharing the pointer safe.
	if f.kubeVip {
		if spec.kubeVip == nil {
			return exampleVersion{}, fmt.Errorf("flavor %s asks for kube-vip, which %s declares no paths for", f.flavorName(), spec.name)
		}
		v.KubeVip = spec.kubeVip
	}

	// The chart does not vary by Kubernetes release either, and resolving it is what fills in
	// the digest a definition records, so it is done once here rather than in a template.
	if f.chart != chartSourceNone {
		charts, err := resolveExampleCharts(f.chart, sums)
		if err != nil {
			return exampleVersion{}, err
		}
		v.Charts = charts
		v.ChartKind = f.chart
	}

	if spec.derive != nil {
		spec.derive(&v)
	}

	// Missing only for a version whose source was never pulled into this build, which
	// writeExampleValues turns into an error rather than a schema that accepts nothing.
	if entry, ok := gen.Lookup(spec.name, v.Version); ok {
		v.Addons = entry.Addons
	}

	return v, nil
}

// fetchImages fills in the image lists from the release's published airgap manifests.
func (v *exampleVersion) fetchImages(repoURL string, spec exampleDistroSpec, f exampleFlavor) error {
	var err error
	if v.CoreImages, err = fetchImageList(repoURL, v.TagURL, cmp.Or(v.CoreImagesAsset, spec.coreImages)); err != nil {
		return err
	}
	for _, list := range f.imageLists {
		images, err := fetchImageList(repoURL, v.TagURL, list.asset)
		if err != nil {
			return err
		}
		if len(list.charts) == 0 {
			v.CNIImages = append(v.CNIImages, images...)
			continue
		}
		if v.ChartImages == nil {
			v.ChartImages = map[string][]string{}
		}
		for _, image := range images {
			for _, chart := range list.imageCharts(image) {
				v.ChartImages[chart] = append(v.ChartImages[chart], image)
			}
		}
	}
	return nil
}

// exampleSelinuxModule is one release's build of a policy module, and the RPM it is taken out of.
type exampleSelinuxModule struct {
	Name  string
	Major int
	RPM   string
}

// Member is the module's path inside the RPM, which is what extractPath names.
func (m exampleSelinuxModule) Member() string {
	return exampleSelinuxModulePath + m.Name + ".pp"
}
