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

// Package types is a little bit of a hacky way to generate the cargo-ship-config jsonschema
package types

import (
	"github.com/invopop/jsonschema"
	orderedmap "github.com/pb33f/ordered-map/v2"
)

// CommonRegistries are suggested, non-exhaustive registry names used in generated
// schemas -- editors with YAML/JSON schema support (e.g. the redhat.vscode-yaml
// extension) offer them as autocomplete, for RegistryOverrideMap's registry_override
// keys here and for RegistryName's registry name field in the cluster API.
var CommonRegistries = []string{
	"docker.io",
	"ghcr.io",
	"quay.io",
	"gcr.io",
	"registry.k8s.io",
	"public.ecr.aws",
}

// CommonFileSources are suggested, non-exhaustive URL prefixes used in generated schemas as
// autocomplete for FileOverrideMap's file_override keys, the same way CommonRegistries is used
// for registry_override. They are the hosts a distro definition most often downloads from.
var CommonFileSources = []string{
	"https://rpm.rancher.io",
	"https://github.com",
	"https://pkgs.k8s.io",
	"https://get.k3s.io",
	"https://download.docker.com",
}

// DistroConfig holds the values for the `.`, or root, section of the config file
type DistroConfig struct {
	// CachePath is the folder where cargoship caches what it fetches: oras artifacts, and the release assets the example generation targets read
	CachePath string `json:"cache_dir,omitempty" mapstructure:"cache_dir"`
	// DistroOpts are various options used by the command
	DistroOpts DistroOptions `json:"distro,omitempty" mapstructure:"distro"`
	// LogFormat how the logs are displayed well running
	LogFormat string `json:"log_format,omitempty" mapstructure:"log_format" jsonschema:"enum=console,enum=json,enum=dev,default=console"`
	// LogLevel the level of logs that will be displayed
	LogLevel string `json:"log_level,omitempty" mapstructure:"log_level" jsonschema:"enum=warn,enum=info,enum=debug,enum=trace,default=info"`
	// NoColor whether to disable terminal color codes in logging and stdout prints
	NoColor bool `json:"no_color,omitempty" mapstructure:"no_color"`
	// LogFile enables always writing a full-verbosity debug log to a file, regardless of LogLevel
	LogFile bool `json:"log_file,omitempty" mapstructure:"log_file"`
	// Architecture the CPU architecture to use for OCI operations
	Architecture string `json:"architecture,omitempty" mapstructure:"architecture"`
	// TempDirectory the directory where we store stuff before deleting them
	TempDirectory string `json:"tmp_dir,omitempty" mapstructure:"tmp_dir" jsonschema:"default=/tmp"`
	// Timeout how long one batch of hosts may spend on a step before the run fails, as a duration such as 45m.
	// Uploading files and images to the hosts is not limited by it.
	Timeout string `json:"timeout,omitempty" mapstructure:"timeout" jsonschema:"default=60m"`
	// AgeOpts are the age keys used to encrypt and decrypt registry credentials
	AgeOpts AgeOptions `json:"age,omitempty" mapstructure:"age"`
}

// AgeOptions holds the values for the `.age` section of the config file, the age alternative to
// the Ansible Vault password given by --vault-password-file.
//
// It sits at the root rather than under `.distro` because both halves of the workflow read it: the
// `cargoship vault` commands that write ciphertext into a cluster configuration, and the install
// commands that read it back at apply time.
//
// Each is a list because age is built around encrypting to more than one key: a configuration is
// normally encrypted to every operator who has to apply it plus whatever CI holds, and an operator
// may hold more than one identity. Recipients here are equivalent to repeating --age-recipient,
// which is what makes a shared recipient set something a team can commit alongside the config
// rather than something every command line has to restate.
type AgeOptions struct {
	// IdentityFiles are paths to identity files, each holding either the age private keys that
	// decrypt registry credentials or an SSH private key. A leading ~ is expanded to the home
	// directory of the user running cargoship. Equivalent to repeating --age-identity-file.
	IdentityFiles []string `json:"identity_files,omitempty" mapstructure:"identity_files" jsonschema:"example=~/.age/cargoship.key,example=/home/operator/.ssh/id_ed25519"`
	// Recipients are the public keys registry credentials are encrypted to, each either an age
	// recipient or an SSH public key. Equivalent to repeating --age-recipient.
	Recipients []string `json:"recipients,omitempty" mapstructure:"recipients" jsonschema:"example=age1ql3z7hjy54pw3hyww5ayyfg7zqgvc7w3j2elw8zmrj2kg5sfn9aqmcac8p,example=age19h0ngeasgxd5vpcfavgavma2m39cmq3a2xlhggs6u0r5rtscx5ms0gw4jh,example=ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExample operator@example.com"`
	// RecipientsFiles are paths to files holding public keys, one per line, with # comments
	// allowed, mixing age recipients and SSH public keys freely. An authorized_keys file works as
	// it is. A leading ~ is expanded to the home directory of the user running cargoship.
	// Equivalent to repeating --age-recipients-file.
	RecipientsFiles []string `json:"recipients_files,omitempty" mapstructure:"recipients_files" jsonschema:"example=/etc/cargoship/recipients.txt,example=~/.ssh/authorized_keys"`
}

// DistroOptions holds the values for the `.distro` section of the config file
type DistroOptions struct {
	// CreateOpts are options used by the create subcommand
	CreateOpts DistroCreateOptions `json:"create,omitempty" mapstructure:"create"`
	// PublishOpts are options used by the publish subcommand
	PublishOpts DistroPublishOptions `json:"publish,omitempty" mapstructure:"publish"`
	// OCIConcurrency is how many concurrent oci artifacts that will be pushed at a time
	OCIConcurrency int `json:"oci_concurrency,omitempty" mapstructure:"oci_concurrency"`
	// Concurrency how many nodes we will try to interact with at a time, 0 means that all nodes will be done at once
	Concurrency int `json:"concurrency,omitempty" mapstructure:"concurrency" jsonschema:"minimum=0"`
	// UploadLimit is the most apply and prepare upload per second, across all hosts together, as a size such as 512KiB, 4MiB or 1GiB. Empty or 0 is no limit. Only file uploads count; commands and their output do not
	UploadLimit string `json:"upload_limit,omitempty" mapstructure:"upload_limit" jsonschema:"example=512KiB,example=4MiB,example=1GiB"`
	// FirewallUpdate whether apply updates the host firewall
	FirewallUpdate bool `json:"firewall,omitempty" mapstructure:"firewall"`
	// HostUpdate whether apply updates the /etc/hosts file on every host
	HostUpdate bool `json:"hosts,omitempty" mapstructure:"hosts"`
	// AllowUnmanagedNodes whether an apply continues when the cluster holds a node that no host
	// in the config accounts for
	AllowUnmanagedNodes bool `json:"allow_unmanaged_nodes,omitempty" mapstructure:"allow_unmanaged_nodes"`
	// AllowDowngrade whether a run continues when a host already runs an engine version newer
	// than the one the package carries
	AllowDowngrade bool `json:"allow_downgrade,omitempty" mapstructure:"allow_downgrade"`
	// StrictValues whether a package whose values hold a key under cargoship that this version of
	// cargoship does not know is refused, before any host is touched. When false such a key is
	// warned about and skipped, so a package can be newer than the binary that installs it.
	// Honoured by apply, dev apply, prepare and engine-config-sync, the commands that load a package
	StrictValues bool `json:"strict_values,omitempty" mapstructure:"strict_values"`
	// LabelNodes whether we will check and add the node-role.kubernetes.io/<profile> label on nodes
	LabelNodes bool `json:"label_nodes,omitempty" mapstructure:"label_nodes" jsonschema:"default=true"`
	// UpdateKubeConfig whether we will update a kubeconfig file with the admin creds for the cluster
	UpdateKubeConfig bool `json:"update_kubeconfig,omitempty" mapstructure:"update_kubeconfig" jsonschema:"default=true"`
	// KubeConfig path of the kubeconfig file the admin creds are merged into, the standard
	// location -- KUBECONFIG, else ~/.kube/config -- when empty
	KubeConfig string `json:"kubeconfig,omitempty" mapstructure:"kubeconfig"`
	// SetCurrentContext whether kube-config, apply and engine-config-sync make the cluster the
	// current context of the kubeconfig they update. When false the current context is left as it was
	SetCurrentContext bool `json:"set_current_context,omitempty" mapstructure:"set_current_context" jsonschema:"default=true"`
	// ReceiptPath is where the lifecycle commands -- apply, prepare, reset and
	// engine-config-sync -- write the structured JSON record of a run, empty for no receipt.
	// Equivalent to --receipt-path, and templated the same way: {command} expands to the
	// command that ran and {timestamp} to when it started, so one configured value gives
	// every run its own file rather than overwriting the last.
	ReceiptPath string `json:"receipt_path,omitempty" mapstructure:"receipt_path" jsonschema:"example=/var/log/cargoship/receipts/{command}-{timestamp}.json"`
	// WorkerConcurrency number of worker nodes that will be upgraded at once, as a fixed count
	// ("5") or a percentage of the batch ("25%")
	WorkerConcurrency string `json:"worker_concurrency,omitempty" mapstructure:"worker_concurrency" jsonschema:"oneof_type=string;integer" jsonschema_extras:"examples=1,examples=5,examples=25%,examples=100%"`
	// NodeReady is how a node has to look after its engine restarts before apply and engine-config-sync move on to the next one
	NodeReady NodeReadyOptions `json:"node_ready,omitempty" mapstructure:"node_ready"`
	// Retry how many times an operation is retried before the run fails, including a
	// package push to an OCI registry -- it is what --retries defaults to on publish
	// and sign
	Retry int `json:"retry,omitempty" mapstructure:"retry" jsonschema:"minimum=0"`
	// Type of distro we are interacting with
	Type string `json:"type,omitempty" mapstructure:"type" jsonschema:"enum=rke2,enum=k3s,enum=upstream,enum=k0s"`
	// Output the folder that we will create the distro tar balls in
	Output string `json:"output,omitempty" mapstructure:"output"`
	// Verify the Cargoship package signature
	Verify string `json:"verify,omitempty" mapstructure:"-" jsonschema:"enum=never,enum=if-possible,enum=always"` // mapstructure:"-": common_verify.go needs v.IsSet to distinguish "unset" from "set to zero value" (never read from the resolved struct)
	// PublicKey path to public key file for validating signed packages
	PublicKey string `json:"public_key,omitempty" mapstructure:"public_key"`
}

// NodeReadyOptions sets how a restarted node is checked before a rollout moves on.
type NodeReadyOptions struct {
	// Interval is the time between two checks, as a Go duration
	Interval string `json:"interval,omitempty" mapstructure:"interval" jsonschema:"default=10s,example=5s,example=30s"`
	// Passes is how many checks in a row have to find the node Ready. One that does not starts the count again
	Passes int `json:"passes,omitempty" mapstructure:"passes" jsonschema:"minimum=1,default=3"`
}

// DistroCreateOptions holds the values for the `.distro.create` section of the config file
type DistroCreateOptions struct {
	// RegistryOverride maps a source registry to the registry cargoship uses instead
	// when pulling images, for example {"docker.io": "mirror.example.com"}
	RegistryOverride RegistryOverrideMap `json:"registry_override,omitempty" mapstructure:"-"` // mapstructure:"-": viper always splits a map key on "." when merging its settings tree, so a domain key like "docker.io" gets silently corrupted into a nested map; read directly from the config file instead (see initViper in cmd/viper.go)
	// FileOverride maps a source URL prefix to the location cargoship downloads from
	// instead, for example {"https://rpm.rancher.io": "https://mirror.example.com/rpm-rancher"}.
	// The value may also be a local directory, for builds from pre-staged assets.
	FileOverride FileOverrideMap `json:"file_override,omitempty" mapstructure:"-"` // mapstructure:"-": same reasoning as RegistryOverride above, and more so -- a URL key carries ".", ":" and "/"
	// ContentStore is a local content bundle that images and files are resolved from instead
	// of being fetched over the network: a hauler store (https://github.com/hauler-dev/hauler)
	// as either a store directory or an archive written by `hauler store save`, or a built
	// zarf package (https://github.com/zarf-dev/zarf). Which format it is is read from the
	// bundle itself, not from the path. Content the store does not hold still comes from the
	// source the distro definition declared, so a partial store works. A file is accepted
	// from the store only when the definition declares a shasum for it, since nothing else
	// would verify bytes the definition's author never saw. Honoured by `cargoship create`.
	//
	// Several bundles may be listed, and they are read as one: a zarf package carries a
	// single architecture by construction, so a build targeting two needs one package per
	// architecture. A file entry is answered by the first bundle holding that entry's
	// architecture, and an image reference by every bundle holding it at once.
	ContentStore []string `json:"content_store,omitempty" mapstructure:"content_store" jsonschema:"example=/opt/hauls/haul.tar.zst,example=~/packages/zarf-package-foo-amd64.tar.zst"`
	// Zarf writes the package as a Zarf package, which `zarf package deploy` puts in a Zarf
	// registry and cargoship reads like any other package archive. No ordinary archive is
	// written beside it. Honoured by `cargoship create`.
	Zarf bool `json:"zarf,omitempty" mapstructure:"zarf"`
	// HaulerStore is the former spelling of ContentStore, which reads a hauler store and
	// nothing else.
	//
	// Deprecated: set content_store instead, which reads the same hauler stores plus zarf
	// packages. This key is still honoured when content_store is unset.
	HaulerStore string `json:"hauler_store,omitempty" mapstructure:"hauler_store" jsonschema:"deprecated=true,example=/opt/hauls/haul.tar.zst,example=~/hauls/rke2/store"`
}

// DistroPublishOptions holds the values for the `.distro.publish` section of the config file
type DistroPublishOptions struct {
	// SigningKey is the private key used to sign, or re-sign, the package: a local file path, or env://ENV_VAR to read the key from an environment variable. Cloud KMS references are not supported -- they cannot be reached from an air-gapped management node.
	SigningKey string `json:"signing_key,omitempty" mapstructure:"signing_key" jsonschema:"example=/home/runner/.cosign/sign.key,example=env://COSIGN_PRIVATE_KEY"`
	// SigningKeyPassword the password for the private key used for signing
	SigningKeyPassword string `json:"signing_key_password,omitempty" mapstructure:"signing_key_password" jsonschema_extras:"x-sensitive=true"`
	// ArchTags also tags a published package once per architecture, as TAG-ARCH, for a client such as Zarf that cannot read the index the tag names. Honoured by publish, by mirror --publish, and by sign when it publishes.
	ArchTags bool `json:"arch_tags,omitempty" mapstructure:"arch_tags" jsonschema:"default=true"`
}

// RegistryOverrideMap maps a source registry to the registry cargoship uses instead.
// It's a named type (rather than a bare map[string]string) solely so it can implement
// JSONSchemaExtend below and suggest common registries in the generated schema; the
// config file is not restricted to those.
type RegistryOverrideMap map[string]string

// JSONSchemaExtend adds CommonRegistries to the schema's properties, alongside the
// additionalProperties the reflector already set for the map[string]string element
// type, so the suggestions are additive and don't restrict which keys are allowed.
func (RegistryOverrideMap) JSONSchemaExtend(s *jsonschema.Schema) {
	suggestions := orderedmap.New[string, *jsonschema.Schema]()
	for _, registry := range CommonRegistries {
		suggestions.Set(registry, &jsonschema.Schema{Type: "string"})
	}
	s.Properties = suggestions
}

// FileOverrideMap maps a source URL prefix to the location cargoship downloads from instead.
// Like RegistryOverrideMap it is a named type so it can implement JSONSchemaExtend below; the
// config file is not restricted to the suggested keys.
type FileOverrideMap map[string]string

// JSONSchemaExtend adds CommonFileSources to the schema's properties, alongside the
// additionalProperties the reflector already set for the map[string]string element type, so
// the suggestions are additive and don't restrict which keys are allowed.
func (FileOverrideMap) JSONSchemaExtend(s *jsonschema.Schema) {
	suggestions := orderedmap.New[string, *jsonschema.Schema]()
	for _, source := range CommonFileSources {
		suggestions.Set(source, &jsonschema.Schema{Type: "string"})
	}
	s.Properties = suggestions
}
