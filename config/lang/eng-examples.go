// Copyright 2021 zarf authors
// Copyright 2026 colonel-byte
//
// This file contains code derived from zarf:
// https://github.com/zarf-dev/zarf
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

package lang

const (
	// CmdDistroApplyExample apply example
	CmdDistroApplyExample = `# Bootstrap or upgrade a cluster from a package and a config file
$ cargoship apply ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm

# Decrypt vault-encrypted registry credentials with a password file
$ cargoship apply ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --vault-password-file ./vault-pass.txt

# Upgrade workers 25% at a time instead of all at once
$ cargoship apply ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --work-concurrency 25%

# Update /etc/hosts, the firewall, and fapolicyd on every node as part of the apply
$ cargoship apply ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm -H -F -f

# Add the node-role label to each node, and leave the local kubeconfig untouched
$ cargoship apply ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --label-nodes --update-kubeconfig=false`

	// CmdDistroPrepareExample prepare example
	CmdDistroPrepareExample = `# Prepare every node in the config for an install
$ cargoship prepare ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm

# Report what a run would change, without changing any host
$ cargoship prepare ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --dry-run

# Prepare at most five hosts at a time
$ cargoship prepare ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --concurrency 5`

	// CmdDistroResetExample reset example
	CmdDistroResetExample = `# Reset an RKE2 cluster, uninstalling the engine and removing its data
$ cargoship reset --config ./cargoship-config.yaml --distro rke2 --confirm

# Reset a K3s cluster
$ cargoship reset --config ./cargoship-config.yaml --distro k3s --confirm

# Reset at most five hosts at a time
$ cargoship reset --config ./cargoship-config.yaml --distro rke2 --confirm --concurrency 5

# Reset workers 25% at a time
$ cargoship reset --config ./cargoship-config.yaml --distro rke2 --confirm --work-concurrency 25%`

	// CmdDistroEtcdSnapshotExample etcd-snapshot example
	CmdDistroEtcdSnapshotExample = `# Save a snapshot of an RKE2 cluster before an upgrade
$ cargoship etcd-snapshot save --config ./cargoship-config.yaml --distro rke2 --name pre-upgrade

# List the snapshots every control-plane node holds
$ cargoship etcd-snapshot ls --config ./cargoship-config.yaml --distro rke2`

	// CmdDistroEtcdSnapshotSaveExample etcd-snapshot save example
	CmdDistroEtcdSnapshotSaveExample = `# Save a snapshot of an RKE2 cluster before an upgrade
$ cargoship etcd-snapshot save --config ./cargoship-config.yaml --distro rke2 --name pre-upgrade

# Save one on an upstream cluster that has set cargoship.etcd.snapshot.enabled
$ cargoship etcd-snapshot save --config ./cargoship-config.yaml --distro upstream --name pre-upgrade

# Use the distro set in the resolved cargoship config, and the default name
$ cargoship etcd-snapshot save --config ./cargoship-config.yaml`

	// CmdDistroEtcdSnapshotRestoreExample etcd-snapshot restore example
	CmdDistroEtcdSnapshotRestoreExample = `# Find the snapshot to restore, and the node that holds it
$ cargoship etcd-snapshot ls --config ./cargoship-config.yaml --distro upstream

# Restore it on that node of an upstream cluster
$ cargoship etcd-snapshot restore --config ./cargoship-config.yaml --distro upstream --host kc0 --snapshot /var/lib/etcd-snapshots/pre-upgrade-kc0-1767225600.db --confirm

# Restore one on an RKE2 cluster
$ cargoship etcd-snapshot restore --config ./cargoship-config.yaml --distro rke2 --host kc0 --snapshot /var/lib/rancher/rke2/server/db/snapshots/pre-upgrade-kc0-1767225600 --confirm`

	// CmdDistroEtcdSnapshotLsExample etcd-snapshot ls example
	CmdDistroEtcdSnapshotLsExample = `# List the snapshots on every control-plane node of a K3s cluster
$ cargoship etcd-snapshot ls --config ./cargoship-config.yaml --distro k3s

# List them on an upstream cluster
$ cargoship etcd-snapshot ls --config ./cargoship-config.yaml --distro upstream

# Use the distro set in the resolved cargoship config
$ cargoship etcd-snapshot ls --config ./cargoship-config.yaml`

	// CmdDistroKubeConfigExample kube-config example
	CmdDistroKubeConfigExample = `# Fetch the admin kubeconfig from an RKE2 control-plane node
$ cargoship kube-config --config ./cargoship-config.yaml --distro rke2

# Fetch it from a K3s cluster
$ cargoship kube-config --config ./cargoship-config.yaml --distro k3s

# Use the distro set in the resolved cargoship config
$ cargoship kube-config --config ./cargoship-config.yaml

# Add the cluster without switching the current context to it
$ cargoship kube-config --config ./cargoship-config.yaml --set-current-context=false`

	// CmdDistroEngineConfigSyncExample engine-config-sync example
	CmdDistroEngineConfigSyncExample = `# Sync registry, audit, and pod security config to every node that has drifted
$ cargoship engine-config-sync ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm

# Decrypt vault-encrypted registry credentials with a password file
$ cargoship engine-config-sync ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --vault-password-file ./vault-pass.txt

# Restart at most 25% of the workers at a time
$ cargoship engine-config-sync ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --work-concurrency 25%

# Sync without touching the local kubeconfig
$ cargoship engine-config-sync ./build/cargoship-distro-amd64.tar.zst --config ./cargoship-config.yaml --confirm --update-kubeconfig=false`

	// CmdDistroCreateExample create example
	CmdDistroCreateExample = `# Build a package from the definition in the current directory
$ cargoship create .

# Build from another directory, writing the package to ./build/
$ cargoship create ./distro-defs -o ./build/

# Pull images through an internal mirror instead of their upstream registry
$ cargoship create ./distro-defs --registry-override docker.io=mirror.example.com

# Download files through an internal mirror instead of their upstream host
$ cargoship create ./distro-defs --file-override https://rpm.rancher.io=https://mirror.example.com/rpm-rancher

# Build from files staged on disk ahead of time, with no network at all
$ cargoship create ./distro-defs --file-override https://rpm.rancher.io=/srv/staged/rpm-rancher

# Sign the package as it is built, without prompting for the key password
$ cargoship create ./distro-defs --signing-key ./private-key.pem --confirm

# Build a byte-identical package on every run
$ cargoship create ./distro-defs --reproducible`

	// CmdDistroPublishExample publish example
	CmdDistroPublishExample = `# Publish a package to an OCI registry
$ cargoship publish ./build/cargoship-rancher-rke2-amd64-1.0.0.tar.zst oci://ghcr.io/my-org

# Publish and re-sign the package with a different key
$ cargoship publish ./build/cargoship-rancher-rke2-amd64-1.0.0.tar.zst oci://ghcr.io/my-org --signing-key ./private-key.pem --confirm

# Retry failed layer uploads over a slow link
$ cargoship publish ./build/cargoship-rancher-rke2-amd64-1.0.0.tar.zst oci://ghcr.io/my-org --retries 3 --oci-concurrency 3

# Refuse to publish unless the package carries a signature this key validates
$ cargoship publish ./build/cargoship-rancher-rke2-amd64-1.0.0.tar.zst oci://ghcr.io/my-org --verify=always --key ./public-key.pem`

	// CmdPackagePullExample pull example
	CmdPackagePullExample = `# Pull a package into the current directory
$ cargoship pull oci://ghcr.io/my-org/my-package:1.0.0

# Pull it into ./build/ instead
$ cargoship pull oci://ghcr.io/my-org/my-package:1.0.0 --output ./build/

# Check the downloaded package against a known checksum
$ cargoship pull oci://ghcr.io/my-org/my-package:1.0.0 --shasum 4a4f1f5eb0a1e3f2c9b6d0b2b6a0d3f4c5e6a7b8c9d0e1f2a3b4c5d6e7f8a9b0

# Refuse to keep the package unless a signature validates against this key
$ cargoship pull oci://ghcr.io/my-org/my-package:1.0.0 --verify=always --key ./public-key.pem
`

	// CmdPackageImportExample import example
	CmdPackageImportExample = `# Import a Skopeo oci-archive into the current directory
$ cargoship import ./my-package.tar

# Import an oci-archive into a specific output directory
$ cargoship import ./my-package.tar --output ./build/

# Import an extracted OCI directory layout
$ cargoship import ./oci-layout-dir -o ./build/
`

	// CmdDistroSignExample sign example
	CmdDistroSignExample = `# Sign an unsigned package
$ cargoship sign cargoship-rancher-rke2-amd64-1.0.0.tar.zst --signing-key ./private-key.pem

# Re-sign with a new key (overwrite existing signature)
$ cargoship sign cargoship-rancher-rke2-amd64-1.0.0.tar.zst --signing-key ./new-key.pem --overwrite

# Sign a package from an OCI registry and output to a local directory
$ cargoship sign oci://ghcr.io/my-org/my-package:1.0.0 --signing-key ./private-key.pem --output ./signed/

# Sign a package and publish directly to an OCI registry
$ cargoship sign cargoship-rancher-rke2-amd64-1.0.0.tar.zst --signing-key ./private-key.pem --output oci://ghcr.io/my-org/signed-packages

# Sign with a key held in an environment variable rather than on disk
$ cargoship sign cargoship-rancher-rke2-amd64-1.0.0.tar.zst --signing-key env://COSIGN_PRIVATE_KEY`

	// CmdDistroVerifyExample verify example
	CmdDistroVerifyExample = `# Verify a signed package against a public key
$ cargoship verify cargoship-rancher-rke2-amd64-1.0.0.tar.zst --key ./cosign.pub

# Verify a package in an OCI registry
$ cargoship verify oci://ghcr.io/my-org/my-package:1.0.0 --key ./cosign.pub


# Match the signer identity by pattern instead
`

	// CmdSha256SumExample sha256sum example
	CmdSha256SumExample = `# Checksum a local file
$ cargoship dev sha256sum ./build/cargoship-rancher-rke2-amd64-1.0.0.tar.zst

# Checksum a remote file, downloading it first
$ cargoship dev sha256sum https://example.com/artifact.tar.gz

# Checksum one file inside an archive, for use with a component's files.extractPath
$ cargoship dev sha256sum ./artifact.tar.gz --extract-path ./bin/tool

# Checksum one layer of an OCI artifact, for use with a file entry's oci:// source
$ cargoship dev sha256sum oci://ghcr.io/cri-o/bundle:d816c7e --layer cri-o/bin/crio --arch amd64

# Checksum a member of a layer that is itself a tarball
$ cargoship dev sha256sum oci://ghcr.io/zarf-dev/packages/init:v0.89.0 \
    --layer components/zarf-injector.tar --extract-path zarf-injector/files/0/zarf-injector

# Identify a package however its archive was compressed, to compare two archives
$ cargoship dev sha256sum ./build/cargoship-rancher-rke2-amd64-1.0.0.tar.zst --extract-path distro.yaml`

	// CmdVaultEncryptExample vault encrypt example
	CmdVaultEncryptExample = `# Encrypt a registry password for a config file's user/pass/token field
$ cargoship vault encrypt my-registry-password --vault-password-file ./vault-pass.txt

# Omit the value to be prompted for it, with the input hidden
$ cargoship vault encrypt --vault-password-file ./vault-pass.txt

# Encrypt a value piped in on stdin
$ printf my-registry-password | cargoship vault encrypt --vault-password-file ./vault-pass.txt

# Encrypt the contents of a file
$ cargoship vault encrypt --vault-password-file ./vault-pass.txt < ./registry-token.txt

# Encrypt to age public keys instead, so no shared password has to be handed around
$ cargoship vault encrypt my-registry-password --age-recipient age1ql3z7hjy54pw3hyww5ayyfg7zqgvc7w3j2elw8zmrj2kg5sfn9aqmcac8p

# Encrypt to every key a team keeps in one file, each of whom can decrypt on their own
$ cargoship vault encrypt my-registry-password --age-recipients-file ./recipients.txt`

	// CmdVaultEncryptPathExample vault encrypt-path example
	CmdVaultEncryptPathExample = `# Encrypt the password a config already holds for its first registry
$ cargoship vault encrypt-path ./cluster.yaml '.spec.config.registries[0].auth.pass' --vault-password-file ./vault-pass.txt

# Encrypt several values in one pass; the file is written once, after all of them have encrypted
$ cargoship vault encrypt-path ./cluster.yaml '.x-tra.test.user' '.x-tra.test.pass' --vault-password-file ./vault-pass.txt

# Encrypt a registry's inline CA certificate, however many lines of PEM it runs to
$ cargoship vault encrypt-path ./cluster.yaml '.spec.config.registries[0].tls.ca' --vault-password-file ./vault-pass.txt

# See what the file would become without writing it
$ cargoship vault encrypt-path ./cluster.yaml '.spec.config.registries[0].auth.token' --vault-password-file ./vault-pass.txt --dry-run

# Encrypt to an age recipient instead of a vault password
$ cargoship vault encrypt-path ./cluster.yaml '.spec.config.registries[0].auth.pass' --age-recipient age1ql3z7hjy54pw3hyww5ayyfg7zqgvc7w3j2elw8zmrj2kg5sfn9aqmcac8p`

	// CmdVaultEncryptFileExample vault encrypt-file example
	CmdVaultEncryptFileExample = `# Encrypt every registry credential in a cluster configuration
$ cargoship vault encrypt-file ./cluster.yaml --vault-password-file ./vault-pass.txt

# See what the file would become without writing it
$ cargoship vault encrypt-file ./cluster.yaml --vault-password-file ./vault-pass.txt --dry-run

# Vault a configuration before committing it
$ cargoship vault encrypt-file ./cluster.yaml --vault-password-file ./vault-pass.txt && git add ./cluster.yaml

# Encrypt to the age recipients a team keeps in its config file, with no keys on the command line
$ cargoship vault encrypt-file ./cluster.yaml

# Encrypt to the SSH keys a team already distributes, using its authorized_keys file as it is
$ cargoship vault encrypt-file ./cluster.yaml --age-recipients-file ./authorized_keys`

	// CmdVaultDecryptFileExample vault decrypt-file example
	CmdVaultDecryptFileExample = `# Decrypt every registry credential in a cluster configuration
$ cargoship vault decrypt-file ./cluster.yaml --vault-password-file ./vault-pass.txt

# Check that every encrypted credential decrypts, without writing plaintext to disk
$ cargoship vault decrypt-file ./cluster.yaml --vault-password-file ./vault-pass.txt --dry-run > /dev/null

# Decrypt a configuration encrypted to an age recipient
$ cargoship vault decrypt-file ./cluster.yaml --age-identity-file ./key.txt

# Decrypt one encrypted to an SSH public key, using the private key it pairs with
$ cargoship vault decrypt-file ./cluster.yaml --age-identity-file ~/.ssh/id_ed25519

# Rotate the password a whole configuration is vaulted with
$ cargoship vault decrypt-file ./cluster.yaml --vault-password-file ./old-pass.txt
$ cargoship vault encrypt-file ./cluster.yaml --vault-password-file ./new-pass.txt`
	// CmdVaultRekeyExample vault rekey example
	CmdVaultRekeyExample = `# Move every encrypted registry credential in a cluster configuration to a new vault password
$ cargoship vault rekey ./cluster.yaml --vault-password-file ./old-pass.txt --new-vault-password-file ./new-pass.txt

# Re-salt every encrypted registry credential, keeping the password the file already uses
$ cargoship vault rekey ./cluster.yaml --vault-password-file ./vault-pass.txt

# Check what a rotation would produce without writing it back
$ cargoship vault rekey ./cluster.yaml --vault-password-file ./old-pass.txt --new-vault-password-file ./new-pass.txt --dry-run

# Move a vaulted configuration onto age, reading with the old password and writing to the recipients
$ cargoship vault rekey ./cluster.yaml --vault-password-file ./vault-pass.txt --age-recipient age1ql3z7hjy54pw3hyww5ayyfg7zqgvc7w3j2elw8zmrj2kg5sfn9aqmcac8p

# Re-encrypt to a smaller recipient set, which is how access is revoked
$ cargoship vault rekey ./cluster.yaml --age-identity-file ./key.txt --age-recipients-file ./recipients.txt
`

	// CmdVaultKeygenExample vault keygen example
	CmdVaultKeygenExample = `# Generate a key pair, writing the private key to a file and printing the public key
$ cargoship vault keygen --output ~/.age/cargoship.key

# The same, redirecting instead, which leaves the file mode up to your shell
$ cargoship vault keygen > ~/.age/cargoship.key

# Recover the public key from an identity file you still hold
$ cargoship vault keygen --public-key ~/.age/cargoship.key

# Encrypt a configuration to the key that was just generated, and read it back
$ cargoship vault encrypt-file ./cluster.yaml --age-recipient age1ql3z7hjy54pw3hyww5ayyfg7zqgvc7w3j2elw8zmrj2kg5sfn9aqmcac8p
$ cargoship vault decrypt-file ./cluster.yaml --age-identity-file ~/.age/cargoship.key
`

	// CmdVaultDecryptExample vault decrypt example
	CmdVaultDecryptExample = `# Decrypt a value copied out of a config file
$ cargoship vault decrypt '$ANSIBLE_VAULT;1.1;AES256
3862...' --vault-password-file ./vault-pass.txt

# Decrypt a value held in a file
$ cargoship vault decrypt --vault-password-file ./vault-pass.txt < ./encrypted-token.txt

# Write a decrypted CA certificate straight out to a PEM file
$ cargoship vault decrypt --vault-password-file ./vault-pass.txt < ./encrypted-ca.txt > ./ca.pem

# Check a value round-trips under the password a config will be applied with
$ cargoship vault encrypt hunter2 --vault-password-file ./vault-pass.txt | cargoship vault decrypt --vault-password-file ./vault-pass.txt

# Decrypt an age value; pipe it in, since an age value begins with dashes and reads as a flag
$ cargoship vault decrypt --age-identity-file ./key.txt < ./encrypted-token.txt

# The same value as an argument, with "--" after the flags to end flag parsing
$ cargoship vault decrypt --age-identity-file ./key.txt -- "$(cat ./encrypted-token.txt)"`

	// CmdVaultDecryptPathExample vault decrypt-path example
	CmdVaultDecryptPathExample = `# Put the plaintext password back into a config, in place of the ciphertext
$ cargoship vault decrypt-path ./cluster.yaml '.spec.config.registries[0].auth.pass' --vault-password-file ./vault-pass.txt

# Decrypt several values in one pass
$ cargoship vault decrypt-path ./cluster.yaml '.x-tra.test.user' '.x-tra.test.pass' --vault-password-file ./vault-pass.txt

# Check that a vaulted value decrypts, without writing the plaintext to disk
$ cargoship vault decrypt-path ./cluster.yaml '.spec.config.registries[0].auth.pass' --vault-password-file ./vault-pass.txt --dry-run

# Rotate the password a config is vaulted with
$ cargoship vault decrypt-path ./cluster.yaml '.spec.config.registries[0].auth.pass' --vault-password-file ./old-pass.txt
$ cargoship vault encrypt-path ./cluster.yaml '.spec.config.registries[0].auth.pass' --vault-password-file ./new-pass.txt`

	// CmdInventoryFromAnsibleExample inventory from-ansible example
	CmdInventoryFromAnsibleExample = `# Translate a resolved Ansible inventory, and check the result against the schema
$ cargoship inventory from-ansible ./resolved.json -o ./inventory.yaml
$ cargoship validate ./inventory.yaml

# Read from stdin and write to stdout, so it composes with whatever produced the projection
$ cargoship inventory from-ansible < ./resolved.json | tee ./inventory.yaml

# Translate one projection of a fleet for a second cluster without rewriting it
$ cargoship inventory from-ansible ./resolved.json --name staging --loadbalancer staging-kc.test.com
`

	// CmdSchemaExample schema example
	CmdSchemaExample = `# Write the inventory schema next to an inventory file, for an editor to read
$ cargoship schema inventory -o ./cluster-v1alpha1-schema.json

# Then point the inventory at it, as its first line
$ head -1 ./inventory.yaml
# yaml-language-server: $schema=./cluster-v1alpha1-schema.json

# Compose in a package's own values, so spec.config.values completes too
$ cargoship schema inventory --package ./package.tar.zst -o ./inventory.schema.json

# The same, straight from a package source directory, before it is built
$ cargoship schema inventory --package ./example/rke2-cilium-vsphere/v1_37/v1.37.0-rke2r1

# The schema for a distro.yaml, and for a cargoship config file
$ cargoship schema package -o ./distro.schema.json
$ cargoship schema config -o ./cargoship.schema.json`

	// CmdValidateExample validate example
	CmdValidateExample = `
# Check a cluster inventory against the inventory schema:
$ cargoship validate ./inventory.yaml

# Check every inventory in a directory, reporting all of them in one pass:
$ cargoship validate ./inventories/*.yaml

# Check a cargoship config file, which declares no kind of its own:
$ cargoship validate --kind config ./cargoship-config.yaml

# Check an inventory's spec.config.values against the package it will be installed with:
$ cargoship validate ./inventory.yaml --package ./package.tar.zst
`

	// CmdVersionExample version example
	CmdVersionExample = `# Print the version of the running binary
$ cargoship version

# Print the full build information as YAML
$ cargoship version --output yaml

# Print it as JSON, for piping into jq
$ cargoship version -o json`
	// CmdDevZarfYAMLExample zarf yaml example
	CmdDevZarfYAMLExample = `
# Write a zarf.yaml for a published package
$ cargoship dev zarf yaml oci://registry.example.com/distros/rancher-k3s-multi:1.36.4-k3s1 > zarf.yaml`
	// CmdDevZarfPackageExample zarf package example
	CmdDevZarfPackageExample = `
# Write a Zarf package holding a distro package, and deploy it
$ cargoship dev zarf package ./cargoship-rancher-k3s-multi-multi-1.36.4-k3s1.tar.zst
$ zarf package deploy ./zarf-package-distro-rancher-k3s-multi-amd64-1.36.4-k3s1.tar.zst`
	// CmdRedactReceiptExample redact-receipt example
	CmdRedactReceiptExample = `
# Print a shareable copy of a run receipt
$ cargoship dev redact-receipt ./apply-20260928-143000.json

# Write one to a file, ready to attach to an issue
$ cargoship dev redact-receipt ./apply-20260928-143000.json -o ./share.json
`
)
