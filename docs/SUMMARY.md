# Index

[readme](index.md)
[security](security.md)

-----------

# Guides

- [age-encryption](guides/age-encryption.md)
- [ansible-container](guides/ansible-container.md)
- [ansible-inv](guides/ansible-inv.md)
- [ansible-module](guides/ansible-module.md)
- [charts](guides/charts.md)
- [content-store](guides/content-store.md)
- [etcd-snapshots](guides/etcd-snapshots.md)
- [file-override](guides/file-override.md)
- [firewall](guides/firewall.md)
- [generating-definitions](guides/generating-definitions.md)
- [image-tarballs](guides/image-tarballs.md)
- [importing-archives](guides/importing-archives.md)
- [k0s](guides/k0s.md)
- [lxc-containers](guides/lxc-containers.md)
- [mirror-registry](guides/mirror-registry.md)
- [multi-architecture](guides/multi-architecture.md)
- [oci-file-source](guides/oci-file-source.md)
- [package-checksums](guides/package-checksums.md)
- [package-values](guides/package-values.md)
- [profile-concurrency](guides/profile-concurrency.md)
- [registry-override](guides/registry-override.md)
- [removing-hosts](guides/removing-hosts.md)
- [rendering-in-ci](guides/rendering-in-ci.md)
- [selinux](guides/selinux.md)
- [setup-inv](guides/setup-inv.md)
- [signing-packages](guides/signing-packages.md)
- [timeouts](guides/timeouts.md)
- [vault-encryption](guides/vault-encryption.md)


-----------

# Commands

- [cargoship](commands/cargoship.md)
  - [apply](commands/cargoship_apply.md)
  - [create](commands/cargoship_create.md)
  - [dev](commands/cargoship_dev.md)
    - [apply](commands/cargoship_dev_apply.md)
    - [clean-cache](commands/cargoship_dev_clean-cache.md)
    - [redact-receipt](commands/cargoship_dev_redact-receipt.md)
    - [render](commands/cargoship_dev_render.md)
    - [sha256sum](commands/cargoship_dev_sha256sum.md)
    - [zarf](commands/cargoship_dev_zarf.md)
      - [package](commands/cargoship_dev_zarf_package.md)
      - [yaml](commands/cargoship_dev_zarf_yaml.md)
  - [engine-config-sync](commands/cargoship_engine-config-sync.md)
  - [etcd-snapshot](commands/cargoship_etcd-snapshot.md)
    - [ls](commands/cargoship_etcd-snapshot_ls.md)
    - [restore](commands/cargoship_etcd-snapshot_restore.md)
    - [save](commands/cargoship_etcd-snapshot_save.md)
  - [import](commands/cargoship_import.md)
  - [inventory](commands/cargoship_inventory.md)
    - [from-ansible](commands/cargoship_inventory_from-ansible.md)
  - [kube-config](commands/cargoship_kube-config.md)
  - [ls](commands/cargoship_ls.md)
  - [mirror](commands/cargoship_mirror.md)
  - [prepare](commands/cargoship_prepare.md)
  - [publish](commands/cargoship_publish.md)
  - [pull](commands/cargoship_pull.md)
  - [reset](commands/cargoship_reset.md)
  - [schema](commands/cargoship_schema.md)
  - [sign](commands/cargoship_sign.md)
  - [validate](commands/cargoship_validate.md)
  - [vault](commands/cargoship_vault.md)
    - [decrypt-file](commands/cargoship_vault_decrypt-file.md)
    - [decrypt-path](commands/cargoship_vault_decrypt-path.md)
    - [decrypt](commands/cargoship_vault_decrypt.md)
    - [encrypt-file](commands/cargoship_vault_encrypt-file.md)
    - [encrypt-path](commands/cargoship_vault_encrypt-path.md)
    - [encrypt](commands/cargoship_vault_encrypt.md)
    - [keygen](commands/cargoship_vault_keygen.md)
    - [rekey](commands/cargoship_vault_rekey.md)
  - [verify](commands/cargoship_verify.md)
  - [version](commands/cargoship_version.md)


-----------

# Schema

- [ansible-hostvars](schema/ansible-hostvars.md)
- [cluster](schema/cluster.md)
- [config](schema/config.md)
- [distro](schema/distro.md)
- [package-values](schema/package-values.md)


-----------

# Ansible

- [cargoship collection](ansible/cargoship/collection.md)
- [cargoship modules](ansible/cargoship/modules.md)
  - [apply](ansible/cargoship/module_apply.md)
  - [engine_config_sync](ansible/cargoship/module_engine_config_sync.md)
  - [etcd_snapshot](ansible/cargoship/module_etcd_snapshot.md)
  - [kube_config](ansible/cargoship/module_kube_config.md)
  - [prepare](ansible/cargoship/module_prepare.md)
  - [reset](ansible/cargoship/module_reset.md)
- [cargoship roles](ansible/cargoship/roles.md)
  - [cluster](ansible/cargoship/role_cluster.md)


-----------

# Phases

- [apply](phases/apply.md)
- [engine-config-sync](phases/engine-config-sync.md)
- [etcd-snapshot-restore](phases/etcd-snapshot-restore.md)
- [etcd-snapshot](phases/etcd-snapshot.md)
- [kube-config](phases/kube-config.md)
- [prepare](phases/prepare.md)
- [refresh](phases/refresh.md)
- [reset](phases/reset.md)


-----------

# Development

<!-- Excluded from the print page (print.html) by docs/css/print.css. -->

- [build-flags](dev/build-flags.md)
- [e2e-external-inventory](dev/e2e-external-inventory.md)
- [e2e-incus](dev/e2e-incus.md)
- [e2e-phase-tests](dev/e2e-phase-tests.md)
- [e2e-tests](dev/e2e-tests.md)
- [fips-build](dev/fips-build.md)
- [fuzz-tests](dev/fuzz-tests.md)
- [goreleaser](dev/goreleaser.md)
- [mage-test-manual](dev/mage-test-manual.md)
- [mage](dev/mage.md)
- [microvm](dev/microvm.md)
- [package-authoring](dev/package-authoring.md)
- [qemu-setup](dev/qemu-setup.md)
- [shell-completion](dev/shell-completion.md)
- [signing](dev/signing.md)
- [thirdparty-src](dev/thirdparty-src.md)
- [zarf-package](dev/zarf-package.md)
- [zarf-v1alpha1-surface](dev/zarf-v1alpha1-surface.md)


-----------

# Workflows

<!-- Excluded from the print page (print.html) by docs/css/print.css. -->

- [check-go-mod](workflows/check-go-mod.md)
- [check-pins](workflows/check-pins.md)
- [codeql](workflows/codeql.md)
- [commitlint](workflows/commitlint.md)
- [deploy-book](workflows/deploy-book.md)
- [e2e-cluster](workflows/e2e-cluster.md)
- [e2e](workflows/e2e.md)
- [fix-vendor-osv](workflows/fix-vendor-osv.md)
- [pre-commit](workflows/pre-commit.md)
- [prune-example-pr-packages](workflows/prune-example-pr-packages.md)
- [publish-example](workflows/publish-example.md)
- [refresh-examples](workflows/refresh-examples.md)
- [release-please](workflows/release-please.md)
- [release](workflows/release.md)
- [renovate](workflows/renovate.md)
- [scan-lint](workflows/scan-lint.md)
- [scorecard](workflows/scorecard.md)
- [test-build-containers](workflows/test-build-containers.md)
- [unit-tests](workflows/unit-tests.md)


-----------

# Agent

<!-- Excluded from the print page (print.html) by docs/css/print.css. -->

- [ai-usage](agent/ai-usage.md)
- [choice-actions-fork](agent/choice-actions-fork.md)
- [choice-age-encryption](agent/choice-age-encryption.md)
- [choice-ansible-module](agent/choice-ansible-module.md)
- [choice-api-group-move](agent/choice-api-group-move.md)
- [choice-binary-artifact-opa-wasm](agent/choice-binary-artifact-opa-wasm.md)
- [choice-capi-provider](agent/choice-capi-provider.md)
- [choice-coci-fork](agent/choice-coci-fork.md)
- [choice-crypto11-rename](agent/choice-crypto11-rename.md)
- [choice-dependabot-title-length](agent/choice-dependabot-title-length.md)
- [choice-dynamic-kube-client](agent/choice-dynamic-kube-client.md)
- [choice-e2e-stage-split](agent/choice-e2e-stage-split.md)
- [choice-etcd-restore-command](agent/choice-etcd-restore-command.md)
- [choice-etcd-snapshot-ownership](agent/choice-etcd-snapshot-ownership.md)
- [choice-example-release-floor](agent/choice-example-release-floor.md)
- [choice-file-override-shasum](agent/choice-file-override-shasum.md)
- [choice-image-index](agent/choice-image-index.md)
- [choice-image-tarball-names](agent/choice-image-tarball-names.md)
- [choice-in-memory-oci-registry](agent/choice-in-memory-oci-registry.md)
- [choice-managed-manifest-glob](agent/choice-managed-manifest-glob.md)
- [choice-microvm-backend](agent/choice-microvm-backend.md)
- [choice-mirror-record-layout](agent/choice-mirror-record-layout.md)
- [choice-nftables-backend](agent/choice-nftables-backend.md)
- [choice-oci-file-source](agent/choice-oci-file-source.md)
- [choice-osv-vendor-overrides](agent/choice-osv-vendor-overrides.md)
- [choice-phase-e2e-tests](agent/choice-phase-e2e-tests.md)
- [choice-preferred-firewall](agent/choice-preferred-firewall.md)
- [choice-removed-hosts](agent/choice-removed-hosts.md)
- [choice-reset-target-hosts](agent/choice-reset-target-hosts.md)
- [choice-run-receipts](agent/choice-run-receipts.md)
- [choice-selinux-policy](agent/choice-selinux-policy.md)
- [choice-shared-archive-extraction](agent/choice-shared-archive-extraction.md)
- [choice-signing-fork](agent/choice-signing-fork.md)
- [choice-stale-file-record](agent/choice-stale-file-record.md)
- [choice-tofu-provider-removal](agent/choice-tofu-provider-removal.md)
- [choice-unpinnable-hosts](agent/choice-unpinnable-hosts.md)
- [choice-upstream-cni-manifests](agent/choice-upstream-cni-manifests.md)
- [choice-v1alpha1-action-conversion](agent/choice-v1alpha1-action-conversion.md)
- [choice-vault-library](agent/choice-vault-library.md)
- [choice-zarf-collection-removal](agent/choice-zarf-collection-removal.md)
- [design-config-codegen](agent/design-config-codegen.md)
- [handoff-embedded-registry](agent/handoff-embedded-registry.md)
- [ideas-inventory-sources](agent/ideas-inventory-sources.md)
- [todo-chart-disable-image-gating](agent/todo-chart-disable-image-gating.md)
- [todo-content-store-digest-check](agent/todo-content-store-digest-check.md)
- [todo-extractpath-archive-cache](agent/todo-extractpath-archive-cache.md)
- [todo-microvm-egress-blackout](agent/todo-microvm-egress-blackout.md)
- [todo-oci-archive-direct-load](agent/todo-oci-archive-direct-load.md)
- [todo-pkg-action-unit-tests](agent/todo-pkg-action-unit-tests.md)
- [todo-pkg-coci-registry-tests](agent/todo-pkg-coci-registry-tests.md)


-----------

# Misc

<!-- Excluded from the print page (print.html) by docs/css/print.css. -->

- [changelog](misc/changelog.md)
