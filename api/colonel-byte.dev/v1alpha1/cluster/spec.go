// Copyright 2023, k0sctl authors.
// Copyright 2026 colonel-byte
//
// This file contains code derived from k0sctl:
// https://github.com/k0sproject/k0sctl
//
// Modifications Copyright 2026 colonel-byte.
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

// Package cluster defines the API types for a cluster configuration.
package cluster

import (
	"encoding/pem"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1"
	"github.com/colonel-byte/cargoship/types"
	"github.com/invopop/jsonschema"
)

// Cluster is the root object of a cluster configuration document.
type Cluster struct {
	// APIVersion identifies the API group and version of this configuration document.
	APIVersion string `json:"apiVersion,omitempty" jsonschema:"enum=colonel-byte.dev/v1alpha1,enum=zarf.dev/v1alpha1"`
	// Kind identifies the document type. The value must be Cluster, or ZarfCluster on a document written before the move to colonel-byte.dev.
	Kind v1alpha1.Kind `json:"kind" jsonschema:"enum=Cluster,enum=ZarfCluster"`
	// Metadata holds identifying information for the cluster.
	Metadata Metadata `json:"metadata"`
	// Spec holds the configuration and hosts for the cluster.
	Spec Spec `json:"spec"`
	// RuntimeMetadata stores data gathered while the phases run.
	RuntimeMetadata RuntimeMeta `json:"-"`
}

// Metadata holds identifying information for a cluster.
type Metadata struct {
	// Name sets the cluster name. If you allow cargoship to update the kubeconfig, cargoship uses this name there.
	Name string `json:"name" jsonschema:"pattern=^[a-z0-9][a-z0-9\\-]*$"`
	// Encryption records how the credentials in this document were encrypted. Cargoship writes it and never reads it back as key material, because an age header names no recipient: this records what was done, not a fact anything can check against the ciphertext beside it.
	Encryption *Encryption `json:"encryption,omitempty"`
}

// Encryption records how the credentials in a document were encrypted.
//
// There is a section per format rather than one flat list, so that a document holding both
// Ansible Vault and age credentials has somewhere to say so later. Only age needs a record today:
// a vaulted value is read with the one password the operator already has to supply by name.
type Encryption struct {
	// Age records the age recipients this document's credentials were encrypted to. Nothing verifies this list and nothing can: an age header carries no recipient identifier, so editing it changes what the file claims and not a byte of what it holds.
	Age *AgeEncryption `json:"age,omitempty"`
}

// AgeEncryption records the age recipients a document's credentials were encrypted to.
//
// It is advisory. Nothing verifies it, and nothing can: an age header carries no recipient
// identifier, which is the property that keeps ciphertext from revealing who can read it. Editing
// this list therefore changes what the file claims and not a byte of what it holds -- cargoship
// compares it against the recipients you name and says so when the two differ, and never encrypts
// to a key that came out of it.
type AgeEncryption struct {
	// Recipients lists the age public keys cargoship encrypted to, in the order they were given. An SSH key keeps its authorized_keys comment, since that is the part that says whose key it is.
	Recipients []string `json:"recipients,omitempty"`
	// LastModified is when cargoship last rewrote the credentials in this document, in RFC 3339.
	LastModified string `json:"lastModified,omitempty" jsonschema:"format=date-time"`
}

// RuntimeMeta stores data gathered while the phases run.
type RuntimeMeta struct {
	// ControllerTLS lists the names and addresses on the controller TLS certificate.
	ControllerTLS []string
	// ControllerToken authorizes a worker node to join the cluster as a controller.
	ControllerToken string
	// AgentToken authorizes a worker node to join the cluster as an agent.
	AgentToken string
	// LoadBalancer is the hostname clients use to reach the cluster control plane.
	LoadBalancer string
	// Leader is the controller host that stores the cluster join tokens.
	Leader *Host
	// Registries lists the container registries the cluster uses.
	Registries []Registries
	// ImagesControllersOnly is `.spec.config.images.controllersOnly`: workers pull through the embedded registry mirror.
	ImagesControllersOnly bool
}

// Spec holds the configuration and hosts for a cluster.
type Spec struct {
	// Config holds the cluster-wide configuration.
	Config Config `json:"config"`
	// Hosts lists the hosts that make up the cluster.
	Hosts Hosts `json:"hosts" jsonschema:"minItems=1"`
}

// Config holds cluster-wide configuration.
type Config struct {
	// LoadBalancer is the hostname clients use to reach the cluster control plane.
	LoadBalancer string `json:"loadbalancer" jsonschema:"format=hostname"`
	// TLSSan lists extra names and addresses to put on the controllers' API server certificate, on top of the loadbalancer and each controller's short and long hostname, which cargoship adds itself. Either a name or an IP address is accepted. This is what a cluster reached through a VIP or a proxy needs: `loadbalancer` is one address, and any other name a client dials -- the VIP's address where `loadbalancer` is a name, an external DNS alias, a bastion -- fails certificate verification unless it is listed here.
	TLSSan []string `json:"tlsSan,omitempty"`
	// Trust groups what every node's firewall trusts, on top of the discovered node addresses and the cluster's pod and service CIDRs that cargoship trusts itself.
	Trust Trust `json:"trust,omitempty"`
	// Images groups how the package's container image tarballs reach the hosts.
	Images Images `json:"images,omitempty"`
	// Registries lists the container registries the cluster uses.
	Registries []Registries `json:"registries,omitempty"`
	// Profiles maps a profile name to host and engine overrides that a host can select.
	Profiles map[string]Profiles `json:"profiles,omitempty"`
	// Values overrides the values the distro package was built with. It is the same
	// nested structure the package ships, addressed by the same dotted paths, and it
	// must still satisfy the package's values schema. Keys the package does not
	// define are kept, so a cluster can carry values a later package version reads.
	Values map[string]any `json:"values,omitempty"`
}

// Trust holds the sources and interfaces every node's firewall trusts fully.
type Trust struct {
	// Sources lists the addresses every node's firewall trusts for node-to-node communication, on top of the discovered node addresses and the cluster's pod and service CIDRs that cargoship trusts itself. Each entry is a CIDR block, `10.0.0.0/16`, or an inclusive range, `10.1.2.2-10.1.2.150`. This is what a cloud or DHCP fleet needs, where a node's address is not known when the cluster is written down and nodes come and go. Every entry is trusted as fully as a node is, so keep the blocks as narrow as the fleet allows.
	Sources []string `json:"sources,omitempty" jsonschema:"example=10.0.0.0/16,example=10.1.2.2-10.1.2.150"`
	// Interfaces lists network interface names every node's firewall trusts fully, typically a CNI's host devices, `cilium_host` and `lxc+`, so traffic a CNI forwards through the host, such as NodePort and LoadBalancer traffic DNAT'd toward local pods, is classified as trusted on its way out. A trailing `+` matches an interface-name prefix on firewalld and nftables; ufw cannot match a prefix and skips such entries. All traffic arriving on a listed interface reaches the host unfiltered, so list only interfaces the cluster's own workloads sit behind.
	Interfaces []string `json:"interfaces,omitempty" jsonschema:"example=cilium_host,example=lxc+"`
}

// Images holds how the package's container image tarballs reach the hosts.
type Images struct {
	// ControllersOnly is experimental: on RKE2 v1.37.4 the mirror it relies on can fail to serve an image the controllers have, which leaves workers NotReady. It uploads the package's image tarballs only to controller hosts. Workers pull images through the engine's embedded registry mirror (Spegel) instead of carrying their own copies, so it requires a k3s or rke2 package with `embedded-registry` enabled in its engine config, and apply refuses to start otherwise. See https://docs.rke2.io/install/registry_mirror
	ControllersOnly bool `json:"controllersOnly,omitempty"`
}

// Profiles holds the host and engine overrides for one profile.
type Profiles struct {
	// Inherit names another profile this one starts from. The settings here win, and anything this profile leaves empty is taken from the named one, which may itself inherit. Without it a cluster whose profiles differ in one field each has to spell every one of them out in full, which is how a profiles block grows faster than the fleet does.
	Inherit string `json:"inherit,omitempty"`
	// Host holds the configuration overrides applied to a host that selects this profile.
	Host HostConfig `json:"host,omitempty"`
	// Engine holds the node label and taint overrides applied to a host that selects this profile.
	Engine HostEngine `json:"engine,omitempty"`
	// Concurrency limits how many hosts using this profile cargoship processes at once, e.g.
	// draining, upgrading, initializing, or uninstalling. It accepts a fixed count ("1") or a
	// percentage of the hosts sharing this profile ("25%"). Empty falls back to the phase's
	// default concurrency.
	Concurrency string `json:"concurrency,omitempty" jsonschema:"oneof_type=string;integer" jsonschema_extras:"examples=1,examples=5,examples=25%,examples=100%"`
}

// ResolveConcurrency returns the batch size cargoship should use for total hosts sharing this
// profile. A fixed count is used as-is. A percentage (e.g. "25%") is scaled against total,
// rounded up, and clamped to a minimum of 1 so a low percentage never collapses to 0, which
// would otherwise be indistinguishable from "unlimited". An empty Concurrency falls back to
// fallback, parsed the same way against total.
func (p Profiles) ResolveConcurrency(total int, fallback string) (int, error) {
	c := strings.TrimSpace(p.Concurrency)
	if c == "" {
		c = fallback
	}
	return ParseConcurrency(c, total)
}

// ParseConcurrency parses a concurrency spec (a fixed count like "1", or a percentage like
// "25%") against total, the number of hosts in the batch being sized. A fixed count is used
// as-is; 0 or empty means unlimited. A percentage is scaled against total, rounded up, and
// clamped to a minimum of 1 so a low percentage never collapses to 0, which would otherwise be
// indistinguishable from "unlimited".
func ParseConcurrency(value string, total int) (int, error) {
	c := strings.TrimSpace(value)
	if c == "" {
		return 0, nil
	}

	if pct, ok := strings.CutSuffix(c, "%"); ok {
		v, err := strconv.Atoi(strings.TrimSpace(pct))
		if err != nil {
			return 0, fmt.Errorf("invalid concurrency percentage %q: %w", value, err)
		}
		if v < 0 || v > 100 {
			return 0, fmt.Errorf("invalid concurrency percentage %q: must be between 0 and 100", value)
		}
		scaled := (total*v + 99) / 100
		if scaled < 1 {
			scaled = 1
		}
		return scaled, nil
	}

	v, err := strconv.Atoi(c)
	if err != nil {
		return 0, fmt.Errorf("invalid concurrency %q: %w", value, err)
	}
	if v < 0 {
		return 0, fmt.Errorf("invalid concurrency %q: must not be negative", value)
	}
	return v, nil
}

// RegistryName is the registry name in Registries. It's a named
// type (rather than a bare string) solely so it can implement JSONSchemaExtend below and
// suggest common registries in the generated schema; the config file is not restricted to those.
type RegistryName string

// JSONSchemaExtend adds CommonRegistries to the schema as examples, so editors can
// suggest them for this string field without restricting it to just those values.
func (RegistryName) JSONSchemaExtend(s *jsonschema.Schema) {
	for _, registry := range types.CommonRegistries {
		s.Examples = append(s.Examples, registry)
	}
}

// Registries holds the credentials and pull proxy for one container registry. The
// proxy and the credentials are independent: an entry with both redirects pulls to a mirror and
// authenticates to that mirror, while an entry with credentials alone authenticates a direct
// pull from the registry itself. Upstream Kubernetes keeps the two in separate files entirely --
// mirrors in containerd's hosts.toml, which holds no credentials, and credentials in a node
// docker config -- so an entry must be able to carry either one on its own.
type Registries struct {
	// Name identifies the registry. With a proxy it is the registry pulls are redirected away
	// from; without one it is the registry the credentials authenticate to.
	Name RegistryName `json:"name"`
	// Authentication holds the credentials for the registry.
	Authentication RegistryAuth `json:"auth,omitempty"`
	// Proxy holds the pull redirect settings for the registry. Omit it to configure credentials
	// or TLS for the registry without redirecting pulls away from it.
	Proxy *RegistryProxy `json:"proxy,omitempty"`
	// TLS configures TLS verification and certificates for the registry endpoint.
	TLS *RegistryTLS `json:"tls,omitempty"`
}

// Validate returns an error when the registry entry configures nothing. An entry has to carry a
// proxy, credentials, or TLS settings to have any effect, and one that carries none of them is
// more likely a mistyped document than an intentional no-op.
func (r Registries) Validate() error {
	if err := validateRegistryName(r.Name); err != nil {
		return err
	}
	if err := r.TLS.Validate(r.Name); err != nil {
		return err
	}
	if err := r.Proxy.Validate(r.Name); err != nil {
		return err
	}
	if err := r.Authentication.Validate(r.Name); err != nil {
		return err
	}
	if r.ProxyURL() != "" || r.TLS != nil {
		return nil
	}
	if r.Authentication.Username != "" || r.Authentication.Password != "" || r.Authentication.Token != "" {
		return nil
	}
	return fmt.Errorf("registry %q: needs at least one of proxy.url, auth, or tls", r.Name)
}

// ProxyURL returns the address pulls for this registry are redirected to, or an empty string
// when the registry has no proxy and is pulled from directly. Proxy is a pointer -- so that a
// proxy left out of a document is distinguishable from one written out empty, and so that
// omitempty applies to it at all, which encoding/json does not do for a struct value -- and this
// saves every caller a nil check to ask the only question most of them have.
func (r Registries) ProxyURL() string {
	if r.Proxy == nil {
		return ""
	}
	return r.Proxy.URL
}

// MirrorEndpoint returns the proxy address as an engine mirror endpoint: the configured URL,
// completed to https when it was given without a scheme, since that is both what a registry
// serves by default and what the engine would otherwise have to guess at. It is empty when the
// registry has no proxy.
func (r Registries) MirrorEndpoint() string {
	proxy := r.ProxyURL()
	switch {
	case proxy == "":
		return ""
	case endpointSchemeRegex.MatchString(proxy):
		return proxy
	default:
		return "https://" + proxy
	}
}

// ConfigHost returns the host this registry's credentials and TLS settings belong to: the mirror
// when pulls are redirected to one, and the registry itself when they are not. The proxy address
// may carry a scheme and a path -- "https://mirror.example.com:5000/v2" -- but an engine matches
// its per-registry configuration on the host alone, so the host is what comes back here.
func (r Registries) ConfigHost() string {
	endpoint := r.MirrorEndpoint()
	if endpoint == "" {
		return string(r.Name)
	}
	if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
		return u.Host
	}
	host, _, _ := strings.Cut(endpoint, "/")
	return host
}

// sameRegistryConfig reports whether two registry entries would write identical credentials and
// TLS settings, in which case both landing on the same host is harmless rather than a conflict.
func sameRegistryConfig(a, b Registries) bool {
	if a.Authentication != b.Authentication {
		// When fields are encrypted with age or Ansible Vault, distinct ciphertext blocks encrypt
		// the same underlying credential due to randomized salts/nonces. If both entries are
		// encrypted, or if comparing before apply-time decryption, identical ciphertext equality
		// fails. We treat two entries where both user and pass are encrypted as matching.
		aEnc := (IsEncrypted(a.Authentication.Username) || a.Authentication.Username == "") &&
			(IsEncrypted(a.Authentication.Password) || a.Authentication.Password == "") &&
			(IsEncrypted(a.Authentication.Token) || a.Authentication.Token == "")
		bEnc := (IsEncrypted(b.Authentication.Username) || b.Authentication.Username == "") &&
			(IsEncrypted(b.Authentication.Password) || b.Authentication.Password == "") &&
			(IsEncrypted(b.Authentication.Token) || b.Authentication.Token == "")
		if !aEnc || !bEnc || a.Authentication.Token != "" || b.Authentication.Token != "" {
			return false
		}
	}
	switch {
	case a.TLS == nil && b.TLS == nil:
		return true
	case a.TLS == nil || b.TLS == nil:
		return false
	default:
		return *a.TLS == *b.TLS
	}
}

// ValidateRegistries validates every registry entry, and rejects a set of entries that would
// quietly lose part of itself on the way to an engine configuration file.
//
// Two entries naming the same registry collide on the mirror they define for it, and two entries
// resolving to the same host -- which several registries proxied through one mirror legitimately
// do -- collide on the credentials and TLS settings written for that host. In both cases the
// last entry wins and the earlier one silently does nothing, so the conflict is reported here
// instead. Entries that resolve to the same host with identical settings are left alone: there
// is nothing to lose between them.
func ValidateRegistries(registries []Registries) error {
	byName := map[RegistryName]struct{}{}
	byHost := map[string]Registries{}
	for _, registry := range registries {
		if err := registry.Validate(); err != nil {
			return err
		}
		if _, ok := byName[registry.Name]; ok {
			return fmt.Errorf("registry %q: listed more than once", registry.Name)
		}
		byName[registry.Name] = struct{}{}

		host := registry.ConfigHost()
		previous, ok := byHost[host]
		if ok && !sameRegistryConfig(previous, registry) {
			return fmt.Errorf("registries %q and %q both configure host %q with different auth or tls settings", previous.Name, registry.Name, host)
		}
		if !ok {
			byHost[host] = registry
		}
	}
	return nil
}

// RegistryTLS holds the TLS connection settings for a container registry. The field
// names are cargoship's own, in the camelCase the rest of this file uses; distrocfg maps them
// onto whatever spelling each engine's registry configuration expects.
type RegistryTLS struct {
	// CA is the PEM-encoded CA certificate used to verify the registry certificate. Cargoship
	// writes it to a file on each host and points the engine at that path, so the certificate
	// travels with the cluster configuration instead of having to be distributed separately.
	// Use CAFile instead when the certificate is already on the hosts. It may also be given as
	// an Ansible Vault-encrypted string, which cargoship decrypts at apply time.
	CA string `json:"ca,omitempty"`
	// CAFile is the path on the host to the CA bundle used to verify the registry certificate.
	CAFile string `json:"caFile,omitempty"`
	// CertFile is the path on the host to the client certificate used to authenticate to the registry.
	CertFile string `json:"certFile,omitempty"`
	// KeyFile is the path on the host to the client private key used to authenticate to the registry.
	KeyFile string `json:"keyFile,omitempty"`
	// InsecureSkipVerify disables TLS certificate verification.
	InsecureSkipVerify bool `json:"insecureSkipVerify,omitempty"`
}

// VaultHeader marks a value in a cluster configuration as Ansible Vault ciphertext produced by
// `ansible-vault encrypt_string`. Cargoship decrypts such a value at apply time, so anything
// that inspects the plaintext has to wait until then.
const VaultHeader = "$ANSIBLE_VAULT"

// IsVaultEncrypted reports whether value is Ansible Vault ciphertext rather than a plain value.
func IsVaultEncrypted(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), VaultHeader)
}

// AgeHeader marks a value in a cluster configuration as armored age ciphertext, the alternative
// to Ansible Vault. Cargoship decrypts such a value at apply time with an age identity rather
// than a password.
//
// The string is written out rather than taken from filippo.io/age/armor so that this package,
// which defines the API types every other package loads a configuration into, stays free of
// crypto dependencies. TestAgeHeaderMatchesArmorHeader pins the two together.
const AgeHeader = "-----BEGIN AGE ENCRYPTED FILE-----"

// IsAgeEncrypted reports whether value is age ciphertext rather than a plain value.
func IsAgeEncrypted(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), AgeHeader)
}

// IsEncrypted reports whether value is ciphertext in either of the formats cargoship decrypts.
//
// A configuration can hold both: the two headers tell them apart, so nothing has to be told
// which format a document uses, and a document part-way through a migration between them
// applies the same as one that is not.
func IsEncrypted(value string) bool {
	return IsVaultEncrypted(value) || IsAgeEncrypted(value)
}

// Validate returns an error when the TLS settings cannot be applied. A nil receiver is valid:
// TLS is optional. name identifies the registry in the error.
func (t *RegistryTLS) Validate(name RegistryName) error {
	if t == nil {
		return nil
	}
	if t.CA != "" && t.CAFile != "" {
		return fmt.Errorf("registry %q: set tls.ca or tls.caFile, not both", name)
	}
	// An encrypted CA is still ciphertext at this point, in either format. It is checked again
	// once apply decrypts it, which is the first moment there is a certificate to look at.
	if t.CA != "" && !IsEncrypted(t.CA) {
		block, _ := pem.Decode([]byte(t.CA))
		if block == nil || block.Type != "CERTIFICATE" {
			return fmt.Errorf("registry %q: tls.ca is not a PEM-encoded certificate", name)
		}
	}
	if (t.CertFile == "") != (t.KeyFile == "") {
		return fmt.Errorf("registry %q: tls.certFile and tls.keyFile go together", name)
	}
	return nil
}

// RegistryAuth holds the credentials for a container registry.
// Username, Password, and Token may each be given in plaintext, or encrypted in
// either of the two formats cargoship reads: an Ansible Vault string (the output
// of `ansible-vault encrypt_string`, starting with "$ANSIBLE_VAULT"), or armored
// age ciphertext (starting with "-----BEGIN AGE ENCRYPTED FILE-----"). Cargoship
// decrypts either at apply time, using the vault password given via
// --vault-password-file or the age identity given via --age-identity-file.
type RegistryAuth struct {
	// Username is the login name for the remote registry.
	Username string `json:"user,omitempty" jsonschema:"example=myuser,example=$ANSIBLE_VAULT;1.1;AES256...,example=-----BEGIN AGE ENCRYPTED FILE-----..." jsonschema_extras:"x-sensitive=true"`
	// Password is the login secret for the remote registry.
	Password string `json:"pass,omitempty" jsonschema:"example=hunter2,example=$ANSIBLE_VAULT;1.1;AES256...,example=-----BEGIN AGE ENCRYPTED FILE-----..." jsonschema_extras:"x-sensitive=true"`
	// Token authenticates to the remote registry instead of a username and password.
	Token string `json:"token,omitempty" jsonschema:"example=abc123,example=$ANSIBLE_VAULT;1.1;AES256...,example=-----BEGIN AGE ENCRYPTED FILE-----..." jsonschema_extras:"x-sensitive=true"`
}

// endpointSchemeRegex matches a URL that already names a scheme, e.g. "https://" or "http://".
var endpointSchemeRegex = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*://`)

// rewriteGroupRefRegex matches a capture-group reference in a regular expression replacement,
// numbered or named, in either the bare "$1" / "$repo" or braced "${1}" / "${repo}" form.
var rewriteGroupRefRegex = regexp.MustCompile(`\$(\w+|\{\w+\})`)

// RegistryProxy redirects pulls for a registry to a different URL.
type RegistryProxy struct {
	// URL is the registry address the engine pulls from instead of the original registry.
	URL string `json:"url"`
	// Rewrite maps a regex pattern to a replacement, transforming the image name (not the tag)
	// before it is pulled from this mirror. See https://docs.rke2.io/install/private_registry#rewrites
	Rewrite map[string]string `json:"rewrite,omitempty"`
}

// validateRegistryName returns an error when a name could never match an image reference. An
// engine matches its registry configuration against the registry part of an image reference --
// "docker.io", "ghcr.io", "nexus.example.com:5000" -- so a name carrying a scheme, a repository
// path, or whitespace matches nothing, and the configuration written under it is dead weight
// nobody hears about again. "*" is the one exception: engines read it as "every registry".
func validateRegistryName(name RegistryName) error {
	value := string(name)
	switch {
	case value == "":
		return errors.New("registry: name is required")
	case value == "*":
		return nil
	case strings.Contains(value, "://"):
		return fmt.Errorf("registry %q: name is a registry host, not a URL -- drop the scheme", name)
	case strings.ContainsAny(value, "/"):
		return fmt.Errorf("registry %q: name is a registry host, not a repository path -- drop everything after the host", name)
	case strings.TrimSpace(value) != value || strings.ContainsAny(value, " \t"):
		return fmt.Errorf("registry %q: name contains whitespace", name)
	}
	return nil
}

// Validate returns an error when the proxy settings cannot be applied. A nil receiver is valid:
// a registry may be configured without redirecting pulls away from it. name identifies the
// registry in the error.
func (p *RegistryProxy) Validate(name RegistryName) error {
	if p == nil {
		return nil
	}
	if p.URL == "" {
		return fmt.Errorf("registry %q: proxy.url is required when proxy is set", name)
	}

	endpoint := p.URL
	if !endpointSchemeRegex.MatchString(endpoint) {
		endpoint = "https://" + endpoint
	}
	u, err := url.Parse(endpoint)
	switch {
	case err != nil:
		return fmt.Errorf("registry %q: proxy.url %q is not a URL: %w", name, p.URL, err)
	case u.Host == "":
		return fmt.Errorf("registry %q: proxy.url %q has no host", name, p.URL)
	case u.Scheme != "http" && u.Scheme != "https":
		return fmt.Errorf("registry %q: proxy.url %q uses scheme %q, want http or https", name, p.URL, u.Scheme)
	case u.User != nil:
		return fmt.Errorf("registry %q: proxy.url carries credentials -- put them in auth instead", name)
	}

	// A rewrite is a Go regular expression the engine compiles on the node. One that does not
	// compile there fails the pull rather than the parse, which is a long way from here.
	for pattern, replacement := range p.Rewrite {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return fmt.Errorf("registry %q: proxy.rewrite pattern %q is not a valid regular expression: %w", name, pattern, err)
		}
		if replacement == "" {
			return fmt.Errorf("registry %q: proxy.rewrite pattern %q has an empty replacement", name, pattern)
		}
		// The engine replaces the matched span with the replacement expanded as a template, so a
		// reference to a group the pattern never captures expands to nothing and the rewritten
		// image name silently loses that piece. "$$" is an escaped literal dollar, so strip those
		// first rather than reading the second "$" as the start of a reference.
		// shortcut: numbered references only, so a "${name}" naming a group the pattern lacks is
		// not caught; compare against re.SubexpNames() if named groups start being used here.
		for _, match := range rewriteGroupRefRegex.FindAllStringSubmatch(strings.ReplaceAll(replacement, "$$", ""), -1) {
			if n, err := strconv.Atoi(strings.Trim(match[1], "{}")); err == nil && n > re.NumSubexp() {
				return fmt.Errorf("registry %q: proxy.rewrite replacement %q for pattern %q references group $%d, but the pattern captures %d", name, replacement, pattern, n, re.NumSubexp())
			}
		}
	}
	return nil
}

// UnreferencedRewrites returns the proxy.rewrite patterns whose replacement references none of
// the groups the pattern captures, sorted. The engine discards those captures, which is well
// defined -- the matched span is replaced wholesale -- but it is almost always a replacement that
// meant to use them, so a caller reports it rather than rejecting the document. A nil receiver,
// an uncompilable pattern, and a pattern that captures nothing all return nothing: the first two
// are the business of Validate, and the third is an ordinary prefix rewrite.
//
// shortcut: a replacement carrying any reference at all satisfies this, so a pattern with two
// groups whose replacement uses only the first is not reported. Count per group if that case
// starts mattering.
func (p *RegistryProxy) UnreferencedRewrites() []string {
	if p == nil {
		return nil
	}
	var patterns []string
	for pattern, replacement := range p.Rewrite {
		re, err := regexp.Compile(pattern)
		if err != nil || re.NumSubexp() == 0 {
			continue
		}
		if !rewriteGroupRefRegex.MatchString(strings.ReplaceAll(replacement, "$$", "")) {
			patterns = append(patterns, pattern)
		}
	}
	sort.Strings(patterns)
	return patterns
}

// Validate returns an error when the credentials cannot be used as given. name identifies the
// registry in the error.
func (a RegistryAuth) Validate(name RegistryName) error {
	// Basic auth is a pair. Half of one authenticates nothing, and the engine reports it as a
	// 401 from the registry rather than as the missing half it is.
	if a.Username != "" && a.Password == "" {
		return fmt.Errorf("registry %q: auth.user is set without auth.pass", name)
	}
	if a.Password != "" && a.Username == "" {
		return fmt.Errorf("registry %q: auth.pass is set without auth.user", name)
	}
	return nil
}

// ValidateTrustedSources validates that every entry in sources is a valid CIDR block or inclusive IP range.
func ValidateTrustedSources(sources []string) error {
	_, err := ExpandTrustedSources(sources)
	return err
}

// trustedInterfacePattern matches a Linux interface name (IFNAMSIZ caps it at 15 visible
// characters) with an optional trailing `+`, firewalld's prefix wildcard. Anything else is
// rejected: the names are interpolated into shell commands run as root on the target hosts.
var trustedInterfacePattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,15}\+?$`)

// ValidateTrustedInterfaces validates that every entry in interfaces is a plain interface name,
// optionally ending in `+` to match a name prefix.
func ValidateTrustedInterfaces(interfaces []string) error {
	for _, entry := range interfaces {
		if !trustedInterfacePattern.MatchString(entry) {
			return fmt.Errorf("trust.interfaces: invalid interface name %q", entry)
		}
	}
	return nil
}

// ExpandTrustedSources parses each entry in sources (a CIDR block like "10.0.0.0/16" or an
// inclusive IP range like "10.1.2.2-10.1.2.150") and returns the equivalent list of CIDR strings.
func ExpandTrustedSources(sources []string) ([]string, error) {
	if len(sources) == 0 {
		return nil, nil
	}

	out := make([]string, 0, len(sources))
	for _, entry := range sources {
		if strings.Contains(entry, "-") {
			startStr, endStr, _ := strings.Cut(entry, "-")
			start, err := netip.ParseAddr(strings.TrimSpace(startStr))
			if err != nil {
				return nil, fmt.Errorf("trust.sources: invalid range %q: %w", entry, err)
			}
			end, err := netip.ParseAddr(strings.TrimSpace(endStr))
			if err != nil {
				return nil, fmt.Errorf("trust.sources: invalid range %q: %w", entry, err)
			}
			if start.Is4() != end.Is4() {
				return nil, fmt.Errorf("trust.sources: range %q mixes IPv4 and IPv6 addresses", entry)
			}
			if start.Compare(end) > 0 {
				return nil, fmt.Errorf("trust.sources: range %q has start after end", entry)
			}
			out = append(out, ipRangeToCIDRs(start, end)...)
			continue
		}

		if _, err := netip.ParsePrefix(entry); err != nil {
			return nil, fmt.Errorf("trust.sources: invalid CIDR %q: %w", entry, err)
		}
		out = append(out, entry)
	}

	return out, nil
}

func ipRangeToCIDRs(start, end netip.Addr) []string {
	maxBits := start.BitLen()
	var out []string
	for start.IsValid() && start.Compare(end) <= 0 {
		bits := maxBits
		for bits > 0 {
			candidate := netip.PrefixFrom(start, bits-1)
			if candidate.Masked().Addr() != start || prefixLastAddr(candidate).Compare(end) > 0 {
				break
			}
			bits--
		}
		pfx := netip.PrefixFrom(start, bits)
		out = append(out, pfx.String())
		start = prefixLastAddr(pfx).Next()
	}
	return out
}

func prefixLastAddr(pfx netip.Prefix) netip.Addr {
	addr := pfx.Addr()
	b := addr.AsSlice()
	bits := pfx.Bits()
	for i := bits; i < len(b)*8; i++ {
		b[i/8] |= 1 << (7 - uint(i%8))
	}
	last, _ := netip.AddrFromSlice(b)
	return last
}

// Files defines a file to write to a host.
type Files struct {
	// Name identifies the file in the cluster configuration.
	Name string `json:"name"`
	// Source is the local path or URL cargoship reads the file from.
	Source string `json:"src,omitempty"`
	// Destination is the path on the host where cargoship writes the file.
	Destination string `json:"dst,omitempty"`
	// DestinationDirectory is the directory on the host where cargoship writes the file.
	DestinationDirectory string `json:"dstDir,omitempty"`
	// Permission sets the file mode cargoship applies on the host.
	Permission string `json:"perm,omitempty"`
	// User identifies the file owner on the host.
	User string `json:"user,omitempty" jsonschema:"example=root"`
	// Group identifies the file group on the host.
	Group string `json:"group,omitempty" jsonschema:"example=root"`
	// Data holds inline content for the file, as an alternative to Source.
	Data string `json:"data,omitempty"`
}
