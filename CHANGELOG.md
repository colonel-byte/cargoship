# Changelog

## [0.51.0](https://github.com/colonel-byte/cargoship/compare/v0.50.0...v0.51.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* **distro:** check the cargoship values against a generated schema ([#1578](https://github.com/colonel-byte/cargoship/issues/1578))
* **distrocfg:** use a host's private address on upstream clusters ([#1568](https://github.com/colonel-byte/cargoship/issues/1568))
* **dev:** write a zarf package from a package archive ([#1548](https://github.com/colonel-byte/cargoship/issues/1548))

### Features

* **ansible:** add the cargoship_etcd_snapshot module ([#1565](https://github.com/colonel-byte/cargoship/issues/1565)) ([6116ac0](https://github.com/colonel-byte/cargoship/commit/6116ac010bab6057279723fa7b0e2ccefd1d3972))
* **ansible:** restore an etcd snapshot from the cargoship_etcd_snapshot module ([#1601](https://github.com/colonel-byte/cargoship/issues/1601)) ([c580d3f](https://github.com/colonel-byte/cargoship/commit/c580d3f84946c19748d5cd55b7768aa968c70d21))
* **cli:** accept etcd as a shorter name for etcd-snapshot ([#1584](https://github.com/colonel-byte/cargoship/issues/1584)) ([e33947e](https://github.com/colonel-byte/cargoship/commit/e33947e43125087f85a5a0906599386f30607f95))
* **cli:** add the etcd-snapshot save and ls commands ([#1564](https://github.com/colonel-byte/cargoship/issues/1564)) ([aced5ed](https://github.com/colonel-byte/cargoship/commit/aced5eddfc2c7ef05b88f49e3e2b933d6bb4d7b1))
* **cli:** add the experimental etcd-snapshot restore command ([#1600](https://github.com/colonel-byte/cargoship/issues/1600)) ([a5217a0](https://github.com/colonel-byte/cargoship/commit/a5217a0b576704d3a375bbf2e6417616275946cf))
* **dev:** write a zarf package from a package archive ([#1548](https://github.com/colonel-byte/cargoship/issues/1548)) ([c7d6206](https://github.com/colonel-byte/cargoship/commit/c7d6206af67b7b584e1ab41f9ee66cdd8f95077b))
* **distrocfg:** use a host's private address on upstream clusters ([#1568](https://github.com/colonel-byte/cargoship/issues/1568)) ([536ce82](https://github.com/colonel-byte/cargoship/commit/536ce82ab2f2beb7dbe61c37725d60fc97904f24))
* **distro:** check the cargoship values against a generated schema ([#1578](https://github.com/colonel-byte/cargoship/issues/1578)) ([789c1f7](https://github.com/colonel-byte/cargoship/commit/789c1f762f1c174c8154e5e51be7ec77a5aa148a))
* **distro:** honour strict values on prepare and engine-config-sync ([#1582](https://github.com/colonel-byte/cargoship/issues/1582)) ([f83337b](https://github.com/colonel-byte/cargoship/commit/f83337bc93f68a8ff2f3a6696e29dcb46326763d))
* **distro:** restore an etcd snapshot on an upstream controller ([#1598](https://github.com/colonel-byte/cargoship/issues/1598)) ([67e20ce](https://github.com/colonel-byte/cargoship/commit/67e20ce1700d92bd803d4f37345e1ab28e281189))
* **distro:** restore an etcd snapshot through the K3s and RKE2 engines ([#1597](https://github.com/colonel-byte/cargoship/issues/1597)) ([4c52a60](https://github.com/colonel-byte/cargoship/commit/4c52a60981e308daef8f5e826d0fa9c1faef7937))
* **distro:** save and list etcd snapshots through the engine ([#1563](https://github.com/colonel-byte/cargoship/issues/1563)) ([c44f93e](https://github.com/colonel-byte/cargoship/commit/c44f93e5868e75adb462512310ec7e482e3c4d44))
* **distro:** schedule etcd snapshots on upstream controllers ([#1560](https://github.com/colonel-byte/cargoship/issues/1560)) ([4757574](https://github.com/colonel-byte/cargoship/commit/4757574427a4331b34fbe2a1143d973d97bb33a4))
* **phase:** restore an etcd snapshot on one controller ([#1599](https://github.com/colonel-byte/cargoship/issues/1599)) ([db4f95c](https://github.com/colonel-byte/cargoship/commit/db4f95cbb4c83ec6d0092c166286d4478860bf74))


### Bug Fixes

* **docs:** show whole-number schema defaults as integers ([#1580](https://github.com/colonel-byte/cargoship/issues/1580)) ([44605bb](https://github.com/colonel-byte/cargoship/commit/44605bb29e5b67f21df16649912070a523c9dbd2))
* **layout:** keep files executable in a pulled package ([#1549](https://github.com/colonel-byte/cargoship/issues/1549)) ([7ad393e](https://github.com/colonel-byte/cargoship/commit/7ad393e56be2c055d94b8761404c1c5d0d3d30cf))
* **phase:** leave a controller with no engine out of the survivors a reset repoints ([#1596](https://github.com/colonel-byte/cargoship/issues/1596)) ([9b04195](https://github.com/colonel-byte/cargoship/commit/9b041959db299e6b302133ab566bd46f1843a331))
* **skills:** open the zellij pane in the bottom right corner ([#1575](https://github.com/colonel-byte/cargoship/issues/1575)) ([a7a4475](https://github.com/colonel-byte/cargoship/commit/a7a44755f608337d83320cce5c39bf8239ffc123))


### Documentation

* **agents:** say that an agent never merges a pull request ([#1571](https://github.com/colonel-byte/cargoship/issues/1571)) ([f6efd57](https://github.com/colonel-byte/cargoship/commit/f6efd57ffb908a5bacc99ea5900023e2df10cf71))
* **agents:** zero-pad the layer number in stack branch names ([#1588](https://github.com/colonel-byte/cargoship/issues/1588)) ([a0d896b](https://github.com/colonel-byte/cargoship/commit/a0d896b710a857942aff3dc8fc7e97767cacc728))
* **ansible:** drop a label_nodes note from modules that have no such parameter ([#1567](https://github.com/colonel-byte/cargoship/issues/1567)) ([d90c30c](https://github.com/colonel-byte/cargoship/commit/d90c30c4746f997c148b9480ea8518e447365d47))
* **guides:** document the experimental etcd restore and drill it end to end ([#1602](https://github.com/colonel-byte/cargoship/issues/1602)) ([cfe1d48](https://github.com/colonel-byte/cargoship/commit/cfe1d4862b2612ab5416c825e50bd1dc68cffcf9))
* **guides:** explain comparing package archive checksums ([#1550](https://github.com/colonel-byte/cargoship/issues/1550)) ([38dc7ff](https://github.com/colonel-byte/cargoship/commit/38dc7ff2e30cd817104f729a34f961435dfcc07c))


### Miscellaneous

* **build:** ignore built binaries and logs in build/ ([#1569](https://github.com/colonel-byte/cargoship/issues/1569)) ([7332aa1](https://github.com/colonel-byte/cargoship/commit/7332aa1662df306019ca66f5d0c2134e050c7666))
* **deps:** update commitlint to v21.4.0 ([#1605](https://github.com/colonel-byte/cargoship/issues/1605)) ([e342e35](https://github.com/colonel-byte/cargoship/commit/e342e3536a932d5ea2af800fd8b4afc44dc537d4))
* **deps:** update module github.com/bodgit/sevenzip to v1.6.10 ([#1572](https://github.com/colonel-byte/cargoship/issues/1572)) ([60505fe](https://github.com/colonel-byte/cargoship/commit/60505fe310b43605b7c8b9df465199475314f91a))
* **deps:** update module github.com/bodgit/sevenzip to v1.6.9 ([#1552](https://github.com/colonel-byte/cargoship/issues/1552)) ([635695f](https://github.com/colonel-byte/cargoship/commit/635695f83b4fe54c6f6db0cebad6ee5a4015082f))
* **deps:** update module github.com/nwaples/rardecode/v2 to v2.4.8 ([#1585](https://github.com/colonel-byte/cargoship/issues/1585)) ([3e969bb](https://github.com/colonel-byte/cargoship/commit/3e969bb962f5fffa0a37c7ae7f91b65d0a28b773))
* **deps:** update openapi ([#1586](https://github.com/colonel-byte/cargoship/issues/1586)) ([c81d5c7](https://github.com/colonel-byte/cargoship/commit/c81d5c7616d7cbc45a5785ad0199d6548ba2408d))
* **deps:** update openapi to v0.32.0 ([#1573](https://github.com/colonel-byte/cargoship/issues/1573)) ([49a3698](https://github.com/colonel-byte/cargoship/commit/49a3698e58dd5e9b2b0263d5d99e9ee07e668120))
* **example:** render the upstream snapshot values ([#1561](https://github.com/colonel-byte/cargoship/issues/1561)) ([2c8ea6b](https://github.com/colonel-byte/cargoship/commit/2c8ea6bdb7ae7b66574e36c4aa61c53046b4d0c3))
* **example:** render the upstream values schemas from the generated schema ([#1579](https://github.com/colonel-byte/cargoship/issues/1579)) ([b1e7bad](https://github.com/colonel-byte/cargoship/commit/b1e7bad6db88caa9ae02e96e9a7f7df63cece298))


### CI/CD

* **renovate:** batch go-openapi weekly and hold gomod and action releases for three days ([#1587](https://github.com/colonel-byte/cargoship/issues/1587)) ([a44d07c](https://github.com/colonel-byte/cargoship/commit/a44d07c191ea3aa967dd5cdf5bfc6fa7b7a24bd9))

## [0.50.0](https://github.com/colonel-byte/cargoship/compare/v0.49.4...v0.50.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* **distrocfg:** enforce the audit and pod security settings on k3s ([#1533](https://github.com/colonel-byte/cargoship/issues/1533))
* **distrocfg:** keep the files kubeadm's API server mounts ([#1525](https://github.com/colonel-byte/cargoship/issues/1525))
* **phase:** interrupt the running command when the timeout passes ([#1497](https://github.com/colonel-byte/cargoship/issues/1497))
* **phase:** enforce the timeout on the work, not just the ticker ([#1496](https://github.com/colonel-byte/cargoship/issues/1496))
* **prepare:** deprecate the command in favour of apply ([#1449](https://github.com/colonel-byte/cargoship/issues/1449))
* **apply:** enable kernel modules, draining a node before its reboot ([#1448](https://github.com/colonel-byte/cargoship/issues/1448))
* **prepare:** remove the --hosts and --firewall flags it never acted on ([#1447](https://github.com/colonel-byte/cargoship/issues/1447))
* **phase:** leave a node alone once a step on it has failed ([#1446](https://github.com/colonel-byte/cargoship/issues/1446))

### Features

* add ability to load images on controller only ([#1386](https://github.com/colonel-byte/cargoship/issues/1386)) ([1704524](https://github.com/colonel-byte/cargoship/commit/17045243fbaa63d730aa7d7701b93d5ebc70e9d9))
* **apply:** enable kernel modules, draining a node before its reboot ([#1448](https://github.com/colonel-byte/cargoship/issues/1448)) ([35f7a23](https://github.com/colonel-byte/cargoship/commit/35f7a23b349d33486eab5960f368af188a46872b))
* **coci:** select an untitled layer of an OCI file source by digest ([#1535](https://github.com/colonel-byte/cargoship/issues/1535)) ([7edc363](https://github.com/colonel-byte/cargoship/commit/7edc363fc21fed012cf1a2c3a089f19074f599e7))
* **dev:** write a zarf.yaml that keeps a published package through a prune ([#1542](https://github.com/colonel-byte/cargoship/issues/1542)) ([a74b2c1](https://github.com/colonel-byte/cargoship/commit/a74b2c15461b5b901b8e66aa4b2157fefafc4abd))
* **distro:** add best-effort support for k0s ([#1483](https://github.com/colonel-byte/cargoship/issues/1483)) ([1bd9df1](https://github.com/colonel-byte/cargoship/commit/1bd9df1a12ef4deddfeca9adb65b0ab4ac1f32c5))
* **engineconfig:** generate k0s engine config keys ([#1482](https://github.com/colonel-byte/cargoship/issues/1482)) ([49f1631](https://github.com/colonel-byte/cargoship/commit/49f1631026487606679c76725b8f495865b6f671))
* **example:** add a k0s example generator ([#1484](https://github.com/colonel-byte/cargoship/issues/1484)) ([8d127b6](https://github.com/colonel-byte/cargoship/commit/8d127b6101e9a9bebf8c6548ca443ea7d4f36934))
* **examples:** add an rke2 testing flavor for lxc containers ([#1457](https://github.com/colonel-byte/cargoship/issues/1457)) ([a2884f9](https://github.com/colonel-byte/cargoship/commit/a2884f92f4515e0916fcfa3f23c78fbc4885d858))
* **files:** add a noarch selector for multi-platform sources ([#1493](https://github.com/colonel-byte/cargoship/issues/1493)) ([3e8a531](https://github.com/colonel-byte/cargoship/commit/3e8a5310978f0f3ba4d2d657dad879c7af5eb115))
* **kube-config:** add an opt-out for switching the current context ([#1488](https://github.com/colonel-byte/cargoship/issues/1488)) ([39f7caf](https://github.com/colonel-byte/cargoship/commit/39f7caff8704d1f85f48bffb14b7ffce178326ec))
* **phase:** cap upload rate to the fleet with --upload-limit ([#1516](https://github.com/colonel-byte/cargoship/issues/1516)) ([3e4f490](https://github.com/colonel-byte/cargoship/commit/3e4f49041166ddfc3d8f23ee942b6d1bb6e42218))
* **phase:** name the hosts a dry run would reboot for a kernel module ([#1523](https://github.com/colonel-byte/cargoship/issues/1523)) ([180c173](https://github.com/colonel-byte/cargoship/commit/180c173f383625ff660cdd1aa6decb87a61338a7))
* **phase:** wait for a restarted node to stay Ready before moving on ([#1445](https://github.com/colonel-byte/cargoship/issues/1445)) ([a957edd](https://github.com/colonel-byte/cargoship/commit/a957edd94e8316703d8aacbecb6c9a41637b5313))
* **prepare:** deprecate the command in favour of apply ([#1449](https://github.com/colonel-byte/cargoship/issues/1449)) ([62b04a5](https://github.com/colonel-byte/cargoship/commit/62b04a5c35f6f50c6c7ee01b541d52c2c8ef46d7))
* **prepare:** remove the --hosts and --firewall flags it never acted on ([#1447](https://github.com/colonel-byte/cargoship/issues/1447)) ([f86b37d](https://github.com/colonel-byte/cargoship/commit/f86b37d359370f56f47cafbf62b4bb98ad3f4a54))
* **publish:** tag a package manifest once per architecture ([#1541](https://github.com/colonel-byte/cargoship/issues/1541)) ([f9c9e35](https://github.com/colonel-byte/cargoship/commit/f9c9e35337222dffcb60fc1c1479425c1e0ac86d))


### Bug Fixes

* **deps:** update module github.com/nao1215/markdown to v1.3.2 ([#1435](https://github.com/colonel-byte/cargoship/issues/1435)) ([fd32532](https://github.com/colonel-byte/cargoship/commit/fd32532406978868729a0644ffd93d4d81794233))
* **distrocfg:** carry upstream through install, upgrade and reset ([#1467](https://github.com/colonel-byte/cargoship/issues/1467)) ([5553749](https://github.com/colonel-byte/cargoship/commit/555374912b53fb7e198cb57945287750f7f14b3d))
* **distrocfg:** enforce the audit and pod security settings on k3s ([#1533](https://github.com/colonel-byte/cargoship/issues/1533)) ([cd93659](https://github.com/colonel-byte/cargoship/commit/cd9365902e84abdf907c392e95f910aad562ebae))
* **distrocfg:** keep the files kubeadm's API server mounts ([#1525](https://github.com/colonel-byte/cargoship/issues/1525)) ([39cd1bc](https://github.com/colonel-byte/cargoship/commit/39cd1bc896471693fa2dd930776bf36853dbb144))
* **distrocfg:** quiet kubeadm's output during init and join ([#1526](https://github.com/colonel-byte/cargoship/issues/1526)) ([f591488](https://github.com/colonel-byte/cargoship/commit/f591488f8b535fd426d7f9d91b7f2cf37cd47612))
* **distrocfg:** remove config files cargoship wrote once nothing asks for them ([#1441](https://github.com/colonel-byte/cargoship/issues/1441)) ([30f71ba](https://github.com/colonel-byte/cargoship/commit/30f71ba7894f8160e42707d5705f3e52ad8fb3f2))
* **distrocfg:** restart containerd, mint join tokens and clean up reset on upstream ([#1472](https://github.com/colonel-byte/cargoship/issues/1472)) ([1299c5d](https://github.com/colonel-byte/cargoship/commit/1299c5d44c7fd31284cdcc59a10ce88ce19008ef))
* **engineconfig:** add missing rke2 apiserver-lb-policy key ([#1481](https://github.com/colonel-byte/cargoship/issues/1481)) ([d082c7e](https://github.com/colonel-byte/cargoship/commit/d082c7ee113b3abde4b4f496ab07f49fbd8ac358))
* **examples:** take the k3s release binary from the k3s-upgrade image ([#1536](https://github.com/colonel-byte/cargoship/issues/1536)) ([ed357d5](https://github.com/colonel-byte/cargoship/commit/ed357d5e2091c92700fb37d63124fe7283208d70))
* **firewall:** close firewalld ports that left the inventory ([#1450](https://github.com/colonel-byte/cargoship/issues/1450)) ([cdfaa82](https://github.com/colonel-byte/cargoship/commit/cdfaa82bd2ee50a05d28bd73781feaaa1b3c712d))
* **firewall:** remove the nftables include on reset ([#1473](https://github.com/colonel-byte/cargoship/issues/1473)) ([6764299](https://github.com/colonel-byte/cargoship/commit/6764299222fd2a683370a62542877ab5275d41ef))
* **os:** wait for a package manager that is still running ([#1504](https://github.com/colonel-byte/cargoship/issues/1504)) ([e72a70e](https://github.com/colonel-byte/cargoship/commit/e72a70ef7af1b585534d2ccc706a6a44dfb5a7e8))
* **phase:** check the boot id when a reboot drops the connection ([#1506](https://github.com/colonel-byte/cargoship/issues/1506)) ([8f7aec5](https://github.com/colonel-byte/cargoship/commit/8f7aec57710611e04b4d5d5ff778ffdf74d36932))
* **phase:** drop /etc/hosts entries for hosts no longer in the config ([#1439](https://github.com/colonel-byte/cargoship/issues/1439)) ([e5602cc](https://github.com/colonel-byte/cargoship/commit/e5602cc10a730fe3488339c76f1325cc9f219d53))
* **phase:** enforce the timeout on the work, not just the ticker ([#1496](https://github.com/colonel-byte/cargoship/issues/1496)) ([8d899c3](https://github.com/colonel-byte/cargoship/commit/8d899c3471342f4f8496f8aeac37a6f153d78eb3))
* **phase:** interrupt the running command when the timeout passes ([#1497](https://github.com/colonel-byte/cargoship/issues/1497)) ([4bf3b2a](https://github.com/colonel-byte/cargoship/commit/4bf3b2a709fa80eef1a36fa167a987c20ff5c1b0))
* **phase:** join new controllers through one already in the cluster ([#1491](https://github.com/colonel-byte/cargoship/issues/1491)) ([1257620](https://github.com/colonel-byte/cargoship/commit/1257620df16bb696788df69b63c78b1cb962d95a))
* **phase:** label nodes with kubectl on a controller, so it works through a jump host ([#1452](https://github.com/colonel-byte/cargoship/issues/1452)) ([40d52ac](https://github.com/colonel-byte/cargoship/commit/40d52ac671d2e4709637c5d814b95d2f0b15f67b))
* **phase:** leave a node alone once a step on it has failed ([#1446](https://github.com/colonel-byte/cargoship/issues/1446)) ([284e8a5](https://github.com/colonel-byte/cargoship/commit/284e8a511952232677a2253900f8d168a4dc4f53))
* **phase:** refuse a config sync that removes a policy the engine still names ([#1546](https://github.com/colonel-byte/cargoship/issues/1546)) ([f56e6a1](https://github.com/colonel-byte/cargoship/commit/f56e6a123bd8d47372ec57c6ad4dce3640db532f))
* **phase:** release the host lock when a run fails ([#1520](https://github.com/colonel-byte/cargoship/issues/1520)) ([3be94f8](https://github.com/colonel-byte/cargoship/commit/3be94f864474bf11fad8406d789e29b165089674))
* **phase:** resume nodes an interrupted run left stopped or cordoned ([#1492](https://github.com/colonel-byte/cargoship/issues/1492)) ([1a1fe66](https://github.com/colonel-byte/cargoship/commit/1a1fe6646f8976d234457795512d369cee1e170a))
* **phase:** retry failed kernel module reboots and keep the other controllers up ([#1515](https://github.com/colonel-byte/cargoship/issues/1515)) ([ba7caab](https://github.com/colonel-byte/cargoship/commit/ba7caabe211a7f8fc1440072e581739847edcb07))
* **phase:** stop waiting an hour for a stopped engine that cannot start ([#1521](https://github.com/colonel-byte/cargoship/issues/1521)) ([947acee](https://github.com/colonel-byte/cargoship/commit/947acee29164136af5efbc4a616c81d7268accdb))
* **phase:** wait for each host to come back after a kernel module reboot ([#1442](https://github.com/colonel-byte/cargoship/issues/1442)) ([83c1b05](https://github.com/colonel-byte/cargoship/commit/83c1b057985de248507e9658ff94b28304e4ff95))
* **phase:** wait for the API and recheck before a kernel module reboot ([#1522](https://github.com/colonel-byte/cargoship/issues/1522)) ([6e13ba2](https://github.com/colonel-byte/cargoship/commit/6e13ba24dc4e527682df9624485ddef108b0d13d))
* **phase:** warn when apply cannot check for removed hosts ([#1456](https://github.com/colonel-byte/cargoship/issues/1456)) ([c1eaba5](https://github.com/colonel-byte/cargoship/commit/c1eaba507bf3932f69f7fd852bf5ba7c7abb639b))
* **phase:** write new engine files before an upgraded engine starts ([#1528](https://github.com/colonel-byte/cargoship/issues/1528)) ([3198b3d](https://github.com/colonel-byte/cargoship/commit/3198b3ddceb5521bfda72f22e04d52eb69d218d2))


### Documentation

* **agents:** add a skill for showing a view in a zellij pane ([#1509](https://github.com/colonel-byte/cargoship/issues/1509)) ([dca3311](https://github.com/colonel-byte/cargoship/commit/dca3311cdfe6494c0775cf7b6e633eac6133da5e))
* **agents:** ask for readable host scripts ([#1505](https://github.com/colonel-byte/cargoship/issues/1505)) ([3285fe8](https://github.com/colonel-byte/cargoship/commit/3285fe81288c80ce71ab49fa66c48b315c2c6d30))
* **agents:** avoid cross-referencing issues outside the org ([#1471](https://github.com/colonel-byte/cargoship/issues/1471)) ([ea73428](https://github.com/colonel-byte/cargoship/commit/ea734289eb61bbaf51ee5565cec4bb9fc766f5d4))
* correct the reset distros and what prepare uploads ([#1529](https://github.com/colonel-byte/cargoship/issues/1529)) ([2ff98cf](https://github.com/colonel-byte/cargoship/commit/2ff98cf7d9f665047750d927a4ac9a809e380072))
* **lang:** point flag help at the published guide pages ([#1543](https://github.com/colonel-byte/cargoship/issues/1543)) ([b9327ce](https://github.com/colonel-byte/cargoship/commit/b9327ceb54e437d5433ff5f13f9e2eb7a2624a6c))


### Miscellaneous

* **agents:** add an /e2e-watch pane for Claude Code ([#1510](https://github.com/colonel-byte/cargoship/issues/1510)) ([08e9c8e](https://github.com/colonel-byte/cargoship/commit/08e9c8e194f26311411dae8ff7a8da41a8344550))
* **deps:** update module dario.cat/mergo to v1.1.0 ([#1461](https://github.com/colonel-byte/cargoship/issues/1461)) ([702974b](https://github.com/colonel-byte/cargoship/commit/702974b272022d1da21d34e8d27b492eb5c4d031))
* **deps:** update module github.com/bodgit/sevenzip to v1.6.7 ([#1460](https://github.com/colonel-byte/cargoship/issues/1460)) ([8015324](https://github.com/colonel-byte/cargoship/commit/80153249b2b3db3ca63d44886e90ab71d2ed3ddf))
* **deps:** update module github.com/bodgit/sevenzip to v1.6.8 ([#1545](https://github.com/colonel-byte/cargoship/issues/1545)) ([37cabcd](https://github.com/colonel-byte/cargoship/commit/37cabcd0d73ddb91fdf1f522ff1172956022c5f4))
* **deps:** update module github.com/buger/jsonparser to v1.8.0 ([#1466](https://github.com/colonel-byte/cargoship/issues/1466)) ([4bd26c7](https://github.com/colonel-byte/cargoship/commit/4bd26c76f6174dfd9737d34be533f55692de7812))
* **deps:** update module github.com/go-openapi/analysis to v1.1.0 ([#1465](https://github.com/colonel-byte/cargoship/issues/1465)) ([5c93c43](https://github.com/colonel-byte/cargoship/commit/5c93c4356bcd9aa8d99b71f320529edfe97d63ee))
* **deps:** update module github.com/go-openapi/errors to v0.23.0 ([#1437](https://github.com/colonel-byte/cargoship/issues/1437)) ([91733d0](https://github.com/colonel-byte/cargoship/commit/91733d0c7ef755db69929153587de0ec67894ffa))
* **deps:** update module github.com/go-openapi/jsonpointer to v1.0.5 ([#1470](https://github.com/colonel-byte/cargoship/issues/1470)) ([ca03a98](https://github.com/colonel-byte/cargoship/commit/ca03a98ec09db6eaeb2a4211f5f188383f42824f))
* **deps:** update module github.com/go-openapi/validate to v1.2.1 ([#1512](https://github.com/colonel-byte/cargoship/issues/1512)) ([db88f50](https://github.com/colonel-byte/cargoship/commit/db88f50359560fd3a22c7ced2b3c32a67242fa65))
* **deps:** update module github.com/huandu/xstrings to v1.7.0 ([#1455](https://github.com/colonel-byte/cargoship/issues/1455)) ([fffa9ba](https://github.com/colonel-byte/cargoship/commit/fffa9baffc9ac05e2ce952103052bc0432aa42c9))
* **deps:** update module github.com/huandu/xstrings to v1.7.2 ([#1500](https://github.com/colonel-byte/cargoship/issues/1500)) ([1f020f6](https://github.com/colonel-byte/cargoship/commit/1f020f6b9da11aad2be8e9301c7fa4a31a099292))
* **deps:** update module github.com/huandu/xstrings to v1.8.0 ([#1514](https://github.com/colonel-byte/cargoship/issues/1514)) ([771e044](https://github.com/colonel-byte/cargoship/commit/771e044252091ce190c1dedc05f1214652800ee4))
* **deps:** update module github.com/huandu/xstrings to v1.8.1 ([#1518](https://github.com/colonel-byte/cargoship/issues/1518)) ([7b1139f](https://github.com/colonel-byte/cargoship/commit/7b1139f78165acf0a64c9925c22693c55ec5606f))
* **deps:** update module github.com/nwaples/rardecode/v2 to v2.4.7 ([#1513](https://github.com/colonel-byte/cargoship/issues/1513)) ([1b938fe](https://github.com/colonel-byte/cargoship/commit/1b938fe7384d1599b5e0503716b510927183c28f))
* **deps:** update openapi ([#1474](https://github.com/colonel-byte/cargoship/issues/1474)) ([aa698b9](https://github.com/colonel-byte/cargoship/commit/aa698b926d2d19adef6e2b4b4097a9f0656130c4))
* **deps:** update openapi ([#1501](https://github.com/colonel-byte/cargoship/issues/1501)) ([97493bb](https://github.com/colonel-byte/cargoship/commit/97493bbc381ad23b516dfa91fb4aab0ec183d0b4))
* **deps:** update openapi ([#1519](https://github.com/colonel-byte/cargoship/issues/1519)) ([3939910](https://github.com/colonel-byte/cargoship/commit/39399108cda7b5f57b99451fa35e8e56f1483219))
* **deps:** update openapi ([#1531](https://github.com/colonel-byte/cargoship/issues/1531)) ([812515a](https://github.com/colonel-byte/cargoship/commit/812515aa6b59a03f467fb3f55a312e2d30edb9a0))
* **example:** re-render upstream packages with ip_forward ([#1468](https://github.com/colonel-byte/cargoship/issues/1468)) ([ef3c289](https://github.com/colonel-byte/cargoship/commit/ef3c2894932f7606f90f19102bca63e1b302a57a))
* **example:** render k0s examples ([#1485](https://github.com/colonel-byte/cargoship/issues/1485)) ([13ee05c](https://github.com/colonel-byte/cargoship/commit/13ee05cc561ef31bad899460fbecb7898bc4ea93))
* **examples:** refresh rke2 examples ([#1502](https://github.com/colonel-byte/cargoship/issues/1502)) ([9899e7b](https://github.com/colonel-byte/cargoship/commit/9899e7be57948e6015242572ca4323c481855ca9))
* **examples:** render the k3s-oci examples with the release binary ([#1537](https://github.com/colonel-byte/cargoship/issues/1537)) ([674e475](https://github.com/colonel-byte/cargoship/commit/674e475b474187c6809f7c838a19317cc45e1da2))
* **examples:** render the rke2 lxc testing package ([#1458](https://github.com/colonel-byte/cargoship/issues/1458)) ([f980c30](https://github.com/colonel-byte/cargoship/commit/f980c30fdf33ea5e80fa652a92ec4292385dcdca))

## [0.49.4](https://github.com/colonel-byte/cargoship/compare/v0.49.3...v0.49.4) (2026-12-24)


### Bug Fixes

* **assemble:** keep scratch files out of the package checksums ([#1430](https://github.com/colonel-byte/cargoship/issues/1430)) ([944f8a5](https://github.com/colonel-byte/cargoship/commit/944f8a58588a0b9b0a375f03eca3c6fef77c7692))
* **coci:** keep files with the same content when a package is pulled ([#1431](https://github.com/colonel-byte/cargoship/issues/1431)) ([5a2888f](https://github.com/colonel-byte/cargoship/commit/5a2888f71f50ef173cfda2027a3b69c4fac21be0))
* **layout:** refuse a package that is missing a file its checksums list ([#1432](https://github.com/colonel-byte/cargoship/issues/1432)) ([d7d0548](https://github.com/colonel-byte/cargoship/commit/d7d054853d6915e0482a8ec929c9470b8790ad7f))

## [0.49.3](https://github.com/colonel-byte/cargoship/compare/v0.49.2...v0.49.3) (2026-12-23)


### Bug Fixes

* **deps:** update github.com/sigstore/protobuf-specs digest to fd8255b ([#1424](https://github.com/colonel-byte/cargoship/issues/1424)) ([03e351a](https://github.com/colonel-byte/cargoship/commit/03e351af4899ed5413387fd2f4cc9da1422bbfd3))
* **release:** set the commit message for the per-version nix package ([#1426](https://github.com/colonel-byte/cargoship/issues/1426)) ([5a51f1d](https://github.com/colonel-byte/cargoship/commit/5a51f1d4b86c8a9d9355176df9efae9e481b71f9))


### Documentation

* **agents:** correct stale and conflicting agent instructions ([#1428](https://github.com/colonel-byte/cargoship/issues/1428)) ([32d3bf5](https://github.com/colonel-byte/cargoship/commit/32d3bf5c3ba8c5bacfe283d3269746c70aa7ce7b))


### CI/CD

* **renovate:** disable digest updates for go modules ([#1427](https://github.com/colonel-byte/cargoship/issues/1427)) ([3f89c22](https://github.com/colonel-byte/cargoship/commit/3f89c226d7052cff57b41421f3ccdacf85ee3e6b))

## [0.49.2](https://github.com/colonel-byte/cargoship/compare/v0.49.1...v0.49.2) (2026-12-23)


### Features

* **release:** publish a per-version nix package and stop tagging images latest ([#1422](https://github.com/colonel-byte/cargoship/issues/1422)) ([12ed93a](https://github.com/colonel-byte/cargoship/commit/12ed93a5b280d8b388ff93eca601237731fd5a1d))

## [0.49.1](https://github.com/colonel-byte/cargoship/compare/v0.49.0...v0.49.1) (2026-12-23)


### Bug Fixes

* **release:** write the nur-packages token as a bare env template ([#1421](https://github.com/colonel-byte/cargoship/issues/1421)) ([db6879c](https://github.com/colonel-byte/cargoship/commit/db6879c1f042b44287a2807900409d7fdbc5420d))


### Miscellaneous

* **deps:** update github.com/azure/go-ntlmssp digest to 7703f7d ([#1418](https://github.com/colonel-byte/cargoship/issues/1418)) ([309623f](https://github.com/colonel-byte/cargoship/commit/309623f65cb6f98639129cfac1c0b04ffb60b890))
* **deps:** update module github.com/sigstore/rekor-tiles/v2 to v2.4.12 ([#1419](https://github.com/colonel-byte/cargoship/issues/1419)) ([dfe6d0c](https://github.com/colonel-byte/cargoship/commit/dfe6d0c8be96413e15ceaefffae9a9c143c35842))

## [0.49.0](https://github.com/colonel-byte/cargoship/compare/v0.48.0...v0.49.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* **config:** rename zarf_cache to cache_dir ([#1404](https://github.com/colonel-byte/cargoship/issues/1404))

### Features

* **config:** rename zarf_cache to cache_dir ([#1404](https://github.com/colonel-byte/cargoship/issues/1404)) ([a4d7c82](https://github.com/colonel-byte/cargoship/commit/a4d7c822c8e6b407ccf04586322a278f7e6798ab))
* **phase:** refuse a multi-controller k3s apply with no shared datastore ([#1403](https://github.com/colonel-byte/cargoship/issues/1403)) ([37aa9b7](https://github.com/colonel-byte/cargoship/commit/37aa9b7e09cd2ab53c385680d3a377794e66dbfd))
* **release:** publish a nix package to nur-packages ([#1417](https://github.com/colonel-byte/cargoship/issues/1417)) ([37251e9](https://github.com/colonel-byte/cargoship/commit/37251e94fb305c5c702011945a1a068a436a9d0d))


### Bug Fixes

* **cmd:** name upstream as a reset and kube-config distro ([#1400](https://github.com/colonel-byte/cargoship/issues/1400)) ([2dd41de](https://github.com/colonel-byte/cargoship/commit/2dd41de468ab33ef048e08ed36a322cb6d006413))
* **deps:** update module github.com/nao1215/markdown to v1.3.1 ([#1413](https://github.com/colonel-byte/cargoship/issues/1413)) ([7fa2a8b](https://github.com/colonel-byte/cargoship/commit/7fa2a8bdcb7548b4942a317542fd627e306f727e))
* **schema:** stop offering winRM, which no os module can serve ([#1402](https://github.com/colonel-byte/cargoship/issues/1402)) ([7e07a1a](https://github.com/colonel-byte/cargoship/commit/7e07a1ab027c3ccf290a8ab47d4f290afaab86a6))


### Refactoring

* **cluster:** drop the controller+worker and single roles the schema rejects ([#1401](https://github.com/colonel-byte/cargoship/issues/1401)) ([39c12c8](https://github.com/colonel-byte/cargoship/commit/39c12c82d9116d9c0ab72635a7604a1111391da0))


### Documentation

* **agents:** symlink CLAUDE.md beside each nested AGENTS.md ([#1416](https://github.com/colonel-byte/cargoship/issues/1416)) ([cc2fe99](https://github.com/colonel-byte/cargoship/commit/cc2fe992a306ae0ae6e518b10a6c3b1cf42fb9a5))


### Miscellaneous

* **deps:** update golang.org/x/telemetry digest to fabedb1 ([#1408](https://github.com/colonel-byte/cargoship/issues/1408)) ([3736225](https://github.com/colonel-byte/cargoship/commit/3736225e3e9b8feba3720ad9c94a401c5454ce71))
* **deps:** update google to 6871568 ([#1407](https://github.com/colonel-byte/cargoship/issues/1407)) ([30eebe1](https://github.com/colonel-byte/cargoship/commit/30eebe1da11004117c0b962f474d7739c9cfb5b1))
* **deps:** update module github.com/go-openapi/strfmt to v0.28.2 ([#1410](https://github.com/colonel-byte/cargoship/issues/1410)) ([32ca4ae](https://github.com/colonel-byte/cargoship/commit/32ca4aeb1c8f48dcfa55bac7d85a292437bd4a1c))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.34 ([#1411](https://github.com/colonel-byte/cargoship/issues/1411)) ([cf363e4](https://github.com/colonel-byte/cargoship/commit/cf363e44399861f950ccebf4dbf0b2da510526b3))
* **deps:** update module github.com/theupdateframework/go-tuf to v0.7.2 ([#1412](https://github.com/colonel-byte/cargoship/issues/1412)) ([78501e1](https://github.com/colonel-byte/cargoship/commit/78501e101c2e9e7b4b74f88f7736e6b571c45ce9))
* **deps:** update openapi ([#1409](https://github.com/colonel-byte/cargoship/issues/1409)) ([7f91f73](https://github.com/colonel-byte/cargoship/commit/7f91f73019a492a8d586c1e5450f41059b808e1b))
* **deps:** update openapi to v0.35.1 ([#1414](https://github.com/colonel-byte/cargoship/issues/1414)) ([17380d4](https://github.com/colonel-byte/cargoship/commit/17380d48d58748e67dfacc9a1f394f0b61093608))
* **deps:** update openapi to v0.36.0 ([#1415](https://github.com/colonel-byte/cargoship/issues/1415)) ([b868b57](https://github.com/colonel-byte/cargoship/commit/b868b574cb23cbe011b36a1d495b5c492624fe86))
* **examples:** refresh k3s examples ([#1398](https://github.com/colonel-byte/cargoship/issues/1398)) ([0ae9085](https://github.com/colonel-byte/cargoship/commit/0ae9085e92283ab03d94e8fd235127f91146f59b))
* **examples:** refresh rke2 examples ([#1399](https://github.com/colonel-byte/cargoship/issues/1399)) ([5c1e404](https://github.com/colonel-byte/cargoship/commit/5c1e4043e885b97501fdce79ccef16ddf2e66b6c))

## [0.48.0](https://github.com/colonel-byte/cargoship/compare/v0.47.4...v0.48.0) (2026-12-21)


### ⚠ BREAKING CHANGES

* **packager:** extract a file from an rpm source ([#1379](https://github.com/colonel-byte/cargoship/issues/1379))
* **selinux:** load a policy module from a file, URL or OCI source ([#1378](https://github.com/colonel-byte/cargoship/issues/1378))
* **selinux:** select a policy module by host operating system ([#1377](https://github.com/colonel-byte/cargoship/issues/1377))

### Features

* **example:** load the k3s policy module per enterprise linux release ([#1380](https://github.com/colonel-byte/cargoship/issues/1380)) ([efbe5bb](https://github.com/colonel-byte/cargoship/commit/efbe5bb8c7768dd321361866e728798b75644a79))
* **packager:** extract a file from an rpm source ([#1379](https://github.com/colonel-byte/cargoship/issues/1379)) ([4ef19eb](https://github.com/colonel-byte/cargoship/commit/4ef19eb330eb65c58615137f017a95b8cf5382e3))
* **selinux:** load a policy module from a file, URL or OCI source ([#1378](https://github.com/colonel-byte/cargoship/issues/1378)) ([03b208c](https://github.com/colonel-byte/cargoship/commit/03b208c837f986f55b9a3d4acc000cba804bb51f))
* **selinux:** relabel uploaded files on enforcing hosts ([#1383](https://github.com/colonel-byte/cargoship/issues/1383)) ([e05d2cc](https://github.com/colonel-byte/cargoship/commit/e05d2cc1fab63c16c0f5de9bef3cfb87bf76e544))
* **selinux:** select a policy module by host operating system ([#1377](https://github.com/colonel-byte/cargoship/issues/1377)) ([ec59972](https://github.com/colonel-byte/cargoship/commit/ec59972594e7a59f19abe7dcb5388ed2e3831ac7))


### Bug Fixes

* **ansible:** expose cluster trust, tlsSan and six missing flags to the collection ([#1390](https://github.com/colonel-byte/cargoship/issues/1390)) ([95211e5](https://github.com/colonel-byte/cargoship/commit/95211e50f2aaaf92ba713a56cc4b8ed9d3b64cd3))
* **deps:** update module github.com/creasty/defaults to v1.11.1 ([#1361](https://github.com/colonel-byte/cargoship/issues/1361)) ([3ce39e3](https://github.com/colonel-byte/cargoship/commit/3ce39e36c23ecec63eb59eb81a032ed51d8819bc))
* **deps:** update module github.com/gabriel-vasile/mimetype to v1.4.17 ([#1365](https://github.com/colonel-byte/cargoship/issues/1365)) ([f7d6d34](https://github.com/colonel-byte/cargoship/commit/f7d6d3467ed0c28c3f5161e5c4ab9ed0235c63cd))
* **files:** apply the user, group and dirPerm a package file declares ([#1391](https://github.com/colonel-byte/cargoship/issues/1391)) ([7b3d534](https://github.com/colonel-byte/cargoship/commit/7b3d534c0646e2b43e0ab7118e0ad20ce34576f7))
* **files:** create the symlinks a file entry declares ([#1384](https://github.com/colonel-byte/cargoship/issues/1384)) ([dac33fe](https://github.com/colonel-byte/cargoship/commit/dac33fe16f28ebd3c18c873920909b57ce78ced9))


### Refactoring

* **oci:** migrate to zarf oci/v2 and oras-go v3 ([#1364](https://github.com/colonel-byte/cargoship/issues/1364)) ([e106da8](https://github.com/colonel-byte/cargoship/commit/e106da89670ab199acd7bd9e11d657b3dff048a9))


### Documentation

* **agents:** add worktree location and ansible collection sync rules ([#1388](https://github.com/colonel-byte/cargoship/issues/1388)) ([ff9c445](https://github.com/colonel-byte/cargoship/commit/ff9c44531516f9d432040109686ee2b41cbf6af7))


### Miscellaneous

* **deps:** update all-actions ([#1367](https://github.com/colonel-byte/cargoship/issues/1367)) ([a69ca6b](https://github.com/colonel-byte/cargoship/commit/a69ca6bbc87c7cdaa148df67067e7f733abf319f))
* **deps:** update all-actions ([#1395](https://github.com/colonel-byte/cargoship/issues/1395)) ([8695a7a](https://github.com/colonel-byte/cargoship/commit/8695a7a8db462edb67d95cabcbe3c22ee68d1b36))
* **deps:** update docker.io/library/debian:13-slim docker digest to 353279d ([#1369](https://github.com/colonel-byte/cargoship/issues/1369)) ([6304812](https://github.com/colonel-byte/cargoship/commit/63048120b14ceb33f22ef8b9fa9b15d266de7e47))
* **deps:** update docker.io/library/debian:13-slim docker digest to faa19aa ([#1393](https://github.com/colonel-byte/cargoship/issues/1393)) ([d1df93e](https://github.com/colonel-byte/cargoship/commit/d1df93e8a2725607c34c8dd6fba72a28e579eba2))
* **deps:** update github.com/azure/go-ntlmssp digest to ab9b51f ([#1360](https://github.com/colonel-byte/cargoship/issues/1360)) ([958beb2](https://github.com/colonel-byte/cargoship/commit/958beb223c944065d5291ba9f5d883fe0f8a5ad2))
* **deps:** update golang.org/x/telemetry digest to 530bf53 ([#1366](https://github.com/colonel-byte/cargoship/issues/1366)) ([b2b1412](https://github.com/colonel-byte/cargoship/commit/b2b1412519773b172786188b0248ce29693801bd))
* **deps:** update golangci/golangci-lint-action action to v10 ([#1370](https://github.com/colonel-byte/cargoship/issues/1370)) ([9b39bf2](https://github.com/colonel-byte/cargoship/commit/9b39bf2fddd0b8579339b341808ed7021bcf7824))
* **deps:** update module github.com/go-viper/mapstructure/v2 to v2.6.0 ([#1376](https://github.com/colonel-byte/cargoship/issues/1376)) ([8ff0cab](https://github.com/colonel-byte/cargoship/commit/8ff0cabfbe4fca96a74a1a6a61fd682aecfcf37b))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.2.0 ([#1371](https://github.com/colonel-byte/cargoship/issues/1371)) ([cdeac40](https://github.com/colonel-byte/cargoship/commit/cdeac40f8e67a78f96b38648f488d6e0330b2870))
* **deps:** update module github.com/spf13/cast to v1.11.0 ([#1394](https://github.com/colonel-byte/cargoship/issues/1394)) ([5785976](https://github.com/colonel-byte/cargoship/commit/5785976a4adf3e33e69b479dd0c19660442a8e6e))
* **deps:** update openapi ([#1387](https://github.com/colonel-byte/cargoship/issues/1387)) ([484b6b1](https://github.com/colonel-byte/cargoship/commit/484b6b1168c68d3766d93a806507f9b8bb68aa97))
* **deps:** update openapi to v0.31.0 ([#1368](https://github.com/colonel-byte/cargoship/issues/1368)) ([e00b1ea](https://github.com/colonel-byte/cargoship/commit/e00b1ea97ecd9e8d255620f9fb35f3290164596d))
* **example:** render the k3s policy modules ([#1381](https://github.com/colonel-byte/cargoship/issues/1381)) ([e971bdc](https://github.com/colonel-byte/cargoship/commit/e971bdcf8eba686a1264660a67561772d2c28f8b))


### CI/CD

* **pins:** flag and refresh upstream releases one flavor at a time ([#1389](https://github.com/colonel-byte/cargoship/issues/1389)) ([3c812b9](https://github.com/colonel-byte/cargoship/commit/3c812b976d8bb622e456266d5161ec3720914718))

## [0.47.4](https://github.com/colonel-byte/cargoship/compare/v0.47.3...v0.47.4) (2026-12-17)


### Bug Fixes

* **deps:** update golang ([#1346](https://github.com/colonel-byte/cargoship/issues/1346)) ([d20529b](https://github.com/colonel-byte/cargoship/commit/d20529bcc12b20b5a0f45f86359b0227eb7e5d9c))
* **deps:** update k8s to v0.38.0 ([#1354](https://github.com/colonel-byte/cargoship/issues/1354)) ([0f94a5b](https://github.com/colonel-byte/cargoship/commit/0f94a5b79f9644b807d68e3a42ec3ef74129a995))
* **deps:** update module github.com/zarf-dev/zarf to v1.1.1 ([#1352](https://github.com/colonel-byte/cargoship/issues/1352)) ([7e91aa1](https://github.com/colonel-byte/cargoship/commit/7e91aa18319497eaea86448cb739b6329d0d128b))
* **deps:** update sigstore ([#1345](https://github.com/colonel-byte/cargoship/issues/1345)) ([c601036](https://github.com/colonel-byte/cargoship/commit/c6010369280a13ccdb16235f9006874df36a78b2))
* **kube-config:** do not acquire host lock during kube-config ([#1359](https://github.com/colonel-byte/cargoship/issues/1359)) ([9a6facb](https://github.com/colonel-byte/cargoship/commit/9a6facbf5ea95ca448701616c70ff078d78851d2))
* **phase:** propagate file permissions when uploading binaries ([#1358](https://github.com/colonel-byte/cargoship/issues/1358)) ([c5f4121](https://github.com/colonel-byte/cargoship/commit/c5f4121baf6f894686c0a72584780b844fa23c1a))


### Miscellaneous

* **deps:** update docker.io/library/alpine:3.25 docker digest to deacde4 ([#1348](https://github.com/colonel-byte/cargoship/issues/1348)) ([a731032](https://github.com/colonel-byte/cargoship/commit/a7310320062466df09c41f46327e211df5ca987b))
* **deps:** update golang.org/x/telemetry digest to 4785975 ([#1356](https://github.com/colonel-byte/cargoship/issues/1356)) ([b165da0](https://github.com/colonel-byte/cargoship/commit/b165da0c18694d4ab67bd4014b8c7985ad4470a8))
* **deps:** update marocchino/sticky-pull-request-comment action to v4.0.2 ([#1342](https://github.com/colonel-byte/cargoship/issues/1342)) ([92a7f23](https://github.com/colonel-byte/cargoship/commit/92a7f239c9abc55de2c97fb24b634e85554dae46))
* **deps:** update module cloud.google.com/go/auth to v0.24.8 ([#1349](https://github.com/colonel-byte/cargoship/issues/1349)) ([9e6a439](https://github.com/colonel-byte/cargoship/commit/9e6a439f345ff749d4180d34b5248673ec2a65ec))
* **deps:** update module github.com/go-git/go-git/v5 to v5.19.5 ([#1350](https://github.com/colonel-byte/cargoship/issues/1350)) ([914afea](https://github.com/colonel-byte/cargoship/commit/914afeaa929c2c43bc932d3e091bee7fe4f8a47b))
* **deps:** update module github.com/grpc-ecosystem/grpc-gateway/v2 to v2.35.0 ([#1357](https://github.com/colonel-byte/cargoship/issues/1357)) ([5f4b09d](https://github.com/colonel-byte/cargoship/commit/5f4b09dc7bfde0ae381cd26f50836a41dcea9acb))
* **deps:** update module github.com/huandu/xstrings to v1.6.11 ([#1343](https://github.com/colonel-byte/cargoship/issues/1343)) ([9a1bd85](https://github.com/colonel-byte/cargoship/commit/9a1bd85cd9fbe271dddba3b0ab35a632e0968d34))
* **deps:** update module github.com/huandu/xstrings to v1.6.12 ([#1351](https://github.com/colonel-byte/cargoship/issues/1351)) ([fa23c7b](https://github.com/colonel-byte/cargoship/commit/fa23c7bb4d6082930f3b0435f4e49a87b8fb820c))
* **deps:** update module github.com/lithammer/fuzzysearch to v1.1.10 ([#1353](https://github.com/colonel-byte/cargoship/issues/1353)) ([fe11f18](https://github.com/colonel-byte/cargoship/commit/fe11f189ed772b6aacbcb5f1f8f3fb14bebc10fd))
* **deps:** update openapi ([#1344](https://github.com/colonel-byte/cargoship/issues/1344)) ([9195add](https://github.com/colonel-byte/cargoship/commit/9195addaaf845b9d198696011bdaecb2741a10d0))

## [0.47.3](https://github.com/colonel-byte/cargoship/compare/v0.47.2...v0.47.3) (2026-12-15)


### Features

* **selinux:** create and label directories listed on a file context ([#1341](https://github.com/colonel-byte/cargoship/issues/1341)) ([3040ab9](https://github.com/colonel-byte/cargoship/commit/3040ab92b6554552f7ac3db84379872c5192801c))


### Bug Fixes

* **deps:** update github.com/sigstore/protobuf-specs digest to 7b8eb99 ([#1325](https://github.com/colonel-byte/cargoship/issues/1325)) ([fadfa49](https://github.com/colonel-byte/cargoship/commit/fadfa4995c4f8f323c3077a3bb31be3aecc842a0))
* **deps:** update module github.com/klauspost/compress to v1.21.0 ([#1331](https://github.com/colonel-byte/cargoship/issues/1331)) ([39197c8](https://github.com/colonel-byte/cargoship/commit/39197c80620499eb2ff013d3ae5b34f31ec7d5e7))


### Miscellaneous

* **deps:** update all-actions ([#1334](https://github.com/colonel-byte/cargoship/issues/1334)) ([e859e89](https://github.com/colonel-byte/cargoship/commit/e859e893f290bf938d45de49374e0ffabecb9758))
* **deps:** update github.com/azure/go-ntlmssp digest to 61011d9 ([#1324](https://github.com/colonel-byte/cargoship/issues/1324)) ([94bc882](https://github.com/colonel-byte/cargoship/commit/94bc882ab4a4a792c95c2801bedcb8419359420f))
* **deps:** update golang.org/x/telemetry digest to 2dbfcac ([#1333](https://github.com/colonel-byte/cargoship/issues/1333)) ([7ff7243](https://github.com/colonel-byte/cargoship/commit/7ff7243d425f4635bd9559f83ceb6933e3f6f38a))
* **deps:** update google ([#1335](https://github.com/colonel-byte/cargoship/issues/1335)) ([4a49398](https://github.com/colonel-byte/cargoship/commit/4a493982e7fdd0d86bf31a4cc168b8ef419d84a7))
* **deps:** update module github.com/buger/jsonparser to v1.7.0 ([#1328](https://github.com/colonel-byte/cargoship/issues/1328)) ([9c38f84](https://github.com/colonel-byte/cargoship/commit/9c38f84c48317f9abde3faad6d1ea6b63542a8e9))
* **deps:** update module github.com/go-openapi/go-yaml to v0.0.6 ([#1336](https://github.com/colonel-byte/cargoship/issues/1336)) ([00a5310](https://github.com/colonel-byte/cargoship/commit/00a5310a385e10c876e33c69c889696cbd5173a2))
* **deps:** update module github.com/huandu/xstrings to v1.6.10 ([#1326](https://github.com/colonel-byte/cargoship/issues/1326)) ([83d3282](https://github.com/colonel-byte/cargoship/commit/83d3282b2ef10c592b07abec1de6a8c1c6706739))
* **deps:** update module github.com/klauspost/pgzip to v1.3.1 ([#1337](https://github.com/colonel-byte/cargoship/issues/1337)) ([d18b70c](https://github.com/colonel-byte/cargoship/commit/d18b70c62dc5bee795acab1f81b7cd82d1068d14))
* **deps:** update module github.com/zeebo/xxh3 to v1.2.1 ([#1338](https://github.com/colonel-byte/cargoship/issues/1338)) ([9e4ae76](https://github.com/colonel-byte/cargoship/commit/9e4ae76c00a1ccb5a9884ad97c9c489019f2999e))
* **deps:** update openapi ([#1329](https://github.com/colonel-byte/cargoship/issues/1329)) ([dc3fe7d](https://github.com/colonel-byte/cargoship/commit/dc3fe7d099cad0e11984f90c1aaf91d14f5339c1))
* **deps:** update renovatebot/github-action action to v48.0.3 ([#1327](https://github.com/colonel-byte/cargoship/issues/1327)) ([b8a5bd4](https://github.com/colonel-byte/cargoship/commit/b8a5bd46a5ef7d2ea01449c0f989b9703e85bd56))
* **deps:** update sigstore ([#1339](https://github.com/colonel-byte/cargoship/issues/1339)) ([237d390](https://github.com/colonel-byte/cargoship/commit/237d3909b8ca6c567220c7728c0a96882b2a62c2))
* **examples:** refresh generated examples ([#1332](https://github.com/colonel-byte/cargoship/issues/1332)) ([81c02ef](https://github.com/colonel-byte/cargoship/commit/81c02ef0071d34a308637e890fe3ac10c57e5043))

## [0.47.2](https://github.com/colonel-byte/cargoship/compare/v0.47.1...v0.47.2) (2026-12-14)


### Bug Fixes

* **deps:** update github.com/sigstore/protobuf-specs digest to 4977ba3 ([#1318](https://github.com/colonel-byte/cargoship/issues/1318)) ([adf2179](https://github.com/colonel-byte/cargoship/commit/adf2179fd10d33d11eec63dea23db51c22fd9540))
* **deps:** update module github.com/pterm/pterm to v0.12.85 ([#1320](https://github.com/colonel-byte/cargoship/issues/1320)) ([229e5bd](https://github.com/colonel-byte/cargoship/commit/229e5bdae0de7e03ef87ef271949ec1c4e470584))
* **renovate:** read the RPM pins from AlmaLinux repodata ([#1321](https://github.com/colonel-byte/cargoship/issues/1321)) ([f0d325f](https://github.com/colonel-byte/cargoship/commit/f0d325f31595067101abf6d48bcc1ecba029a7bc))


### Documentation

* **agents:** add legal and comment rules, drop generated attribution ([#1323](https://github.com/colonel-byte/cargoship/issues/1323)) ([7c37e21](https://github.com/colonel-byte/cargoship/commit/7c37e214b192addee348de169af61d20f10f9916))


### Miscellaneous

* **deps:** update golang ([#1310](https://github.com/colonel-byte/cargoship/issues/1310)) ([907564b](https://github.com/colonel-byte/cargoship/commit/907564b9ada41bf921eb61f3adf48fa34acaf92a))
* **deps:** update google ([#1307](https://github.com/colonel-byte/cargoship/issues/1307)) ([d94607f](https://github.com/colonel-byte/cargoship/commit/d94607f166ead8f7451dbba40c1c259f546a9288))
* **deps:** update marocchino/sticky-pull-request-comment action to v4 ([#1311](https://github.com/colonel-byte/cargoship/issues/1311)) ([0750fba](https://github.com/colonel-byte/cargoship/commit/0750fba134c2cbd726924d9e6d5a5310cd92a0b5))
* **deps:** update module atomicgo.dev/keyboard to v0.2.11 ([#1319](https://github.com/colonel-byte/cargoship/issues/1319)) ([7771749](https://github.com/colonel-byte/cargoship/commit/7771749b913f0d58564215a99e4aef1d37ff3de5))
* **deps:** update module github.com/docker/cli to v29.10.2+incompatible ([#1308](https://github.com/colonel-byte/cargoship/issues/1308)) ([d7a36da](https://github.com/colonel-byte/cargoship/commit/d7a36dad7b07bfd95b0f220e2e00e52c60ee1516))
* **deps:** update module github.com/go-openapi/jsonreference to v1.0.4 ([#1317](https://github.com/colonel-byte/cargoship/issues/1317)) ([50ab67d](https://github.com/colonel-byte/cargoship/commit/50ab67d4387fa998702b01ab9241b20fedb3d7c1))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.33 ([#1312](https://github.com/colonel-byte/cargoship/issues/1312)) ([85ef0e4](https://github.com/colonel-byte/cargoship/commit/85ef0e42db66b12b3fbe7cd4db1dd180430c50c1))
* **deps:** update module github.com/minio/minlz to v1.3.3 ([#1313](https://github.com/colonel-byte/cargoship/issues/1313)) ([d2db344](https://github.com/colonel-byte/cargoship/commit/d2db344837400be36f3c097b2c64a1ff6d81a4df))
* **deps:** update module github.com/olekukonko/ll to v0.1.10 ([#1314](https://github.com/colonel-byte/cargoship/issues/1314)) ([7368627](https://github.com/colonel-byte/cargoship/commit/736862776b7017451a710e93c1e9a4d96a2d61f2))
* **deps:** update module github.com/sigstore/rekor-tiles/v2 to v2.4.10 ([#1309](https://github.com/colonel-byte/cargoship/issues/1309)) ([16970c4](https://github.com/colonel-byte/cargoship/commit/16970c4c0b4b37199e23f23f72c97fb27dc1c56c))
* **deps:** update openapi ([#1322](https://github.com/colonel-byte/cargoship/issues/1322)) ([e644b31](https://github.com/colonel-byte/cargoship/commit/e644b313c04b45841d9cfdb7ea2199991afeab6f))

## [0.47.1](https://github.com/colonel-byte/cargoship/compare/v0.47.0...v0.47.1) (2026-12-10)


### Bug Fixes

* **deps:** update github.com/sigstore/protobuf-specs digest to 835da66 ([#1284](https://github.com/colonel-byte/cargoship/issues/1284)) ([d84dc67](https://github.com/colonel-byte/cargoship/commit/d84dc6777e28e21cfedc906616540bb52ac1f9fc))
* **deps:** update golang ([#1302](https://github.com/colonel-byte/cargoship/issues/1302)) ([d5521ec](https://github.com/colonel-byte/cargoship/commit/d5521ecd12f5509ebde09f72ff05332c74123528))
* **deps:** update k8s ([#1300](https://github.com/colonel-byte/cargoship/issues/1300)) ([2188030](https://github.com/colonel-byte/cargoship/commit/218803001a58e9561905685b5dacb4ae2b7e5236))
* **deps:** update module oras.land/oras-go/v2 to v2.7.1 ([#1286](https://github.com/colonel-byte/cargoship/issues/1286)) ([04d3201](https://github.com/colonel-byte/cargoship/commit/04d32012f18221cb25b854f7154caa9cb6fd76b1))
* **prepare:** apply only cargoship's sysctl file, and only when it changes ([#1306](https://github.com/colonel-byte/cargoship/issues/1306)) ([f152a08](https://github.com/colonel-byte/cargoship/commit/f152a0882142f4da3b08cfbcb61e38ad8e4e9d95))


### Miscellaneous

* **deps:** update dependency centos_stream_10/ansible-core to v2.16.20-1.el10 ([#1290](https://github.com/colonel-byte/cargoship/issues/1290)) ([14266a5](https://github.com/colonel-byte/cargoship/commit/14266a54614310c5b5ac13c42b583c546a745344))
* **deps:** update dependency centos_stream_10/ansible-core to v2.16.20-1.el10 ([#1295](https://github.com/colonel-byte/cargoship/issues/1295)) ([6f8bc84](https://github.com/colonel-byte/cargoship/commit/6f8bc845853e83598e76c24e420ab4f94bc4cc02))
* **deps:** update dependency centos_stream_10/ansible-core to v2.16.20-1.el10 ([#1303](https://github.com/colonel-byte/cargoship/issues/1303)) ([da0e1ff](https://github.com/colonel-byte/cargoship/commit/da0e1ff2cfb1729402508d7502a5fd43e6b4dade))
* **deps:** update github/codeql-action action to v4.39.6 ([#1296](https://github.com/colonel-byte/cargoship/issues/1296)) ([d1d84a8](https://github.com/colonel-byte/cargoship/commit/d1d84a84fd82ba83742f9c8e17db96bd7c632f9e))
* **deps:** update google ([#1287](https://github.com/colonel-byte/cargoship/issues/1287)) ([db9fd5a](https://github.com/colonel-byte/cargoship/commit/db9fd5a7b6e030012d07b9d188035e1c54693ed5))
* **deps:** update googleapis/release-please-action action to v5.0.1 ([#1282](https://github.com/colonel-byte/cargoship/issues/1282)) ([8f34800](https://github.com/colonel-byte/cargoship/commit/8f34800ee61a4040fc7ccd0c476c33b213e9fe1e))
* **deps:** update googleapis/release-please-action action to v5.0.2 ([#1304](https://github.com/colonel-byte/cargoship/issues/1304)) ([27d5d15](https://github.com/colonel-byte/cargoship/commit/27d5d1533b811a64741b1af4fc591b08095f3006))
* **deps:** update module github.com/docker/docker-credential-helpers to v0.9.14 ([#1297](https://github.com/colonel-byte/cargoship/issues/1297)) ([1fbe83e](https://github.com/colonel-byte/cargoship/commit/1fbe83ebaff8c4f3fcef96d4cfc4a7a72a75a94f))
* **deps:** update module github.com/huandu/xstrings to v1.6.8 ([#1285](https://github.com/colonel-byte/cargoship/issues/1285)) ([bc9b96f](https://github.com/colonel-byte/cargoship/commit/bc9b96f0a23c918b6902bd7910d1e8b488864da3))
* **deps:** update module github.com/lithammer/fuzzysearch to v1.1.9 ([#1291](https://github.com/colonel-byte/cargoship/issues/1291)) ([733c834](https://github.com/colonel-byte/cargoship/commit/733c834d5d2b8898a9333c29cc0bc2ff160f82cf))
* **deps:** update module github.com/mattn/go-runewidth to v0.0.32 ([#1292](https://github.com/colonel-byte/cargoship/issues/1292)) ([b403bfc](https://github.com/colonel-byte/cargoship/commit/b403bfca33d9a847588c0fc491d6619e9479bdff))
* **deps:** update module github.com/sassoftware/relic/v8 to v8.3.1 ([#1298](https://github.com/colonel-byte/cargoship/issues/1298)) ([f2e51bb](https://github.com/colonel-byte/cargoship/commit/f2e51bb3b004652cebe5160f93020fb5cbfd8328))
* **deps:** update module go.opentelemetry.io/proto/otlp to v1.12.0 ([#1301](https://github.com/colonel-byte/cargoship/issues/1301)) ([e9e5b90](https://github.com/colonel-byte/cargoship/commit/e9e5b90641251e4e83e788126c21dce3fda20202))
* **deps:** update module golang.org/x/net to v0.64.0 ([#1293](https://github.com/colonel-byte/cargoship/issues/1293)) ([a30dd67](https://github.com/colonel-byte/cargoship/commit/a30dd67d088b1b3a604eee626a5a47f2bc6c6008))
* **deps:** update module golang.org/x/tools to v0.54.0 ([#1305](https://github.com/colonel-byte/cargoship/issues/1305)) ([0b1cfd9](https://github.com/colonel-byte/cargoship/commit/0b1cfd9e3bc3b8aa3540a4e084ef659b07da8f9f))
* **deps:** update module google.golang.org/grpc to v1.85.1 ([#1299](https://github.com/colonel-byte/cargoship/issues/1299)) ([cbb07fd](https://github.com/colonel-byte/cargoship/commit/cbb07fd9d034ede1004454cff14dcea69253c455))


### CI/CD

* **renovate:** remove pinning version ([#1289](https://github.com/colonel-byte/cargoship/issues/1289)) ([66a1c8f](https://github.com/colonel-byte/cargoship/commit/66a1c8fd3b2a702e0e2ed8590d07d2ce698a6fcd))

## [0.47.0](https://github.com/colonel-byte/cargoship/compare/v0.46.0...v0.47.0) (2026-12-07)


### ⚠ BREAKING CHANGES

* **deps:** update module github.com/avast/retry-go/v4 to v5 ([#1277](https://github.com/colonel-byte/cargoship/issues/1277))
* **deps:** update module filippo.io/age to v1.4.0 ([#1274](https://github.com/colonel-byte/cargoship/issues/1274))
* convert dependency updates from Dependabot to Renovate ([#1246](https://github.com/colonel-byte/cargoship/issues/1246))

### Bug Fixes

* **deps:** update golang ([#1273](https://github.com/colonel-byte/cargoship/issues/1273)) ([0a9ddb1](https://github.com/colonel-byte/cargoship/commit/0a9ddb1ff5172e4c637679c04a83328a816a5d22))
* **deps:** update module filippo.io/age to v1.4.0 ([#1274](https://github.com/colonel-byte/cargoship/issues/1274)) ([7d47197](https://github.com/colonel-byte/cargoship/commit/7d47197e76107d0709b073928f5d070a105d4b27))
* **deps:** update module github.com/avast/retry-go/v4 to v5 ([#1277](https://github.com/colonel-byte/cargoship/issues/1277)) ([3fa6ff9](https://github.com/colonel-byte/cargoship/commit/3fa6ff92a5a9950321717cac9ab2755fb0f85531))
* **deps:** update module github.com/nao1215/markdown to v1.3.0 ([#1275](https://github.com/colonel-byte/cargoship/issues/1275)) ([3168e5a](https://github.com/colonel-byte/cargoship/commit/3168e5adfb1ab8fa99659bf2fa9eec8c00a2b5db))
* **deps:** update module github.com/zarf-dev/zarf to v1.1.0 ([#1276](https://github.com/colonel-byte/cargoship/issues/1276)) ([a0ace52](https://github.com/colonel-byte/cargoship/commit/a0ace527025bb26611017923b02a3734952238ee))
* **deps:** update sigstore ([#1257](https://github.com/colonel-byte/cargoship/issues/1257)) ([7f371dd](https://github.com/colonel-byte/cargoship/commit/7f371dd2ab9f2ed58998ad2515c5402f89d29d19))
* **renovate:** strip the RPM epoch from the ansible-core update signal ([#1280](https://github.com/colonel-byte/cargoship/issues/1280)) ([55af7f3](https://github.com/colonel-byte/cargoship/commit/55af7f3c50d1464426f640ad033a437deeeacf2a))


### Miscellaneous

* **deps:** update all-actions ([#1258](https://github.com/colonel-byte/cargoship/issues/1258)) ([3ba4944](https://github.com/colonel-byte/cargoship/commit/3ba4944c8ff1f62b0befa4b21c2c0c4d7fed1cd9))
* **deps:** update cgr.dev/chainguard/static:latest docker digest to 9616212 ([#1248](https://github.com/colonel-byte/cargoship/issues/1248)) ([396ec58](https://github.com/colonel-byte/cargoship/commit/396ec5894129fe2888947777152198d566febdfc))
* **deps:** update commitlint to v21.3.0 ([#1265](https://github.com/colonel-byte/cargoship/issues/1265)) ([1f6603b](https://github.com/colonel-byte/cargoship/commit/1f6603bb116bb7c483bed1d72d91e2ce7ba4bd9a))
* **deps:** update dependency centos_stream_10/ansible-core to v2.16.20-1.el10 ([#1281](https://github.com/colonel-byte/cargoship/issues/1281)) ([d4df6f1](https://github.com/colonel-byte/cargoship/commit/d4df6f1a0b4fbce5a8c8230dfae5fe8e6d10c210))
* **deps:** update ghcr.io/renovatebot/renovate docker tag to v45.20.1 ([#1266](https://github.com/colonel-byte/cargoship/issues/1266)) ([9e0ab41](https://github.com/colonel-byte/cargoship/commit/9e0ab41bd414452590c3231eb38758586ee20623))
* **deps:** update github.com/azure/go-ansiterm digest to 51075c6 ([#1249](https://github.com/colonel-byte/cargoship/issues/1249)) ([dd69c03](https://github.com/colonel-byte/cargoship/commit/dd69c0350477198f930a7257deacb282a19cd1d9))
* **deps:** update github.com/azure/go-ntlmssp digest to 10cf083 ([#1279](https://github.com/colonel-byte/cargoship/issues/1279)) ([d6fbf65](https://github.com/colonel-byte/cargoship/commit/d6fbf65e8e9ec946ff642a50a7cae0b2a94bdaec))
* **deps:** update github.com/cyberphone/json-canonicalization digest to 32a4819 ([#1250](https://github.com/colonel-byte/cargoship/issues/1250)) ([3f90eb7](https://github.com/colonel-byte/cargoship/commit/3f90eb7af1e0ef6aa6b5d8dfb38db93cf113ffbb))
* **deps:** update github.com/digitorus/pkcs7 digest to 7cfcfa4 ([#1251](https://github.com/colonel-byte/cargoship/issues/1251)) ([c001fa7](https://github.com/colonel-byte/cargoship/commit/c001fa7ea0bfa4248f6d52cf82ad77c1949e7bd8))
* **deps:** update github.com/digitorus/timestamp digest to b4b58b9 ([#1252](https://github.com/colonel-byte/cargoship/issues/1252)) ([747afe1](https://github.com/colonel-byte/cargoship/commit/747afe167b6ce6f60b778b4133916351ff11b71a))
* **deps:** update github.com/masterzen/winrm digest to da935e8 ([#1253](https://github.com/colonel-byte/cargoship/issues/1253)) ([33d3761](https://github.com/colonel-byte/cargoship/commit/33d3761ee2789fc44a5ca38c9d7c436b68a6cb51))
* **deps:** update go4.org digest to ed6929a ([#1254](https://github.com/colonel-byte/cargoship/issues/1254)) ([3d519a4](https://github.com/colonel-byte/cargoship/commit/3d519a4642917814d20cdc06cd237e46000b809d))
* **deps:** update google to 22e8acf ([#1255](https://github.com/colonel-byte/cargoship/issues/1255)) ([f26b81c](https://github.com/colonel-byte/cargoship/commit/f26b81c1654e9edede999319967b496c32ec9003))
* **deps:** update k8s ([#1256](https://github.com/colonel-byte/cargoship/issues/1256)) ([64c60d8](https://github.com/colonel-byte/cargoship/commit/64c60d82ff7cc036aeb73935df1ab35d55dbbed7))
* **deps:** update module github.com/coreos/go-oidc/v3 to v3.22.0 ([#1267](https://github.com/colonel-byte/cargoship/issues/1267)) ([8f79729](https://github.com/colonel-byte/cargoship/commit/8f79729d0e9e3d98325227e188346d9675ccf3a0))
* **deps:** update module github.com/go-git/go-git/v5 to v5.19.4 ([#1259](https://github.com/colonel-byte/cargoship/issues/1259)) ([8f05290](https://github.com/colonel-byte/cargoship/commit/8f05290313a6c465c5ad25aaf422e7af4ddecb4d))
* **deps:** update module github.com/huandu/xstrings to v1.6.7 ([#1260](https://github.com/colonel-byte/cargoship/issues/1260)) ([fa0065f](https://github.com/colonel-byte/cargoship/commit/fa0065fc9912f77454d7df8f219391d58550906f))
* **deps:** update module github.com/jedisct1/go-minisign to v0.3.1 ([#1268](https://github.com/colonel-byte/cargoship/issues/1268)) ([4782345](https://github.com/colonel-byte/cargoship/commit/47823453a27037ecc5346589f41485e96f83c9ff))
* **deps:** update module github.com/jedisct1/go-minisign to v0.3.2 ([#1278](https://github.com/colonel-byte/cargoship/issues/1278)) ([f351437](https://github.com/colonel-byte/cargoship/commit/f351437f101150d9fd790b288dca5a0a882c8744))
* **deps:** update module github.com/minio/minlz to v1.3.2 ([#1261](https://github.com/colonel-byte/cargoship/issues/1261)) ([976e6a9](https://github.com/colonel-byte/cargoship/commit/976e6a9e132a90eac452801a345e63d6291e342d))
* **deps:** update module github.com/pierrec/lz4/v4 to v4.1.35 ([#1262](https://github.com/colonel-byte/cargoship/issues/1262)) ([93cf147](https://github.com/colonel-byte/cargoship/commit/93cf1479d3541d1503b8135fe3003cfabf154cee))
* **deps:** update module github.com/pjbgf/sha1cd to v0.8.0 ([#1269](https://github.com/colonel-byte/cargoship/issues/1269)) ([029d18c](https://github.com/colonel-byte/cargoship/commit/029d18cd491d7d097bbc24d03f123399b679bca0))
* **deps:** update module github.com/sassoftware/relic/v8 to v8.3.0 ([#1270](https://github.com/colonel-byte/cargoship/issues/1270)) ([0298e9f](https://github.com/colonel-byte/cargoship/commit/0298e9f993f8001c249d0858215450967ff3dac6))
* **deps:** update module github.com/spf13/afero to v1.16.1 ([#1263](https://github.com/colonel-byte/cargoship/issues/1263)) ([c90d5d1](https://github.com/colonel-byte/cargoship/commit/c90d5d1bd6d9af12f7b0a69ba19d4e389376910a))
* **deps:** update module github.com/zeebo/xxh3 to v1.2.0 ([#1271](https://github.com/colonel-byte/cargoship/issues/1271)) ([097701b](https://github.com/colonel-byte/cargoship/commit/097701bd599f56f61afc507e4821dc20bc8947a6))
* **deps:** update openapi ([#1264](https://github.com/colonel-byte/cargoship/issues/1264)) ([c4a1100](https://github.com/colonel-byte/cargoship/commit/c4a1100ff0af8ddeb4eee57fedfb450a419793cc))
* **deps:** update opentelemetry ([#1272](https://github.com/colonel-byte/cargoship/issues/1272)) ([639b18a](https://github.com/colonel-byte/cargoship/commit/639b18ae5baa61e2644618d87c2b6933e5ed59cd))
* **examples:** refresh generated examples ([#1247](https://github.com/colonel-byte/cargoship/issues/1247)) ([fbe2378](https://github.com/colonel-byte/cargoship/commit/fbe237888e3c65c3076a4fe6356d9349d68c6a9b))


### CI/CD

* convert dependency updates from Dependabot to Renovate ([#1246](https://github.com/colonel-byte/cargoship/issues/1246)) ([edadcf7](https://github.com/colonel-byte/cargoship/commit/edadcf710c218219dba29d75be9016260ab50d3b))


### Build

* **deps:** bump actions/setup-node from 7.1.0 to 7.2.0 in the core group ([#1235](https://github.com/colonel-byte/cargoship/issues/1235)) ([c2c3ccf](https://github.com/colonel-byte/cargoship/commit/c2c3ccf66548483abb5fe733da284a10147d642a))
* **deps:** bump chainguard/static from `599c3cd` to `218b3cb` in /containers/base ([#1229](https://github.com/colonel-byte/cargoship/issues/1229)) ([28646d3](https://github.com/colonel-byte/cargoship/commit/28646d3c82529fbc515128ffc0c8d97f5411abda))
* **deps:** bump library/alpine from 3.24 to 3.25 in /containers/base ([#1233](https://github.com/colonel-byte/cargoship/issues/1233)) ([16d8aec](https://github.com/colonel-byte/cargoship/commit/16d8aec494ad558f68aa38684c26726044462070))

## [0.46.0](https://github.com/colonel-byte/cargoship/compare/v0.45.0...v0.46.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* **config:** group firewall trust under spec.config.trust and add trusted interfaces ([#1224](https://github.com/colonel-byte/cargoship/issues/1224))

### Features

* **config:** group firewall trust under spec.config.trust and add trusted interfaces ([#1224](https://github.com/colonel-byte/cargoship/issues/1224)) ([2ca762d](https://github.com/colonel-byte/cargoship/commit/2ca762d047c3f38efa5732d311ac16be556e0c45))


### CI/CD

* **renovate:** add workflow and config scoped to the ansible-core rpm pin ([#1217](https://github.com/colonel-byte/cargoship/issues/1217)) ([4cccf03](https://github.com/colonel-byte/cargoship/commit/4cccf0319440c8b59348686fb41581ca7909e95b))


### Build

* **deps:** bump github.com/go-openapi/spec from 1.0.1 to 1.0.2 in the openapi group ([#1220](https://github.com/colonel-byte/cargoship/issues/1220)) ([e3ab49f](https://github.com/colonel-byte/cargoship/commit/e3ab49f6de7bd7c086199398c96ce549e6227b83))
* **deps:** bump github.com/spf13/afero from 1.15.0 to 1.16.0 ([#1221](https://github.com/colonel-byte/cargoship/issues/1221)) ([61a899d](https://github.com/colonel-byte/cargoship/commit/61a899d05b6027f5e1887e2875f7799c87ec6435))
* **deps:** bump github.com/ulikunitz/xz from 0.5.17 to 0.5.18 ([#1222](https://github.com/colonel-byte/cargoship/issues/1222)) ([154eea4](https://github.com/colonel-byte/cargoship/commit/154eea44d0e8e4ac2cffecbc6d38a9703f57c565))
* **deps:** bump renovatebot/github-action from 48.0.0 to 48.0.1 in the core group ([#1223](https://github.com/colonel-byte/cargoship/issues/1223)) ([6660842](https://github.com/colonel-byte/cargoship/commit/6660842ce1403e3af327e4b874961ebbfa5481f1))

## [0.45.0](https://github.com/colonel-byte/cargoship/compare/v0.44.0...v0.45.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **config:** add per-node kubelet provider-id ([#1216](https://github.com/colonel-byte/cargoship/issues/1216))

### Features

* **config:** add per-node kubelet provider-id ([#1216](https://github.com/colonel-byte/cargoship/issues/1216)) ([01b510f](https://github.com/colonel-byte/cargoship/commit/01b510f184dcbadc71cab86995ae6ae2ab8b9e77))


### Miscellaneous

* **examples:** refresh generated examples ([#1215](https://github.com/colonel-byte/cargoship/issues/1215)) ([708b2a5](https://github.com/colonel-byte/cargoship/commit/708b2a5996d84ad6a705645f0cd2f0e34822d760))


### Build

* **deps:** bump chainguard/static from `54b5f14` to `599c3cd` in /containers/base ([#1198](https://github.com/colonel-byte/cargoship/issues/1198)) ([6bf5653](https://github.com/colonel-byte/cargoship/commit/6bf56533767bfe0f05c81010e4d80dc604f80d91))
* **deps:** bump cloud.google.com/go/auth from 0.24.4 to 0.24.5 in the cloud-kms group ([#1210](https://github.com/colonel-byte/cargoship/issues/1210)) ([b97f40a](https://github.com/colonel-byte/cargoship/commit/b97f40a9ddccb6acefc5163eae8759c592e25092))
* **deps:** bump github.com/docker/cli from 29.10.0+incompatible to 29.10.1+incompatible in the docker group ([#1208](https://github.com/colonel-byte/cargoship/issues/1208)) ([14c2f77](https://github.com/colonel-byte/cargoship/commit/14c2f77516f048d001b188227edfa1efe401071c))
* **deps:** bump github.com/huandu/xstrings from 1.6.4 to 1.6.6 ([#1211](https://github.com/colonel-byte/cargoship/issues/1211)) ([97e73ed](https://github.com/colonel-byte/cargoship/commit/97e73ed7aaf7eeab779e69a83ed5fe184df31078))
* **deps:** bump github.com/k0sproject/rig/v2 from 2.4.0 to 2.4.1 ([#1204](https://github.com/colonel-byte/cargoship/issues/1204)) ([dfe6f52](https://github.com/colonel-byte/cargoship/commit/dfe6f524bacb94735b5fd38dbe7da9e703150c11))
* **deps:** bump github.com/minio/minlz from 1.3.0 to 1.3.1 ([#1214](https://github.com/colonel-byte/cargoship/issues/1214)) ([64acd71](https://github.com/colonel-byte/cargoship/commit/64acd71875003108184dd3d48ca1b16747d72fc0))
* **deps:** bump github.com/sigstore/cosign/v3 from 3.1.4 to 3.1.5 in the sigstore group ([#1203](https://github.com/colonel-byte/cargoship/issues/1203)) ([8a33df1](https://github.com/colonel-byte/cargoship/commit/8a33df15a7aea51423be2c1cae062ce8f8108948))
* **deps:** bump github.com/theupdateframework/go-tuf/v2 from 2.4.2 to 2.6.0 ([#1213](https://github.com/colonel-byte/cargoship/issues/1213)) ([a482e38](https://github.com/colonel-byte/cargoship/commit/a482e38fe2e634dec3779a5799f3d8c8b622b212))
* **deps:** bump google.golang.org/api from 0.316.0 to 0.317.0 ([#1212](https://github.com/colonel-byte/cargoship/issues/1212)) ([741a952](https://github.com/colonel-byte/cargoship/commit/741a95242f89feec04adfb8be51eaeecb6538a43))
* **deps:** bump j178/prek-action from 3.1.1 to 3.1.2 in the core group ([#1209](https://github.com/colonel-byte/cargoship/issues/1209)) ([1703e5b](https://github.com/colonel-byte/cargoship/commit/1703e5b7cfcc51b944627517dba19b0450ac0dd5))
* **deps:** bump k8s.io/streaming from 0.37.2 to 0.37.3 in the k8s group ([#1200](https://github.com/colonel-byte/cargoship/issues/1200)) ([8227ab1](https://github.com/colonel-byte/cargoship/commit/8227ab192eadf100d70ad9842ce9251c045efc8f))
* **deps:** bump library/debian from `a72b443` to `8aa5a7b` in /containers/deb ([#1202](https://github.com/colonel-byte/cargoship/issues/1202)) ([4cf092d](https://github.com/colonel-byte/cargoship/commit/4cf092d5a902402e83b302ed912b22647e611290))
* **deps:** bump the core group with 5 updates ([#1205](https://github.com/colonel-byte/cargoship/issues/1205)) ([03b238d](https://github.com/colonel-byte/cargoship/commit/03b238df86413396b03c9c4b3304975b28754d1f))
* **deps:** bump the k8s group with 2 updates ([#1206](https://github.com/colonel-byte/cargoship/issues/1206)) ([d587fba](https://github.com/colonel-byte/cargoship/commit/d587fbacfe11eefdf66426700e1234f882df0aca))
* **deps:** bump the sigstore group with 2 updates ([#1207](https://github.com/colonel-byte/cargoship/issues/1207)) ([1429d29](https://github.com/colonel-byte/cargoship/commit/1429d298c8ba2582ec3811b73c50f3229f6e6bff))
* **deps:** bump the sigstore group with 5 updates ([#1201](https://github.com/colonel-byte/cargoship/issues/1201)) ([fb361ea](https://github.com/colonel-byte/cargoship/commit/fb361eab99e89b2aea1dd1905705965663ce4b72))

## [0.44.0](https://github.com/colonel-byte/cargoship/compare/v0.43.1...v0.44.0) (2026-11-24)


### ⚠ BREAKING CHANGES

* **api:** add .spec.config.trustedSources, firewall trust for a DHCP fleet ([#1196](https://github.com/colonel-byte/cargoship/issues/1196))

### Features

* **api:** add .spec.config.trustedSources, firewall trust for a DHCP fleet ([#1196](https://github.com/colonel-byte/cargoship/issues/1196)) ([39ee1dc](https://github.com/colonel-byte/cargoship/commit/39ee1dcb4fee21134522c1e90d959c46da8616fc))


### Build

* **deps:** bump chainguard/static from `8658e9e` to `54b5f14` in /containers/base ([#1192](https://github.com/colonel-byte/cargoship/issues/1192)) ([69436e6](https://github.com/colonel-byte/cargoship/commit/69436e61495733aa06e6f2f768914787d966177e))
* **deps:** bump github.com/huandu/xstrings from 1.6.3 to 1.6.4 ([#1182](https://github.com/colonel-byte/cargoship/issues/1182)) ([6e0dd67](https://github.com/colonel-byte/cargoship/commit/6e0dd67282aa2e4b3765c733c6c192f51ef2a4b1))
* **deps:** bump github.com/k0sproject/rig/v2 from 2.3.0 to 2.4.0 ([#1184](https://github.com/colonel-byte/cargoship/issues/1184)) ([b46014e](https://github.com/colonel-byte/cargoship/commit/b46014ee468b7af2c21f80f999cb0d0e75c9cfbf))
* **deps:** bump github.com/klauspost/compress from 1.20.4 to 1.20.5 ([#1187](https://github.com/colonel-byte/cargoship/issues/1187)) ([a04bbdd](https://github.com/colonel-byte/cargoship/commit/a04bbddab4c55cc5e5444bb9dfc6d78051732225))
* **deps:** bump github.com/nao1215/markdown from 1.1.2 to 1.1.3 ([#1185](https://github.com/colonel-byte/cargoship/issues/1185)) ([7f73d44](https://github.com/colonel-byte/cargoship/commit/7f73d44ed2578bddf356d6b01065a5eae602aac9))
* **deps:** bump github.com/pb33f/go-yaml from 0.1.1 to 0.2.0 ([#1188](https://github.com/colonel-byte/cargoship/issues/1188)) ([966833e](https://github.com/colonel-byte/cargoship/commit/966833e64a99fb88c8c7844b162367d884c065e1))
* **deps:** bump github.com/pierrec/lz4/v4 from 4.1.33 to 4.1.34 ([#1195](https://github.com/colonel-byte/cargoship/issues/1195)) ([3e1fc9d](https://github.com/colonel-byte/cargoship/commit/3e1fc9d07f59705948b22e8a7401170c09568278))
* **deps:** bump github.com/sigstore/rekor from 1.6.1 to 1.6.2 in the sigstore group ([#1179](https://github.com/colonel-byte/cargoship/issues/1179)) ([5e04ef6](https://github.com/colonel-byte/cargoship/commit/5e04ef6184a93cd7c5f7e6658055532498456b8c))
* **deps:** bump github.com/sigstore/rekor from 1.6.2 to 1.6.3 in the sigstore group ([#1194](https://github.com/colonel-byte/cargoship/issues/1194)) ([b53116b](https://github.com/colonel-byte/cargoship/commit/b53116bb9eec6405694569a84e109ba82b2014de))
* **deps:** bump github.com/stoewer/go-strcase from 1.3.1 to 1.4.0 ([#1190](https://github.com/colonel-byte/cargoship/issues/1190)) ([cd6b516](https://github.com/colonel-byte/cargoship/commit/cd6b5161b0af5dc0200a1d9f65b865f5653e8296))
* **deps:** bump github.com/theupdateframework/go-tuf from 0.7.0 to 0.7.1 ([#1189](https://github.com/colonel-byte/cargoship/issues/1189)) ([de5f0af](https://github.com/colonel-byte/cargoship/commit/de5f0af84c46c76ca4d4325aab81a16e12b49ae2))
* **deps:** bump go.opentelemetry.io/auto/sdk from 1.2.1 to 1.2.2 in the opentelemetry group ([#1193](https://github.com/colonel-byte/cargoship/issues/1193)) ([42cca66](https://github.com/colonel-byte/cargoship/commit/42cca666ddac47f7d5efdf84d6968c703d8bc6ef))
* **deps:** bump google.golang.org/api from 0.315.0 to 0.316.0 ([#1186](https://github.com/colonel-byte/cargoship/issues/1186)) ([18f1a35](https://github.com/colonel-byte/cargoship/commit/18f1a35831f5a28cdab3cedbe85775f2a3572657))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.17.5 to 0.17.6 ([#1178](https://github.com/colonel-byte/cargoship/issues/1178)) ([baada72](https://github.com/colonel-byte/cargoship/commit/baada725e69e54611b008a1bc02a36d45731b8f1))
* **deps:** bump the core group with 5 updates ([#1183](https://github.com/colonel-byte/cargoship/issues/1183)) ([85dde6c](https://github.com/colonel-byte/cargoship/commit/85dde6ca8df3fa0fab5d64eb544353db2cf7a8e2))
* **deps:** bump the golang group with 3 updates ([#1180](https://github.com/colonel-byte/cargoship/issues/1180)) ([1f0b052](https://github.com/colonel-byte/cargoship/commit/1f0b052ea3bb28cab7f509f673746d1ff75be45f))
* **deps:** bump the openapi group with 4 updates ([#1181](https://github.com/colonel-byte/cargoship/issues/1181)) ([fd18fac](https://github.com/colonel-byte/cargoship/commit/fd18fac69c06f83c06626c5856e1cd0ebbbef337))

## [0.43.1](https://github.com/colonel-byte/cargoship/compare/v0.43.0...v0.43.1) (2026-11-20)


### Features

* **api:** add .spec.config.tlsSan, extra names on the API server certificate ([#1168](https://github.com/colonel-byte/cargoship/issues/1168)) ([6363c81](https://github.com/colonel-byte/cargoship/commit/6363c8123f205a5a680c06652da289a0a31d64d5))
* **api:** let a chart install before the CNI, via .spec.bootstrap ([#1167](https://github.com/colonel-byte/cargoship/issues/1167)) ([251e9b2](https://github.com/colonel-byte/cargoship/commit/251e9b24c38ffe8a754a6d56df75fd9658fad179))


### Build

* **deps:** bump actions/setup-go from 7.0.0 to 7.1.0 in the core group ([#1176](https://github.com/colonel-byte/cargoship/issues/1176)) ([02960de](https://github.com/colonel-byte/cargoship/commit/02960dece9dc81ac414f22059fdaf6785d577ed0))
* **deps:** bump chainguard/static from `fc42af3` to `8658e9e` in /containers/base ([#1171](https://github.com/colonel-byte/cargoship/issues/1171)) ([9d0e08f](https://github.com/colonel-byte/cargoship/commit/9d0e08f1bc4a843dbc0c72dbcbd681337baa1526))
* **deps:** bump github.com/grpc-ecosystem/grpc-gateway/v2 from 2.33.0 to 2.34.0 ([#1174](https://github.com/colonel-byte/cargoship/issues/1174)) ([1e8239c](https://github.com/colonel-byte/cargoship/commit/1e8239c2ba5ab59f0080efb7b1f8936c82f46b8e))
* **deps:** bump github.com/minio/minlz from 1.2.4 to 1.3.0 ([#1175](https://github.com/colonel-byte/cargoship/issues/1175)) ([1152994](https://github.com/colonel-byte/cargoship/commit/115299432eebee38adb2ba5371f28f5c3b63d2b4))
* **deps:** bump github.com/sergi/go-diff from 1.4.0 to 1.4.5 ([#1177](https://github.com/colonel-byte/cargoship/issues/1177)) ([0ecd9d0](https://github.com/colonel-byte/cargoship/commit/0ecd9d0da37b4f94ead1e675dafa4da21e714105))
* **deps:** bump j178/prek-action from 3.1.0 to 3.1.1 in the core group ([#1173](https://github.com/colonel-byte/cargoship/issues/1173)) ([1553129](https://github.com/colonel-byte/cargoship/commit/155312984d9a13b2367c504f4b7b65683c98bb6f))
* **deps:** bump the openapi group with 3 updates ([#1172](https://github.com/colonel-byte/cargoship/issues/1172)) ([721da55](https://github.com/colonel-byte/cargoship/commit/721da55995235c2ff8fc50cefccd6f24e8dbc3d3))

## [0.43.0](https://github.com/colonel-byte/cargoship/compare/v0.42.5...v0.43.0) (2026-11-18)


### ⚠ BREAKING CHANGES

* **examples:** let a flavor carry several charts, and add kube-vip's Service load balancer ([#1157](https://github.com/colonel-byte/cargoship/issues/1157))
* **api:** add .spec.config.charts, deploying a packaged chart via HelmChart ([#1154](https://github.com/colonel-byte/cargoship/issues/1154))
* **api:** give package templates a .Cluster root, and a kube-vip flavor to spend it ([#1152](https://github.com/colonel-byte/cargoship/issues/1152))

### Features

* **api:** add .spec.config.charts, deploying a packaged chart via HelmChart ([#1154](https://github.com/colonel-byte/cargoship/issues/1154)) ([d8b6791](https://github.com/colonel-byte/cargoship/commit/d8b6791f9eba5d62a4dd4a69f4df24d4dff5ccbb))
* **api:** give package templates a .Cluster root, and a kube-vip flavor to spend it ([#1152](https://github.com/colonel-byte/cargoship/issues/1152)) ([284c4f9](https://github.com/colonel-byte/cargoship/commit/284c4f9469cbbf980c667fdad4fa29f02ece6c6d))
* **examples:** let a flavor carry several charts, and add kube-vip's Service load balancer ([#1157](https://github.com/colonel-byte/cargoship/issues/1157)) ([0c7b5f0](https://github.com/colonel-byte/cargoship/commit/0c7b5f0bdf78937c7beee573f341417f74250d94))


### Miscellaneous

* **examples:** re-render the hauler manifests against the published schema ([#1164](https://github.com/colonel-byte/cargoship/issues/1164)) ([af98a10](https://github.com/colonel-byte/cargoship/commit/af98a10af6890032789ed7789a3c85f609b2b743))
* **examples:** render kube-vip's Service load balancer flavor ([#1158](https://github.com/colonel-byte/cargoship/issues/1158)) ([ad68490](https://github.com/colonel-byte/cargoship/commit/ad68490d756c5ac2e97abea2849be06049cdedd7))
* **examples:** render the kube-vip control-plane VIP flavors ([#1153](https://github.com/colonel-byte/cargoship/issues/1153)) ([ad452bd](https://github.com/colonel-byte/cargoship/commit/ad452bd89c563db7a2ed5ad628c62e705c96d7ac))
* **examples:** render two k3s flavors carrying a chart from a URL and a registry ([#1155](https://github.com/colonel-byte/cargoship/issues/1155)) ([d081ddb](https://github.com/colonel-byte/cargoship/commit/d081ddb73f34a451a60bc695d6f8313f22fbc260))
* **schema:** point the hauler manifest header at hauler's published schema ([#1163](https://github.com/colonel-byte/cargoship/issues/1163)) ([d892f1b](https://github.com/colonel-byte/cargoship/commit/d892f1b8eb30ab7c0fe1a4e35aebff93cac0ebc7))

## [0.42.5](https://github.com/colonel-byte/cargoship/compare/v0.42.4...v0.42.5) (2026-11-18)


### Bug Fixes

* **coci:** pull the values files and schema layers with the package ([#1162](https://github.com/colonel-byte/cargoship/issues/1162)) ([e272c29](https://github.com/colonel-byte/cargoship/commit/e272c298d2934d5f726913525d80476aa2cc447f))
* **examples:** stop the release tarball digest evicting itself from the shasum cache ([#1140](https://github.com/colonel-byte/cargoship/issues/1140)) ([3fcb987](https://github.com/colonel-byte/cargoship/commit/3fcb9878b32feb03cc20faea79668535ace541f7))


### Miscellaneous

* **examples:** record the per-release tarball digests the cache fix can now hold ([#1151](https://github.com/colonel-byte/cargoship/issues/1151)) ([d6acb98](https://github.com/colonel-byte/cargoship/commit/d6acb982db37bd0e428bdca246e7d0cb70687cb6))


### Build

* **deps:** bump github.com/sigstore/timestamp-authority/v2 from 2.2.0 to 2.2.1 in the sigstore group ([#1160](https://github.com/colonel-byte/cargoship/issues/1160)) ([f3cc75a](https://github.com/colonel-byte/cargoship/commit/f3cc75ae4928b98234f0900b0c468c6c89521a5a))

## [0.42.4](https://github.com/colonel-byte/cargoship/compare/v0.42.3...v0.42.4) (2026-11-17)


### Bug Fixes

* **layout:** load values files into the configured temp directory ([#1150](https://github.com/colonel-byte/cargoship/issues/1150)) ([6cef8c2](https://github.com/colonel-byte/cargoship/commit/6cef8c29dbd01f2596a84f7a504a40c8a405e9a3))


### Documentation

* **agents:** require generated examples to land in a pull request of their own ([#1145](https://github.com/colonel-byte/cargoship/issues/1145)) ([7f733f4](https://github.com/colonel-byte/cargoship/commit/7f733f4cc95c95d99d10ac8186a261c96cc38e0c))


### Build

* **deps:** bump almalinux/10-base from 10.2 to 10.3 in /containers/ubi ([#1147](https://github.com/colonel-byte/cargoship/issues/1147)) ([549048f](https://github.com/colonel-byte/cargoship/commit/549048f613632c16e974412434e0d8d2586e5d09))
* **deps:** bump google.golang.org/api from 0.314.0 to 0.315.0 ([#1149](https://github.com/colonel-byte/cargoship/issues/1149)) ([fd19d15](https://github.com/colonel-byte/cargoship/commit/fd19d152153ff9ea0f26a284c91a68094e575c1b))
* **deps:** bump https://github.com/google/keep-sorted from v0.10.0 to 0.11.0 ([#1148](https://github.com/colonel-byte/cargoship/issues/1148)) ([f121415](https://github.com/colonel-byte/cargoship/commit/f121415c9e9f2b32169d72db366589ae534f83a2))

## [0.42.3](https://github.com/colonel-byte/cargoship/compare/v0.42.2...v0.42.3) (2026-11-16)


### Bug Fixes

* **mirror:** make --publish work, and let its record use the transport the push did ([#1139](https://github.com/colonel-byte/cargoship/issues/1139)) ([90a6733](https://github.com/colonel-byte/cargoship/commit/90a67330297dfe651d3f47d7068c85afd069b7df))


### Miscellaneous

* **examples:** refresh generated examples ([#1125](https://github.com/colonel-byte/cargoship/issues/1125)) ([542b060](https://github.com/colonel-byte/cargoship/commit/542b0607c0cc1fa6e1584c19fb3e5ac3945e277e))


### Build

* **deps:** bump almalinux/10-base from `f72ef25` to `4489fd6` in /containers/ubi ([#1126](https://github.com/colonel-byte/cargoship/issues/1126)) ([ce9f705](https://github.com/colonel-byte/cargoship/commit/ce9f7050a638e6b5023521b9f0bd08604eea15ac))
* **deps:** bump almalinux/10-base from 10.2 to 10.3 in /containers/ansible ([#1128](https://github.com/colonel-byte/cargoship/issues/1128)) ([dc20043](https://github.com/colonel-byte/cargoship/commit/dc2004300444a93a4d13af049a444343599e6efa))
* **deps:** bump github.com/agnivade/levenshtein from 1.2.1 to 1.2.2 ([#1136](https://github.com/colonel-byte/cargoship/issues/1136)) ([c6ccc18](https://github.com/colonel-byte/cargoship/commit/c6ccc18b877b85babf85189eb5c82d1476580e15))
* **deps:** bump github.com/davidmz/go-pageant from 1.0.2 to 1.1.0 ([#1133](https://github.com/colonel-byte/cargoship/issues/1133)) ([1d6a539](https://github.com/colonel-byte/cargoship/commit/1d6a539362cc311d7a6a88d9228ae69af97fecb5))
* **deps:** bump github.com/k0sproject/rig/v2 from 2.2.1 to 2.3.0 ([#1134](https://github.com/colonel-byte/cargoship/issues/1134)) ([ab6029c](https://github.com/colonel-byte/cargoship/commit/ab6029c41a057609e073b3a8a734684ebbc438f8))
* **deps:** bump github.com/prometheus/common from 0.73.1 to 0.74.0 ([#1135](https://github.com/colonel-byte/cargoship/issues/1135)) ([9634afc](https://github.com/colonel-byte/cargoship/commit/9634afc4a4f79693d4e683810e386c79dfeae65c))
* **deps:** bump github.com/sigstore/rekor from 1.6.0 to 1.6.1 in the sigstore group ([#1129](https://github.com/colonel-byte/cargoship/issues/1129)) ([1945a2e](https://github.com/colonel-byte/cargoship/commit/1945a2e754b42ff21e793fc372d197b2dcc5439b))
* **deps:** bump golang.org/x/crypto from 0.58.0 to 0.59.0 in the golang group ([#1130](https://github.com/colonel-byte/cargoship/issues/1130)) ([9c70bb0](https://github.com/colonel-byte/cargoship/commit/9c70bb004887f4fab52973589f4854b2c3694e1e))
* **deps:** bump google.golang.org/api from 0.311.0 to 0.314.0 ([#1137](https://github.com/colonel-byte/cargoship/issues/1137)) ([607470d](https://github.com/colonel-byte/cargoship/commit/607470d86657037672ff63055c3dd9ecfbd204ed))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.17.4 to 0.17.5 ([#1127](https://github.com/colonel-byte/cargoship/issues/1127)) ([e06be68](https://github.com/colonel-byte/cargoship/commit/e06be68331c700fb6956c0a2a79cd89958005587))
* **deps:** bump the cloud-kms group with 2 updates ([#1132](https://github.com/colonel-byte/cargoship/issues/1132)) ([e4223aa](https://github.com/colonel-byte/cargoship/commit/e4223aa6aa6cefa721d772d38385aee4fc58775e))
* **deps:** bump the docker group with 2 updates ([#1131](https://github.com/colonel-byte/cargoship/issues/1131)) ([324fd6d](https://github.com/colonel-byte/cargoship/commit/324fd6d99e6338df9d99ca3dcd657a08ab34dd37))

## [0.42.2](https://github.com/colonel-byte/cargoship/compare/v0.42.1...v0.42.2) (2026-11-14)


### Features

* **images:** present a client certificate to a registry that requires one ([#1120](https://github.com/colonel-byte/cargoship/issues/1120)) ([720baa0](https://github.com/colonel-byte/cargoship/commit/720baa0d469f75fd9605911c526b2995dd08fcd5))
* **mirror:** publish the package alongside the content it unpacks ([#1121](https://github.com/colonel-byte/cargoship/issues/1121)) ([2480963](https://github.com/colonel-byte/cargoship/commit/2480963946ffebb86d99e2775d8c708fe136add4))
* **phase:** report the phase a run is on to a sink as well as the status file ([#1123](https://github.com/colonel-byte/cargoship/issues/1123)) ([381da32](https://github.com/colonel-byte/cargoship/commit/381da32d043ef228604755885b1db1b2bc76a802))

## [0.42.1](https://github.com/colonel-byte/cargoship/compare/v0.42.0...v0.42.1) (2026-11-14)


### Features

* **zarfstate:** export the package, and read over a supplied connection ([#1118](https://github.com/colonel-byte/cargoship/issues/1118)) ([c2a1fda](https://github.com/colonel-byte/cargoship/commit/c2a1fda2e631a5d45546d0a8300f30bd5e8cc483))

## [0.42.0](https://github.com/colonel-byte/cargoship/compare/v0.41.2...v0.42.0) (2026-11-14)


### ⚠ BREAKING CHANGES

* **deps:** update to zarf v1.0.1 ([#1116](https://github.com/colonel-byte/cargoship/issues/1116))
* **api:** spell the authors metadata key correctly ([#1113](https://github.com/colonel-byte/cargoship/issues/1113))

### Features

* **create:** validate a definition when loading it, and bound its name ([#1112](https://github.com/colonel-byte/cargoship/issues/1112)) ([9a3f1e1](https://github.com/colonel-byte/cargoship/commit/9a3f1e1d45509c31741698d56c6f4b5ace29e920))
* **mirror:** make records discoverable on a registry with no catalogue ([#1117](https://github.com/colonel-byte/cargoship/issues/1117)) ([c0965f7](https://github.com/colonel-byte/cargoship/commit/c0965f7fb42e59a60c8377cf8cd1a1dd04893e2f))
* **mirror:** mirror into a zarf registry over an ssh tunnel ([#1096](https://github.com/colonel-byte/cargoship/issues/1096)) ([f147f42](https://github.com/colonel-byte/cargoship/commit/f147f4286e0450889173d20b66213678637aeee6))
* **mirror:** record what filled a registry, and list it back ([#1105](https://github.com/colonel-byte/cargoship/issues/1105)) ([540848d](https://github.com/colonel-byte/cargoship/commit/540848d1a27da9f87a62fea6f3a7fc3aecc865d7))
* **mirror:** tunnel the push through the api server ([#1111](https://github.com/colonel-byte/cargoship/issues/1111)) ([b077383](https://github.com/colonel-byte/cargoship/commit/b077383335363f05260b189d0ba9d9ffa5a7763b))


### Bug Fixes

* **api:** spell the authors metadata key correctly ([#1113](https://github.com/colonel-byte/cargoship/issues/1113)) ([7e819ff](https://github.com/colonel-byte/cargoship/commit/7e819ffe81f9c5ccda19b881d32f72fef3a3b9d7))
* **create:** remove the ingest directory even when oras left blobs in it ([#1114](https://github.com/colonel-byte/cargoship/issues/1114)) ([bc5828f](https://github.com/colonel-byte/cargoship/commit/bc5828f79a9fa3d7b42214666bea5017337dc6a2))


### Miscellaneous

* **deps:** update to zarf v1.0.1 ([#1116](https://github.com/colonel-byte/cargoship/issues/1116)) ([75999ce](https://github.com/colonel-byte/cargoship/commit/75999ce755830387ed0ccfa3abe7fece3e19f9dd))


### Build

* **deps:** bump github.com/andybalholm/brotli from 1.2.8 to 1.3.0 ([#1108](https://github.com/colonel-byte/cargoship/issues/1108)) ([47d5e71](https://github.com/colonel-byte/cargoship/commit/47d5e71c212b457a6bc7b5266ba89e3a21ea3327))
* **deps:** bump the sigstore group with 2 updates ([#1107](https://github.com/colonel-byte/cargoship/issues/1107)) ([3e1d14c](https://github.com/colonel-byte/cargoship/commit/3e1d14c8dbf68fbee85432bb21a5fbad800af11f))

## [0.41.2](https://github.com/colonel-byte/cargoship/compare/v0.41.1...v0.41.2) (2026-11-13)


### Features

* **distro:** trust a CA bundle when pulling a package ([#1103](https://github.com/colonel-byte/cargoship/issues/1103)) ([cbaa652](https://github.com/colonel-byte/cargoship/commit/cbaa652e28dcaaa308bfc16a1e4758a578b6e7cc))


### Bug Fixes

* **test:** use cargoship's own GetArch so zarf v1.0.0 compiles ([#1104](https://github.com/colonel-byte/cargoship/issues/1104)) ([650d577](https://github.com/colonel-byte/cargoship/commit/650d5779b4a5fe91749da37c9a9a661d2f26b65c))


### CI/CD

* **go:** update from 1.27.3 to 1.27.4 ([#1101](https://github.com/colonel-byte/cargoship/issues/1101)) ([6718234](https://github.com/colonel-byte/cargoship/commit/6718234a8508e2b20f5c1a4723dadb91b0dbfd64))

## [0.41.1](https://github.com/colonel-byte/cargoship/compare/v0.41.0...v0.41.1) (2026-11-12)


### Features

* **action:** export the phase manager constructor ([#1100](https://github.com/colonel-byte/cargoship/issues/1100)) ([25e1458](https://github.com/colonel-byte/cargoship/commit/25e145892885d18c6a9582ed2456a909906db1e4))


### Build

* **deps:** bump github.com/klauspost/compress from 1.20.3 to 1.20.4 ([#1099](https://github.com/colonel-byte/cargoship/issues/1099)) ([ec6daa0](https://github.com/colonel-byte/cargoship/commit/ec6daa0c749a1765f455d37e090edeb5aa18e1b1))
* **deps:** bump github.com/nao1215/markdown from 1.1.1 to 1.1.2 ([#1098](https://github.com/colonel-byte/cargoship/issues/1098)) ([78575ce](https://github.com/colonel-byte/cargoship/commit/78575ce3511158b5fea56ce950c0ed343445b97f))
* **deps:** bump library/alpine from `be26560` to `f59abe6` in /containers/base ([#1095](https://github.com/colonel-byte/cargoship/issues/1095)) ([25203af](https://github.com/colonel-byte/cargoship/commit/25203aff224c804c5e22d6e1fab113b22c22cb27))
* **deps:** bump the golang group with 2 updates ([#1093](https://github.com/colonel-byte/cargoship/issues/1093)) ([df10d08](https://github.com/colonel-byte/cargoship/commit/df10d0866917822829b685bdec6ab28ea63485e6))
* **deps:** bump the golang group with 3 updates ([#1097](https://github.com/colonel-byte/cargoship/issues/1097)) ([eaf1805](https://github.com/colonel-byte/cargoship/commit/eaf18059c510bfd97c1bb271e1993323b39419b0))

## [0.41.0](https://github.com/colonel-byte/cargoship/compare/v0.40.0...v0.41.0) (2026-11-09)


### ⚠ BREAKING CHANGES

* **cli:** make -c always concurrency and -f always the config file ([#1071](https://github.com/colonel-byte/cargoship/issues/1071))

### Features

* **ansible:** declare a profile in the group_vars that selects it ([#1063](https://github.com/colonel-byte/cargoship/issues/1063)) ([72b215f](https://github.com/colonel-byte/cargoship/commit/72b215f1b7692bc1e32aa89d9ab4efb3d5136d0f))
* **ansible:** publish a schema for the host variables cargoship reads ([#1077](https://github.com/colonel-byte/cargoship/issues/1077)) ([1da7c36](https://github.com/colonel-byte/cargoship/commit/1da7c36a2b6ec7c9a19b851c86ae6b0fd3e852ec))
* **ansible:** set the cluster block's keys one variable at a time ([#1062](https://github.com/colonel-byte/cargoship/issues/1062)) ([7130373](https://github.com/colonel-byte/cargoship/commit/7130373221689658e3182434e2a42417da1bbb9d))
* **ansible:** validate the cargoship_cluster keys before the module runs ([#1061](https://github.com/colonel-byte/cargoship/issues/1061)) ([cc3cf15](https://github.com/colonel-byte/cargoship/commit/cc3cf15953f2da883700834743f8b2991e463663))
* **cli:** give cargoship a documented exit-code contract ([#1072](https://github.com/colonel-byte/cargoship/issues/1072)) ([0b8635c](https://github.com/colonel-byte/cargoship/commit/0b8635c92c72977cd18ea72fdfbff72157fb35e5))
* **cli:** make config, version, and command groups discoverable from --help ([#1075](https://github.com/colonel-byte/cargoship/issues/1075)) ([6a9198d](https://github.com/colonel-byte/cargoship/commit/6a9198dda87f50e58669242b995077006f88ece2))
* **cluster:** let a profile inherit another instead of restating it ([#1064](https://github.com/colonel-byte/cargoship/issues/1064)) ([a74718b](https://github.com/colonel-byte/cargoship/commit/a74718b2c7bd152f79cf4dd227d63b9256bb79cf))


### Bug Fixes

* **ansible:** stop the role sending parameters the action does not take ([#1060](https://github.com/colonel-byte/cargoship/issues/1060)) ([47624d5](https://github.com/colonel-byte/cargoship/commit/47624d5860dfee5e9bbc5ed73f54e699d52e8827))
* **cli:** decide on color from the terminal, NO_COLOR, and the flag ([#1067](https://github.com/colonel-byte/cargoship/issues/1067)) ([3de29b0](https://github.com/colonel-byte/cargoship/commit/3de29b0298bd098637f38865540f1ba76af0da84))
* **cli:** make -c always concurrency and -f always the config file ([#1071](https://github.com/colonel-byte/cargoship/issues/1071)) ([fa29b05](https://github.com/colonel-byte/cargoship/commit/fa29b05091df7076d27732caa9f8d22080c2b6df))
* **config:** reject a config key the schema does not define ([#1068](https://github.com/colonel-byte/cargoship/issues/1068)) ([fe8e09f](https://github.com/colonel-byte/cargoship/commit/fe8e09fa27cd41483d9f301a5af860c788a2bc07))
* **phase:** report progress and stop discarding rig's log output ([#1073](https://github.com/colonel-byte/cargoship/issues/1073)) ([5ea5082](https://github.com/colonel-byte/cargoship/commit/5ea5082a8f5e464f5453edaccc0140f6cac5a6c3))
* **phase:** stop retrying rejected SSH credentials for the full timeout ([#1070](https://github.com/colonel-byte/cargoship/issues/1070)) ([65479c5](https://github.com/colonel-byte/cargoship/commit/65479c5926ce8f1947a73ffb2c80a4e678f12221))
* **verify:** register the architecture, cache, and tmpdir flags it reads ([#1069](https://github.com/colonel-byte/cargoship/issues/1069)) ([a37f7e9](https://github.com/colonel-byte/cargoship/commit/a37f7e911d3bea2d20a67b4186db3257c1ccf4e5))


### Documentation

* **ansible:** add a playbook that links a staged binary into the collection ([#1065](https://github.com/colonel-byte/cargoship/issues/1065)) ([d4ba6c4](https://github.com/colonel-byte/cargoship/commit/d4ba6c4b1b51df80a411f7456006cdbb55e3497b))
* **cli:** cap flag help at 125 characters and render the flag groups ([#1074](https://github.com/colonel-byte/cargoship/issues/1074)) ([cc1998b](https://github.com/colonel-byte/cargoship/commit/cc1998b9b0446d38bf13d054e100f7c66d94f712))


### Build

* **deps:** bump github.com/andybalholm/brotli from 1.2.7 to 1.2.8 ([#1090](https://github.com/colonel-byte/cargoship/issues/1090)) ([61f1fdd](https://github.com/colonel-byte/cargoship/commit/61f1fdd479cf195f4eedfad0b4dc8cbdc3eba175))
* **deps:** bump github.com/docker/cli from 29.9.2+incompatible to 29.9.3+incompatible in the docker group ([#1085](https://github.com/colonel-byte/cargoship/issues/1085)) ([1f6b917](https://github.com/colonel-byte/cargoship/commit/1f6b917c4f4c1eb4865ef686b1934a68cf601933))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.8 to 4.1.9 ([#1092](https://github.com/colonel-byte/cargoship/issues/1092)) ([c0f224a](https://github.com/colonel-byte/cargoship/commit/c0f224aef078a1a06b96a6bd222ed2757527dfd9))
* **deps:** bump github.com/minio/minlz from 1.2.3 to 1.2.4 ([#1091](https://github.com/colonel-byte/cargoship/issues/1091)) ([63b41e7](https://github.com/colonel-byte/cargoship/commit/63b41e7fab24bf0e0990b18ad00f138a4c112d42))
* **deps:** bump github.com/nwaples/rardecode/v2 from 2.4.5 to 2.4.6 ([#1088](https://github.com/colonel-byte/cargoship/issues/1088)) ([6947993](https://github.com/colonel-byte/cargoship/commit/6947993a4bdb5ffcf398c23d15941e009e6a1f56))
* **deps:** bump github.com/sigstore/sigstore from 1.11.2 to 1.11.3 in the sigstore group ([#1083](https://github.com/colonel-byte/cargoship/issues/1083)) ([2b940c4](https://github.com/colonel-byte/cargoship/commit/2b940c44a3231a1456ecc7c510f266d9a537bf45))
* **deps:** bump golang.org/x/sync from 0.24.0 to 0.25.0 in the golang group ([#1084](https://github.com/colonel-byte/cargoship/issues/1084)) ([f42a54d](https://github.com/colonel-byte/cargoship/commit/f42a54d2b5b2be507cb844d378b64ed0bc56048c))
* **deps:** bump google.golang.org/api from 0.310.0 to 0.311.0 ([#1089](https://github.com/colonel-byte/cargoship/issues/1089)) ([98d92aa](https://github.com/colonel-byte/cargoship/commit/98d92aab06774ee8f3d9df0a10552e5b37b10695))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.17.3 to 0.17.4 ([#1081](https://github.com/colonel-byte/cargoship/issues/1081)) ([03dd270](https://github.com/colonel-byte/cargoship/commit/03dd2700d0c689c35a035246445386503e620e3b))
* **deps:** bump library/debian from `f6b08b0` to `a72b443` in /containers/deb ([#1082](https://github.com/colonel-byte/cargoship/issues/1082)) ([01973c9](https://github.com/colonel-byte/cargoship/commit/01973c937d3793fff7304d78de1ecb73f6284169))
* **deps:** bump the cloud-kms group with 2 updates ([#1086](https://github.com/colonel-byte/cargoship/issues/1086)) ([7f7d003](https://github.com/colonel-byte/cargoship/commit/7f7d003ad4d40baea6724d2e53e23dacec7c6ca9))
* **deps:** bump the core group with 5 updates ([#1087](https://github.com/colonel-byte/cargoship/issues/1087)) ([90eab3a](https://github.com/colonel-byte/cargoship/commit/90eab3a993693a939577bd175cfb173b0cf0b0c9))
* resolve the collection's own import path for Python language servers ([#1059](https://github.com/colonel-byte/cargoship/issues/1059)) ([9162a10](https://github.com/colonel-byte/cargoship/commit/9162a10de4809181bd7d882f0b3d38a60e264b7a))

## [0.40.0](https://github.com/colonel-byte/cargoship/compare/v0.39.0...v0.40.0) (2026-11-08)


### ⚠ BREAKING CHANGES

* **sha256sum:** compute the digest of a file in an oci:// artifact ([#1046](https://github.com/colonel-byte/cargoship/issues/1046))
* **assemble:** let a file source name an oci:// reference ([#1045](https://github.com/colonel-byte/cargoship/issues/1045))

### Features

* **assemble:** let a file source name an oci:// reference ([#1045](https://github.com/colonel-byte/cargoship/issues/1045)) ([54aabb6](https://github.com/colonel-byte/cargoship/commit/54aabb67deee7767716adba57b3b314cf7c827f5))
* **assemble:** record and pin the digest an oci:// file source resolved to ([#1051](https://github.com/colonel-byte/cargoship/issues/1051)) ([bb27376](https://github.com/colonel-byte/cargoship/commit/bb27376e6e3c2330a8b716f383d3b0deee766ae4))
* **coci:** take a file out of a single-layer container image ([#1050](https://github.com/colonel-byte/cargoship/issues/1050)) ([696a97b](https://github.com/colonel-byte/cargoship/commit/696a97b376a44d491acc199be161c4a370161b00))
* **create:** read several content stores as one ([#1057](https://github.com/colonel-byte/cargoship/issues/1057)) ([02f48c3](https://github.com/colonel-byte/cargoship/commit/02f48c3e7cb35f721762793c153e82309cebf0a0))
* **examples:** render a k3s flavor whose binary comes from the k3s image ([#1052](https://github.com/colonel-byte/cargoship/issues/1052)) ([925643e](https://github.com/colonel-byte/cargoship/commit/925643e875bf052c3b4df0fb07d008780df4acad))
* **render:** share one definition generator between mage and a dev render subcommand ([#1054](https://github.com/colonel-byte/cargoship/issues/1054)) ([95f82cb](https://github.com/colonel-byte/cargoship/commit/95f82cba5e77efc06c2a9a30be9fecba6c573af9))
* **sha256sum:** compute the digest of a file in an oci:// artifact ([#1046](https://github.com/colonel-byte/cargoship/issues/1046)) ([b009975](https://github.com/colonel-byte/cargoship/commit/b0099758ea3b8a2321430e05a066a19e180bc32b))


### Bug Fixes

* **assemble:** stage an extractPath that collides with its target name ([#1043](https://github.com/colonel-byte/cargoship/issues/1043)) ([e9c363c](https://github.com/colonel-byte/cargoship/commit/e9c363c0549eabb1175d1b31e7bf7006823af835))
* **contentstore:** match an oci:// file source against the bare ref a store records ([#1055](https://github.com/colonel-byte/cargoship/issues/1055)) ([62794b9](https://github.com/colonel-byte/cargoship/commit/62794b95e368b698cac2d2700a50d261fcbce421))
* **haulerstore:** resolve a multi-platform file artifact per architecture ([#1044](https://github.com/colonel-byte/cargoship/issues/1044)) ([06056d0](https://github.com/colonel-byte/cargoship/commit/06056d01bc55bc21a09c94aa43fda763688eb393))
* **images:** stop a partly-covering content store from dropping architectures ([#1056](https://github.com/colonel-byte/cargoship/issues/1056)) ([4150d6c](https://github.com/colonel-byte/cargoship/commit/4150d6c011be1ad642662302c32beb137b458bef))


### Documentation

* **commands:** regenerate the command reference for pflag v1.1.0 ([#1042](https://github.com/colonel-byte/cargoship/issues/1042)) ([23070bc](https://github.com/colonel-byte/cargoship/commit/23070bc4b679ded7a4c0bf7810c79ff65a1ead5b))


### Miscellaneous

* **deps:** update rancher distro pins to v1.37.2, v1.36.6, v1.35.10 ([#1040](https://github.com/colonel-byte/cargoship/issues/1040)) ([4c2b9a9](https://github.com/colonel-byte/cargoship/commit/4c2b9a93b50b18b5e83385c5ef0d4479f5385ebd))
* **examples:** add the rendered k3s-oci examples ([#1053](https://github.com/colonel-byte/cargoship/issues/1053)) ([ce3fe1d](https://github.com/colonel-byte/cargoship/commit/ce3fe1d9d640d28af1480d180cdce04e93680c1a))


### Build

* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore from 1.23.3 to 1.24.0 in the cloud-kms group ([#1035](https://github.com/colonel-byte/cargoship/issues/1035)) ([55b5ab3](https://github.com/colonel-byte/cargoship/commit/55b5ab3c8e52c37d53ec52f940f19fb595d13930))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.7 to 4.1.8 ([#1038](https://github.com/colonel-byte/cargoship/issues/1038)) ([6befcaa](https://github.com/colonel-byte/cargoship/commit/6befcaadc445aa8401cacb373313907065b1efac))
* **deps:** bump github.com/spf13/pflag from 1.0.10 to 1.1.0 ([#1037](https://github.com/colonel-byte/cargoship/issues/1037)) ([b79856c](https://github.com/colonel-byte/cargoship/commit/b79856c74ea3934e9f6f038aa79095d451b83646))
* **deps:** bump the core group with 3 updates ([#1036](https://github.com/colonel-byte/cargoship/issues/1036)) ([0197fda](https://github.com/colonel-byte/cargoship/commit/0197fda71bc81f7928d1b67ab04f59657753ad82))

## [0.39.0](https://github.com/colonel-byte/cargoship/compare/v0.38.0...v0.39.0) (2026-11-06)


### ⚠ BREAKING CHANGES

* **cmd:** add mirror to publish a package's contents to a registry ([#1026](https://github.com/colonel-byte/cargoship/issues/1026))
* **cmd:** add dev apply to build and apply a definition in one step ([#1022](https://github.com/colonel-byte/cargoship/issues/1022))
* **cmd:** add clean-cache under a new dev group, drop vault-encrypt ([#1021](https://github.com/colonel-byte/cargoship/issues/1021))
* **pkg:** allow creation from a zarf package ([#1015](https://github.com/colonel-byte/cargoship/issues/1015))

### Features

* **api:** reject a registry rewrite referencing an uncaptured group ([#1029](https://github.com/colonel-byte/cargoship/issues/1029)) ([2642b90](https://github.com/colonel-byte/cargoship/commit/2642b90b1352453ec8c1df5ce65e2e5badafe9cb))
* **assemble:** cache the archives an extractPath file is extracted from ([#1020](https://github.com/colonel-byte/cargoship/issues/1020)) ([c8ed947](https://github.com/colonel-byte/cargoship/commit/c8ed947c96aa534fac5f17c6f4b91377fb3f4208))
* **cmd:** add clean-cache under a new dev group, drop vault-encrypt ([#1021](https://github.com/colonel-byte/cargoship/issues/1021)) ([5b9f634](https://github.com/colonel-byte/cargoship/commit/5b9f6343079a5dbf7303c7ba4d9e2f332c73c150))
* **cmd:** add dev apply to build and apply a definition in one step ([#1022](https://github.com/colonel-byte/cargoship/issues/1022)) ([1aa26b9](https://github.com/colonel-byte/cargoship/commit/1aa26b9bbc1db887e4daba403d38bf1515a912b0))
* **cmd:** add mirror to publish a package's contents to a registry ([#1026](https://github.com/colonel-byte/cargoship/issues/1026)) ([dcba187](https://github.com/colonel-byte/cargoship/commit/dcba187c5f67144bdd3597467eaf6874501cc745))
* **distro:** mirror a package's files to a registry alongside its images ([#1025](https://github.com/colonel-byte/cargoship/issues/1025)) ([42c421a](https://github.com/colonel-byte/cargoship/commit/42c421a798ab8db9b13371f640ffd75bde7ed4e5))
* **examples:** declare hauler images under a registry annotation ([#1030](https://github.com/colonel-byte/cargoship/issues/1030)) ([1687ae6](https://github.com/colonel-byte/cargoship/commit/1687ae635cda4043768b7ed470640acc302cbc02))
* **examples:** generate zarf package definitions beside a distro.yaml ([#1016](https://github.com/colonel-byte/cargoship/issues/1016)) ([53bb7ac](https://github.com/colonel-byte/cargoship/commit/53bb7ac701daaaf36645cdfc9254f14085e249d0))
* **examples:** render the generated zarf package definitions ([#1017](https://github.com/colonel-byte/cargoship/issues/1017)) ([c20288d](https://github.com/colonel-byte/cargoship/commit/c20288dc7cdc7d4525e2ba938718485419a21571))
* **images:** push a package's images to a registry, host swapped ([#1024](https://github.com/colonel-byte/cargoship/issues/1024)) ([c4b78f3](https://github.com/colonel-byte/cargoship/commit/c4b78f34acd076fa8b437c2384d103d62025e4ba))
* **pkg:** allow creation from a zarf package ([#1015](https://github.com/colonel-byte/cargoship/issues/1015)) ([f9d6921](https://github.com/colonel-byte/cargoship/commit/f9d6921b3bd132eb0a7e963207ffff748b36ad5a))


### Miscellaneous

* **examples:** render the hauler manifests with the registry annotation ([#1031](https://github.com/colonel-byte/cargoship/issues/1031)) ([57fcadd](https://github.com/colonel-byte/cargoship/commit/57fcadd80702a6674ed50af495edd6e675d7e585))


### Build

* **deps:** bump go.yaml.in/yaml/v2 from 2.4.4 to 2.4.5 ([#1028](https://github.com/colonel-byte/cargoship/issues/1028)) ([46b6d42](https://github.com/colonel-byte/cargoship/commit/46b6d4206e2fb167ba3341aef47df8d961f70861))

## [0.38.0](https://github.com/colonel-byte/cargoship/compare/v0.37.0...v0.38.0) (2026-11-03)


### ⚠ BREAKING CHANGES

* **cmd:** add --hauler-store and document the workflow ([#981](https://github.com/colonel-byte/cargoship/issues/981))
* **images:** fail an unresolvable image instead of silently dropping it ([#985](https://github.com/colonel-byte/cargoship/issues/985))

### Features

* **assemble:** resolve images and files from a content store ([#980](https://github.com/colonel-byte/cargoship/issues/980)) ([f8c43d0](https://github.com/colonel-byte/cargoship/commit/f8c43d011a385aa9f00a5e58a805406c68e5704b))
* **cmd:** add --hauler-store and document the workflow ([#981](https://github.com/colonel-byte/cargoship/issues/981)) ([fb1e5c2](https://github.com/colonel-byte/cargoship/commit/fb1e5c25c218dd6704434698ebc5034686cab5dd))
* **examples:** generate hauler manifests beside a distro.yaml ([#1001](https://github.com/colonel-byte/cargoship/issues/1001)) ([f6909a3](https://github.com/colonel-byte/cargoship/commit/f6909a37b2151ad3949be374169ce07a25c621de))
* **examples:** render the generated hauler manifests ([#1002](https://github.com/colonel-byte/cargoship/issues/1002)) ([e95fb0a](https://github.com/colonel-byte/cargoship/commit/e95fb0a65b01a8748e706fa8a5bf5731918a3186))
* **haulerstore:** read a hauler store directory or archive ([#978](https://github.com/colonel-byte/cargoship/issues/978)) ([ab0b6d4](https://github.com/colonel-byte/cargoship/commit/ab0b6d40e2168c289236a5cec46cdb69620a7aa7))
* **images:** add a local ImageSource seam to PullOptions ([#979](https://github.com/colonel-byte/cargoship/issues/979)) ([713883c](https://github.com/colonel-byte/cargoship/commit/713883c65b672ef6cd1ca7f49657ea599b7e7b3f))
* **magefiles:** add dev:checkTables for markdown table padding ([#1003](https://github.com/colonel-byte/cargoship/issues/1003)) ([3b89fb8](https://github.com/colonel-byte/cargoship/commit/3b89fb8fd0448330ad6bf0ea4703426b56cc4e7a))
* **magefiles:** expose pod security admission exemptions as package values ([#1008](https://github.com/colonel-byte/cargoship/issues/1008)) ([3fdbe11](https://github.com/colonel-byte/cargoship/commit/3fdbe11c81382fcb68e35c77490d9f0e19041c5e))


### Bug Fixes

* **images:** fail an unresolvable image instead of silently dropping it ([#985](https://github.com/colonel-byte/cargoship/issues/985)) ([dabe59e](https://github.com/colonel-byte/cargoship/commit/dabe59ea78aa2ab56d0c18a3d2997d63bd42218c))
* **phase:** keep the tag in an image tarball's name and sweep orphans ([#967](https://github.com/colonel-byte/cargoship/issues/967)) ([26c3977](https://github.com/colonel-byte/cargoship/commit/26c397771b7614f20256f507793bd30374d2031a))


### Documentation

* correct stale references across docs/, README, AGENTS files and comments ([#1004](https://github.com/colonel-byte/cargoship/issues/1004)) ([1c52456](https://github.com/colonel-byte/cargoship/commit/1c52456ecda1ab9146f8a4607cc348f15012cda1))


### Miscellaneous

* **examples:** refresh generated examples ([#986](https://github.com/colonel-byte/cargoship/issues/986)) ([657222e](https://github.com/colonel-byte/cargoship/commit/657222ecd83a89834b9915ea38492b26d9bc9348))
* **examples:** regenerate packages with the pod security exemption values ([#1009](https://github.com/colonel-byte/cargoship/issues/1009)) ([bb10bbf](https://github.com/colonel-byte/cargoship/commit/bb10bbffd34e6dc2b3adb5e8107211a91a7f1fcc))


### Build

* **deps:** bump chainguard/static from `9e2306b` to `fc42af3` in /containers/base ([#964](https://github.com/colonel-byte/cargoship/issues/964)) ([606d543](https://github.com/colonel-byte/cargoship/commit/606d543527470c358ed0b7574045fabc89bbdc27))
* **deps:** bump github.com/fxamacker/cbor/v2 from 2.9.6 to 2.10.0 ([#996](https://github.com/colonel-byte/cargoship/issues/996)) ([1d7235f](https://github.com/colonel-byte/cargoship/commit/1d7235f8c7b60d6ddf7de455887f6ea75fe1a2cd))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.6 to 4.1.7 ([#1006](https://github.com/colonel-byte/cargoship/issues/1006)) ([5ba87bf](https://github.com/colonel-byte/cargoship/commit/5ba87bfe6e1378d2978dd75c733751ac2f9a6e3a))
* **deps:** bump github.com/goccy/go-json from 0.11.2 to 0.12.0 ([#995](https://github.com/colonel-byte/cargoship/issues/995)) ([c688ac9](https://github.com/colonel-byte/cargoship/commit/c688ac99ad00503decf736a410128d1611645596))
* **deps:** bump github.com/grpc-ecosystem/grpc-gateway/v2 from 2.32.0 to 2.33.0 ([#971](https://github.com/colonel-byte/cargoship/issues/971)) ([77f1f1c](https://github.com/colonel-byte/cargoship/commit/77f1f1cd20375b6eab6863ce8b45e1fd007776f2))
* **deps:** bump github.com/klauspost/cpuid/v2 from 2.4.1 to 2.4.2 ([#1007](https://github.com/colonel-byte/cargoship/issues/1007)) ([d9ba555](https://github.com/colonel-byte/cargoship/commit/d9ba555b7c8bdf98c050cb75d1cac08f9d75308e))
* **deps:** bump github.com/prometheus/common from 0.72.1 to 0.73.0 ([#972](https://github.com/colonel-byte/cargoship/issues/972)) ([4067e8a](https://github.com/colonel-byte/cargoship/commit/4067e8aa1aa895841ea11dc069e464a55bc8cf25))
* **deps:** bump github.com/prometheus/common from 0.73.0 to 0.73.1 ([#993](https://github.com/colonel-byte/cargoship/issues/993)) ([440a52a](https://github.com/colonel-byte/cargoship/commit/440a52a0d4cd7161b684320838f94b607953d8ed))
* **deps:** bump github.com/sigstore/rekor-tiles/v2 from 2.3.0 to 2.4.0 in the sigstore group ([#969](https://github.com/colonel-byte/cargoship/issues/969)) ([9a7394d](https://github.com/colonel-byte/cargoship/commit/9a7394d61ab556af41fb159748c9a7c58cfe200d))
* **deps:** bump github.com/sigstore/sigstore-go from 1.3.0 to 1.4.0 in the sigstore group ([#989](https://github.com/colonel-byte/cargoship/issues/989)) ([abc4a82](https://github.com/colonel-byte/cargoship/commit/abc4a823766716b0dc9e662a8307a1af833e6b71))
* **deps:** bump github.com/zarf-dev/zarf from 0.88.0 to 0.89.0 ([#997](https://github.com/colonel-byte/cargoship/issues/997)) ([121f0a9](https://github.com/colonel-byte/cargoship/commit/121f0a958c1e524726723f35aa1767c9ce93acfb))
* **deps:** bump go.yaml.in/yaml/v3 from 3.0.5 to 3.0.6 ([#998](https://github.com/colonel-byte/cargoship/issues/998)) ([6bc64eb](https://github.com/colonel-byte/cargoship/commit/6bc64eb620e35447b237df41a54862ddb6559c21))
* **deps:** bump golang.org/x/net from 0.61.0 to 0.62.0 in the golang group ([#990](https://github.com/colonel-byte/cargoship/issues/990)) ([a6b064e](https://github.com/colonel-byte/cargoship/commit/a6b064effc9a0b91fcacfba61cae894c8e89c1be))
* **deps:** bump google.golang.org/api from 0.308.0 to 0.309.0 ([#965](https://github.com/colonel-byte/cargoship/issues/965)) ([b3dad34](https://github.com/colonel-byte/cargoship/commit/b3dad348b26e5642a4cfc480e0f8e106cf61ccc1))
* **deps:** bump google.golang.org/api from 0.309.0 to 0.310.0 ([#991](https://github.com/colonel-byte/cargoship/issues/991)) ([021fa2f](https://github.com/colonel-byte/cargoship/commit/021fa2f49e0d0afbc22c6476f7337efc0f8beadc))
* **deps:** bump google.golang.org/grpc from 1.84.0 to 1.85.0 ([#970](https://github.com/colonel-byte/cargoship/issues/970)) ([eb08cc2](https://github.com/colonel-byte/cargoship/commit/eb08cc28e2ca777f4ab413fd0e5735df9eae7ae8))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.17.2 to 0.17.3 ([#968](https://github.com/colonel-byte/cargoship/issues/968)) ([4716414](https://github.com/colonel-byte/cargoship/commit/4716414ca0b968ac68d7ccb2963e6b3949a2ba22))
* **deps:** bump library/debian from `62bd423` to `f6b08b0` in /containers/deb ([#987](https://github.com/colonel-byte/cargoship/issues/987)) ([8799d37](https://github.com/colonel-byte/cargoship/commit/8799d377f23182e049fa5173ac8a6838e31885cd))
* **deps:** bump the cloud-kms group with 3 updates ([#994](https://github.com/colonel-byte/cargoship/issues/994)) ([9b652b3](https://github.com/colonel-byte/cargoship/commit/9b652b3ec7eb1256590fb1e968e597a87d95f12e))
* **deps:** bump the k8s group with 2 updates ([#988](https://github.com/colonel-byte/cargoship/issues/988)) ([e868d1d](https://github.com/colonel-byte/cargoship/commit/e868d1d9a79da6a90afbabfafe1e1505c6a2e110))
* **deps:** bump the openapi group with 2 updates ([#992](https://github.com/colonel-byte/cargoship/issues/992)) ([6ed0b42](https://github.com/colonel-byte/cargoship/commit/6ed0b42deaf54c90551b8195903b738d26034210))
* **deps:** bump the sigstore group with 2 updates ([#1005](https://github.com/colonel-byte/cargoship/issues/1005)) ([2c1a0e0](https://github.com/colonel-byte/cargoship/commit/2c1a0e018755305525dd5709b07b1ee055748861))

## [0.37.0](https://github.com/colonel-byte/cargoship/compare/v0.36.0...v0.37.0) (2026-10-27)


### ⚠ BREAKING CHANGES

* remove the OpenTofu provider now that it lives in its own repository ([#953](https://github.com/colonel-byte/cargoship/issues/953))

### Features

* **examples:** commit release image manifests and verify them against upstream ([#955](https://github.com/colonel-byte/cargoship/issues/955)) ([9e7f295](https://github.com/colonel-byte/cargoship/commit/9e7f2950b5d050e01970d02b8ae7eb14a96e0bfd))
* **examples:** expose the vSphere charts' vCenter, scheduling and CA settings ([#956](https://github.com/colonel-byte/cargoship/issues/956)) ([2d282ea](https://github.com/colonel-byte/cargoship/commit/2d282ea673dce885e0349e15047c0fb13a5d625c))


### Bug Fixes

* **ci:** stage publish-example packages off the runner's /tmp ([#952](https://github.com/colonel-byte/cargoship/issues/952)) ([43c72ba](https://github.com/colonel-byte/cargoship/commit/43c72bad25ac2138bc816c21b6cad11238e138e9))
* **microvm:** check for a live fleet before sizing it against free memory ([#959](https://github.com/colonel-byte/cargoship/issues/959)) ([c840897](https://github.com/colonel-byte/cargoship/commit/c8408971f18503cc4fc47dba3548d53385f1e97c))
* **phase:** leave a sibling install phase's engine files alone ([#960](https://github.com/colonel-byte/cargoship/issues/960)) ([59cb289](https://github.com/colonel-byte/cargoship/commit/59cb289adb578e4604043405e3f18e27b636f0ec))
* **phase:** unmount under an engine path before removing it ([#961](https://github.com/colonel-byte/cargoship/issues/961)) ([c23db44](https://github.com/colonel-byte/cargoship/commit/c23db44416d4c602f1c890f3ff7afa4d349dffc2))


### Refactoring

* remove the OpenTofu provider now that it lives in its own repository ([#953](https://github.com/colonel-byte/cargoship/issues/953)) ([049b617](https://github.com/colonel-byte/cargoship/commit/049b617c40247b0595d85d3ec7b9f7e71b0c7ed9))


### Miscellaneous

* **deps:** update fast-uri to 3.1.9 ([#954](https://github.com/colonel-byte/cargoship/issues/954)) ([8003ab9](https://github.com/colonel-byte/cargoship/commit/8003ab9f85be57e9bb7d8c5c813e9d9b4a10a721))
* **examples:** regenerate the vSphere examples for the new values surface ([#957](https://github.com/colonel-byte/cargoship/issues/957)) ([3a997aa](https://github.com/colonel-byte/cargoship/commit/3a997aa4704aa63a8815f0a79bb194b259ba2bbc))


### Build

* **deps:** bump almalinux/10-base from `ed618ca` to `f72ef25` in /containers/ansible ([#949](https://github.com/colonel-byte/cargoship/issues/949)) ([f93b70e](https://github.com/colonel-byte/cargoship/commit/f93b70efb9436728c03c2dcf065eaeed53e4c529))
* **deps:** bump almalinux/10-base from `ed618ca` to `f72ef25` in /containers/ubi ([#948](https://github.com/colonel-byte/cargoship/issues/948)) ([4971bbc](https://github.com/colonel-byte/cargoship/commit/4971bbc7645fb96aa256359bff41774292ea03d2))

## [0.36.0](https://github.com/colonel-byte/cargoship/compare/v0.35.0...v0.36.0) (2026-10-27)


### ⚠ BREAKING CHANGES

* drop mdbook golang docs ([#914](https://github.com/colonel-byte/cargoship/issues/914))

### Features

* **api:** read a chart manifest wrapper carrying enabled, images, and values ([#944](https://github.com/colonel-byte/cargoship/issues/944)) ([ad0f036](https://github.com/colonel-byte/cargoship/commit/ad0f03631705f8599dcb11ecbc15afe1d6f57c17))
* **examples:** declare each chart's images under the chart that needs them ([#946](https://github.com/colonel-byte/cargoship/issues/946)) ([2cd97f8](https://github.com/colonel-byte/cargoship/commit/2cd97f81005b2a2afb87767a73ccb1ef41e29f96))
* **phase:** keep a disabled chart's images out of the upload ([#945](https://github.com/colonel-byte/cargoship/issues/945)) ([9960e00](https://github.com/colonel-byte/cargoship/commit/9960e002ecdd8d35049161b1d5c4032530f629cb))


### Bug Fixes

* **phase:** promote the staged engine binary in the phase that stages it ([#935](https://github.com/colonel-byte/cargoship/issues/935)) ([e38835c](https://github.com/colonel-byte/cargoship/commit/e38835cb2c57a21ae6d338172c3f83944ba284d0))


### Refactoring

* **coci:** import zarf's src/pkg/oci instead of defenseunicorns/pkg/oci ([#897](https://github.com/colonel-byte/cargoship/issues/897)) ([cb6e117](https://github.com/colonel-byte/cargoship/commit/cb6e11791b02f6f0db6a3de1acf6ee2509e13998))
* **microvm:** export the fleet harness as test/microvm ([#920](https://github.com/colonel-byte/cargoship/issues/920)) ([742dd77](https://github.com/colonel-byte/cargoship/commit/742dd7794884b29c13e1267dafdde088fb071b74))
* **provider:** export the two symbols the OpenTofu provider needs across a module boundary ([#913](https://github.com/colonel-byte/cargoship/issues/913)) ([d72b98e](https://github.com/colonel-byte/cargoship/commit/d72b98e1d47a521287142da8a50bc5d58107140f))


### Documentation

* drop mdbook golang docs ([#914](https://github.com/colonel-byte/cargoship/issues/914)) ([b525b38](https://github.com/colonel-byte/cargoship/commit/b525b3805c44489248ae24891a0fceb998204e76))
* remove hooks comment ([#911](https://github.com/colonel-byte/cargoship/issues/911)) ([eecb084](https://github.com/colonel-byte/cargoship/commit/eecb084a4da9563c572a4804e00bf842df02cba2))


### Miscellaneous

* **examples:** refresh generated examples ([#915](https://github.com/colonel-byte/cargoship/issues/915)) ([37d1634](https://github.com/colonel-byte/cargoship/commit/37d163430caef844340186d8187f3bcf481af6bf))


### CI/CD

* **image:** drop registry1 and pin the base image straight from cgr.dev ([#933](https://github.com/colonel-byte/cargoship/issues/933)) ([0ab83a4](https://github.com/colonel-byte/cargoship/commit/0ab83a44b501dbebe5157cb1b4e4e4fb933fcfae))


### Build

* **deps:** bump github.com/andybalholm/brotli from 1.2.6 to 1.2.7 ([#936](https://github.com/colonel-byte/cargoship/issues/936)) ([c09e093](https://github.com/colonel-byte/cargoship/commit/c09e093f7f4b1cd793ad523019bd18f02f4b0f8a))
* **deps:** bump github.com/docker/cli from 29.9.1+incompatible to 29.9.2+incompatible in the docker group ([#903](https://github.com/colonel-byte/cargoship/issues/903)) ([f4fe458](https://github.com/colonel-byte/cargoship/commit/f4fe458abbdbf6d85af3d244edf73e5de1b82f81))
* **deps:** bump github.com/docker/docker-credential-helpers from 0.9.10 to 0.9.12 in the docker group ([#926](https://github.com/colonel-byte/cargoship/issues/926)) ([fb49ebc](https://github.com/colonel-byte/cargoship/commit/fb49ebc74f0fd00c9e87dd756dc91df9396f361f))
* **deps:** bump github.com/go-openapi/strfmt from 0.27.3 to 0.27.4 in the openapi group ([#898](https://github.com/colonel-byte/cargoship/issues/898)) ([6cf315a](https://github.com/colonel-byte/cargoship/commit/6cf315aa0deb0007d87eae033d1bf7324c76badc))
* **deps:** bump github.com/go-openapi/validate from 1.0.0 to 1.0.1 in the openapi group ([#928](https://github.com/colonel-byte/cargoship/issues/928)) ([31240db](https://github.com/colonel-byte/cargoship/commit/31240dbf33004f639b177b38b7b29a95ea513816))
* **deps:** bump github.com/google/certificate-transparency-go from 1.3.3 to 1.4.0 ([#905](https://github.com/colonel-byte/cargoship/issues/905)) ([669ef4c](https://github.com/colonel-byte/cargoship/commit/669ef4c11463c92b712cf47566a51797c5fa2279))
* **deps:** bump github.com/huandu/xstrings from 1.6.2 to 1.6.3 ([#906](https://github.com/colonel-byte/cargoship/issues/906)) ([fedcf2b](https://github.com/colonel-byte/cargoship/commit/fedcf2b7c7bd1d629aff32984ca9b5c1af5f2eb5))
* **deps:** bump github.com/klauspost/pgzip from 1.2.7 to 1.3.0 ([#894](https://github.com/colonel-byte/cargoship/issues/894)) ([1f3f7e3](https://github.com/colonel-byte/cargoship/commit/1f3f7e393a06f9646c1c1f664933a386fe8d1959))
* **deps:** bump github.com/minio/minlz from 1.2.2 to 1.2.3 ([#900](https://github.com/colonel-byte/cargoship/issues/900)) ([89738f9](https://github.com/colonel-byte/cargoship/commit/89738f9ed7dac6b33e9dc0c44ed5e1a9f4a47292))
* **deps:** bump github.com/shopspring/decimal from 1.5.0 to 1.6.0 ([#895](https://github.com/colonel-byte/cargoship/issues/895)) ([99e974b](https://github.com/colonel-byte/cargoship/commit/99e974b3b54912eb28c4e77b75bbb914fa302dac))
* **deps:** bump github.com/sigstore/timestamp-authority/v2 from 2.1.4 to 2.1.5 in the sigstore group ([#902](https://github.com/colonel-byte/cargoship/issues/902)) ([888b887](https://github.com/colonel-byte/cargoship/commit/888b8870ef22cc16fca706c6372e0f18a33da659))
* **deps:** bump google.golang.org/api from 0.304.0 to 0.305.0 ([#899](https://github.com/colonel-byte/cargoship/issues/899)) ([e448fb5](https://github.com/colonel-byte/cargoship/commit/e448fb51416f63df97f75adbd8a9e848114bbc9e))
* **deps:** bump google.golang.org/api from 0.305.0 to 0.308.0 ([#929](https://github.com/colonel-byte/cargoship/issues/929)) ([c216bd3](https://github.com/colonel-byte/cargoship/commit/c216bd3393836592aca9004c620b32c36953e2ad))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.17.1 to 0.17.2 ([#924](https://github.com/colonel-byte/cargoship/issues/924)) ([c021ebb](https://github.com/colonel-byte/cargoship/commit/c021ebbd402c618337742cfcf5da59b145fed419))
* **deps:** bump j178/prek-action from 3.0.1 to 3.0.2 in the core group ([#901](https://github.com/colonel-byte/cargoship/issues/901)) ([970de60](https://github.com/colonel-byte/cargoship/commit/970de606a7724855e68edc3cae7d42407560a5cc))
* **deps:** bump j178/prek-action from 3.0.2 to 3.1.0 in the core group ([#907](https://github.com/colonel-byte/cargoship/issues/907)) ([0a2dbf3](https://github.com/colonel-byte/cargoship/commit/0a2dbf3a889ae095b08ac0f03b98599ee4e8789d))
* **deps:** bump library/alpine from `294b683` to `be26560` in /containers/base ([#921](https://github.com/colonel-byte/cargoship/issues/921)) ([f44d214](https://github.com/colonel-byte/cargoship/commit/f44d21473d71e869201b67be7ffa91d2036764a1))
* **deps:** bump library/debian from `a29215f` to `62bd423` in /containers/deb ([#923](https://github.com/colonel-byte/cargoship/issues/923)) ([5c6ce07](https://github.com/colonel-byte/cargoship/commit/5c6ce0747a277b5268503db717f7445efd2f8173))
* **deps:** bump oras.land/oras-go/v2 from 2.6.4 to 2.7.0 ([#930](https://github.com/colonel-byte/cargoship/issues/930)) ([7c8d680](https://github.com/colonel-byte/cargoship/commit/7c8d6803b34c91dbe8f69d85c6a140fae26bd9ea))
* **deps:** bump the cloud-kms group across 1 directory with 2 updates ([#932](https://github.com/colonel-byte/cargoship/issues/932)) ([e12c6bc](https://github.com/colonel-byte/cargoship/commit/e12c6bc541eb2e809fc24d9d53085cb96732633a))
* **deps:** bump the core group with 4 updates ([#931](https://github.com/colonel-byte/cargoship/issues/931)) ([2185d3a](https://github.com/colonel-byte/cargoship/commit/2185d3acbc17923751f89ef8f8afeb528047b558))
* **deps:** bump the sigstore group with 3 updates ([#925](https://github.com/colonel-byte/cargoship/issues/925)) ([46f5926](https://github.com/colonel-byte/cargoship/commit/46f59260b345e2cd46c239772e1144358d4a0ff2))

## [0.35.0](https://github.com/colonel-byte/cargoship/compare/v0.34.0...v0.35.0) (2026-10-21)


### ⚠ BREAKING CHANGES

* **phase:** trim the Manager surface nothing uses ([#892](https://github.com/colonel-byte/cargoship/issues/892))
* **api:** drop unreferenced methods and the two SetPath cul-de-sacs ([#889](https://github.com/colonel-byte/cargoship/issues/889))
* **pkg:** drop dead symbols across phase, coci, lint and utils ([#888](https://github.com/colonel-byte/cargoship/issues/888))
* **phase:** remove the NoWait and Force globals nothing read ([#886](https://github.com/colonel-byte/cargoship/issues/886))
* **cmd:** remove the --fapolicyd flag and config key nothing read ([#885](https://github.com/colonel-byte/cargoship/issues/885))
* **release:** assemble the provider artifact with oras-go ([#645](https://github.com/colonel-byte/cargoship/issues/645))
* **tofu:** converge a cluster through the cargoship_cluster resource ([#618](https://github.com/colonel-byte/cargoship/issues/618))

### Features

* **docs:** generate a provider reference from the tofu schemas ([#644](https://github.com/colonel-byte/cargoship/issues/644)) ([a7da3dd](https://github.com/colonel-byte/cargoship/commit/a7da3dd3847bcd318bf4df34495f403aa2c32fbb))
* **package:** import an OCI Image Layout as a native package ([#876](https://github.com/colonel-byte/cargoship/issues/876)) ([c5b99d3](https://github.com/colonel-byte/cargoship/commit/c5b99d32b4cd5c888a73bba2684bb35ddeb96ce1))
* **phase:** write fapolicyd allow rules for a package's executables ([#875](https://github.com/colonel-byte/cargoship/issues/875)) ([935faf6](https://github.com/colonel-byte/cargoship/commit/935faf645ffa0c8d07399f650d93de9bd895fbd4))
* **tofu:** converge a cluster through the cargoship_cluster resource ([#618](https://github.com/colonel-byte/cargoship/issues/618)) ([60f7ae1](https://github.com/colonel-byte/cargoship/commit/60f7ae1a30499bfc412ba23b9f61becf615a964b))
* **tofu:** define profiles and per-host overrides in the configuration ([#622](https://github.com/colonel-byte/cargoship/issues/622)) ([cd058b4](https://github.com/colonel-byte/cargoship/commit/cd058b48b9f7ee35f4982d24751a794c50c929d3))
* **tofu:** override package values and route phase logs to tofu ([#643](https://github.com/colonel-byte/cargoship/issues/643)) ([e922ae2](https://github.com/colonel-byte/cargoship/commit/e922ae248310b362b70b349e82e572eb25b01b24))
* **tofu:** remove a single host from a cluster ([#646](https://github.com/colonel-byte/cargoship/issues/646)) ([364af84](https://github.com/colonel-byte/cargoship/commit/364af842b921920375fc7b5b8a1f5fa2d4fcc230))


### Bug Fixes

* **cmd:** remove the --fapolicyd flag and config key nothing read ([#885](https://github.com/colonel-byte/cargoship/issues/885)) ([dc0ea26](https://github.com/colonel-byte/cargoship/commit/dc0ea261f8780c933a9b4abc165caacf22418fdb))
* **config:** drop the config sections nothing reads ([#879](https://github.com/colonel-byte/cargoship/issues/879)) ([54143c4](https://github.com/colonel-byte/cargoship/commit/54143c4557e5eb570db67cab28dcca48e0856ca2))
* **distro:** release the etcd membership before deleting an upstream controller ([#864](https://github.com/colonel-byte/cargoship/issues/864)) ([82f6ef6](https://github.com/colonel-byte/cargoship/commit/82f6ef6cf47438a477dc0cebab32d7610e6fbf28))
* **phase:** drain a node by the name the cluster calls it ([#868](https://github.com/colonel-byte/cargoship/issues/868)) ([8bb9c8c](https://github.com/colonel-byte/cargoship/commit/8bb9c8c1473a75a22b26d47674acd56e87f510ba))
* **phase:** prune the upload manifest when a stale upload is removed ([#863](https://github.com/colonel-byte/cargoship/issues/863)) ([079af70](https://github.com/colonel-byte/cargoship/commit/079af70183c059a32f2b8bb861f16dd0f809f0f6))
* **phase:** remove the NoWait and Force globals nothing read ([#886](https://github.com/colonel-byte/cargoship/issues/886)) ([d97e7e6](https://github.com/colonel-byte/cargoship/commit/d97e7e670a00be8b50b5f464c4a98d16bdc3846d))


### Refactoring

* **action:** report what a constructor cannot build, and name the read-only run ([#617](https://github.com/colonel-byte/cargoship/issues/617)) ([7cbd141](https://github.com/colonel-byte/cargoship/commit/7cbd141f790ada49f4085e8fa43fdeb8695cfe3a))
* **api:** drop unreferenced methods and the two SetPath cul-de-sacs ([#889](https://github.com/colonel-byte/cargoship/issues/889)) ([08afc79](https://github.com/colonel-byte/cargoship/commit/08afc79f950aac6629a715dcaa7c0791ee4c50b7))
* **cmd:** drop unreachable logging plumbing and two inert flags ([#887](https://github.com/colonel-byte/cargoship/issues/887)) ([a0139a8](https://github.com/colonel-byte/cargoship/commit/a0139a8f624042fd6542abd93c7dec647f0e3a20))
* drop four unused helpers from cmd and pkg/utils ([#883](https://github.com/colonel-byte/cargoship/issues/883)) ([6bc7f33](https://github.com/colonel-byte/cargoship/commit/6bc7f33e0108fd9353556b27fbfc7d04fff7e13c))
* **internal:** drop the unused split package ([#884](https://github.com/colonel-byte/cargoship/issues/884)) ([a1d7ef9](https://github.com/colonel-byte/cargoship/commit/a1d7ef92890352e33ec7793f89dee8beb17275f2))
* **node:** drop the status helpers nothing calls ([#882](https://github.com/colonel-byte/cargoship/issues/882)) ([15170f2](https://github.com/colonel-byte/cargoship/commit/15170f29f28b1580eca73a4ec5d092e5dc60a866))
* **phase:** share the node restart steps four phases each carried ([#890](https://github.com/colonel-byte/cargoship/issues/890)) ([5c6a535](https://github.com/colonel-byte/cargoship/commit/5c6a53549572195646cdf88bc9a010ddf17c43d2))
* **phase:** trim the Manager surface nothing uses ([#892](https://github.com/colonel-byte/cargoship/issues/892)) ([921daa1](https://github.com/colonel-byte/cargoship/commit/921daa1a436834c41b1cb53edfb10b0ca425addd))
* **pkg:** drop dead symbols across phase, coci, lint and utils ([#888](https://github.com/colonel-byte/cargoship/issues/888)) ([36f48af](https://github.com/colonel-byte/cargoship/commit/36f48af7b88f3c27529fe11c0f4f888d0e9d7d1f))
* **pkg:** drop two constructors nothing calls ([#881](https://github.com/colonel-byte/cargoship/issues/881)) ([9d03ced](https://github.com/colonel-byte/cargoship/commit/9d03ced2305e6068c53651927ace2af1a47ed19a))
* **release:** assemble the provider artifact with oras-go ([#645](https://github.com/colonel-byte/cargoship/issues/645)) ([2270546](https://github.com/colonel-byte/cargoship/commit/227054656360371bc8df38a64e80893aa4189ac3))


### Documentation

* **config:** name every setting in the sample config ([#878](https://github.com/colonel-byte/cargoship/issues/878)) ([3a1ef1e](https://github.com/colonel-byte/cargoship/commit/3a1ef1e9f836f8dffcca2d395dc7c79c1c14aef9))
* **example:** add a terragrunt layout and guide for the provider ([#621](https://github.com/colonel-byte/cargoship/issues/621)) ([f0ff407](https://github.com/colonel-byte/cargoship/commit/f0ff407719e08aa53f4679d8b253dd3c94fe700c))
* stop advertising cloud KMS key references on sign ([#877](https://github.com/colonel-byte/cargoship/issues/877)) ([ab5c211](https://github.com/colonel-byte/cargoship/commit/ab5c21164d80ab4bdfafa3300e947e99449f10bf))


### CI/CD

* **go:** update from 1.27.2 to 1.27.3 ([#893](https://github.com/colonel-byte/cargoship/issues/893)) ([f1698f7](https://github.com/colonel-byte/cargoship/commit/f1698f788f3b1674d96145a6b78bd2acaaace576))


### Build

* **deps:** bump github.com/gabriel-vasile/mimetype from 1.4.15 to 1.4.16 ([#874](https://github.com/colonel-byte/cargoship/issues/874)) ([122b4e2](https://github.com/colonel-byte/cargoship/commit/122b4e2d922f4b93999d3f1ccfe4bcf535743143))
* **deps:** bump github.com/zarf-dev/zarf from 0.87.0 to 0.88.0 ([#872](https://github.com/colonel-byte/cargoship/issues/872)) ([237c3d8](https://github.com/colonel-byte/cargoship/commit/237c3d8f0d717f7a2124d4feaee33d44e66f0b42))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.17.0 to 0.17.1 ([#869](https://github.com/colonel-byte/cargoship/issues/869)) ([f7d2ea5](https://github.com/colonel-byte/cargoship/commit/f7d2ea557c785b6f36384bdf4b4681e1f51cc432))
* **deps:** bump https://github.com/golangci/golangci-lint from v2.14.0 to 2.15.0 ([#870](https://github.com/colonel-byte/cargoship/issues/870)) ([466581a](https://github.com/colonel-byte/cargoship/commit/466581ae73277e5d35d911f59241163215ff7afe))
* **deps:** bump oras.land/oras-go/v2 from 2.6.3 to 2.6.4 ([#871](https://github.com/colonel-byte/cargoship/issues/871)) ([dc1c159](https://github.com/colonel-byte/cargoship/commit/dc1c159ae41dcf6b0ac2a45768c327bce87c5336))

## [0.34.0](https://github.com/colonel-byte/cargoship/compare/v0.33.0...v0.34.0) (2026-10-18)


### ⚠ BREAKING CHANGES

* **deps:** cut the binary from 100 MiB to 39 MiB, and drop keyless signing ([#847](https://github.com/colonel-byte/cargoship/issues/847))
* **ansible:** remove the zarf collection, now released from its own repository ([#823](https://github.com/colonel-byte/cargoship/issues/823))

### Features

* **distro:** add selector.when to make a file's upload conditional on a value ([#834](https://github.com/colonel-byte/cargoship/issues/834)) ([a4d14f5](https://github.com/colonel-byte/cargoship/commit/a4d14f5b220f8765d26e6df8cf15da3a8f9554a5))
* **distro:** bring the container runtime up for an upstream apply ([#841](https://github.com/colonel-byte/cargoship/issues/841)) ([7f8a965](https://github.com/colonel-byte/cargoship/commit/7f8a965f2372c0993173439f78327a34e440ba97))
* **phase:** warn when hosts run fapolicyd and the package carries no rules ([#843](https://github.com/colonel-byte/cargoship/issues/843)) ([d249e82](https://github.com/colonel-byte/cargoship/commit/d249e822cf1068385a2720821199867fe1d9a529))


### Bug Fixes

* **cli:** report a missing distro instead of panicking on a nil action ([#838](https://github.com/colonel-byte/cargoship/issues/838)) ([d410145](https://github.com/colonel-byte/cargoship/commit/d41014509a23e6c22eb2e777da50e18e61bfc092))
* **distro:** let an upstream reset run over a host whose packages never installed ([#845](https://github.com/colonel-byte/cargoship/issues/845)) ([f367807](https://github.com/colonel-byte/cargoship/commit/f3678071b0e30c4251f89d02dc417631a1ae3138))
* **phase:** keep a targeted reset to the hosts it was given ([#840](https://github.com/colonel-byte/cargoship/issues/840)) ([99871a5](https://github.com/colonel-byte/cargoship/commit/99871a5eb0044900e17446f440b45c66e5c5d04a))
* **phase:** stop leaving an rpm-selected executable under its staging name ([#833](https://github.com/colonel-byte/cargoship/issues/833)) ([fdfeb06](https://github.com/colonel-byte/cargoship/commit/fdfeb06e009a660bd1d3d232e75a1a56f65f7712))


### Refactoring

* **deps:** cut the binary from 100 MiB to 39 MiB, and drop keyless signing ([#847](https://github.com/colonel-byte/cargoship/issues/847)) ([a0be5d3](https://github.com/colonel-byte/cargoship/commit/a0be5d3ffa80fb0da48e8deb63f405ebe47f93f2))


### Documentation

* **microvm:** fix the prepare and apply examples to pass a package ([#835](https://github.com/colonel-byte/cargoship/issues/835)) ([3208764](https://github.com/colonel-byte/cargoship/commit/32087647efc8323a67143f28355187b55ef25e99))


### Miscellaneous

* **ansible:** remove the zarf collection, now released from its own repository ([#823](https://github.com/colonel-byte/cargoship/issues/823)) ([adcd344](https://github.com/colonel-byte/cargoship/commit/adcd3445490d4e34d87212a09ed3f72fcd792b5d))
* **example:** regenerate the examples for selector.when ([#836](https://github.com/colonel-byte/cargoship/issues/836)) ([9d1ee69](https://github.com/colonel-byte/cargoship/commit/9d1ee6943afe04e892577359f438a701f7c2da4a))
* **example:** regenerate the upstream examples for the fapolicyd rules ([#844](https://github.com/colonel-byte/cargoship/issues/844)) ([67b4258](https://github.com/colonel-byte/cargoship/commit/67b4258a4cf537b4c1d117e86e8e4db86fcf6b86))


### CI/CD

* add gitignore for build ([#830](https://github.com/colonel-byte/cargoship/issues/830)) ([51235ae](https://github.com/colonel-byte/cargoship/commit/51235ae7f983e1865a382e016cca4848a39450e6))
* **dependabot:** group the gomod dependency trees that move together ([#831](https://github.com/colonel-byte/cargoship/issues/831)) ([2efed53](https://github.com/colonel-byte/cargoship/commit/2efed539390617270b9cefeadcaceaca07727721))


### Build

* **deps:** bump github.com/docker/cli from 29.9.0+incompatible to 29.9.1+incompatible in the docker group ([#854](https://github.com/colonel-byte/cargoship/issues/854)) ([f8eb17e](https://github.com/colonel-byte/cargoship/commit/f8eb17ee3d36001e28635931d2a6bb939540a560))
* **deps:** bump github.com/go-chi/chi/v5 from 5.3.2 to 5.4.0 ([#818](https://github.com/colonel-byte/cargoship/issues/818)) ([50270e5](https://github.com/colonel-byte/cargoship/commit/50270e59f6cc059347be21eba9901ece653d4bd1))
* **deps:** bump github.com/go-chi/chi/v5 from 5.4.0 to 5.5.0 ([#855](https://github.com/colonel-byte/cargoship/issues/855)) ([82e60d2](https://github.com/colonel-byte/cargoship/commit/82e60d2494aa36cadf1c4bb6834564aa99d8ffc3))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.1.5 to 4.1.6 ([#860](https://github.com/colonel-byte/cargoship/issues/860)) ([46e9efa](https://github.com/colonel-byte/cargoship/commit/46e9efad2ce1d695bc00f271cb45efa84e85c547))
* **deps:** bump github.com/godbus/dbus/v5 from 5.2.2 to 5.2.4 ([#859](https://github.com/colonel-byte/cargoship/issues/859)) ([34f0c3c](https://github.com/colonel-byte/cargoship/commit/34f0c3cc15bbc6e00bf32a8a6c237dba7821a0ee))
* **deps:** bump github.com/grpc-ecosystem/grpc-gateway/v2 from 2.31.0 to 2.32.0 ([#858](https://github.com/colonel-byte/cargoship/issues/858)) ([0357c3a](https://github.com/colonel-byte/cargoship/commit/0357c3aae74f1576bd4fe4e855ec96abbcc411c2))
* **deps:** bump github.com/klauspost/compress from 1.20.1 to 1.20.3 ([#816](https://github.com/colonel-byte/cargoship/issues/816)) ([070d81c](https://github.com/colonel-byte/cargoship/commit/070d81c12a7c21ba53ad8a573e95da50eb7cc577))
* **deps:** bump github.com/klauspost/cpuid/v2 from 2.4.0 to 2.4.1 ([#826](https://github.com/colonel-byte/cargoship/issues/826)) ([e1d0600](https://github.com/colonel-byte/cargoship/commit/e1d06007e8f6269ae7109efb6a3d53e6a37bb341))
* **deps:** bump github.com/Microsoft/go-winio from 0.6.3 to 0.6.4 ([#857](https://github.com/colonel-byte/cargoship/issues/857)) ([0aa496e](https://github.com/colonel-byte/cargoship/commit/0aa496e2b11f6ba9f8aa008af26a9e4ab8b9ce49))
* **deps:** bump github.com/nwaples/rardecode/v2 from 2.4.3 to 2.4.4 ([#819](https://github.com/colonel-byte/cargoship/issues/819)) ([3d0f8a2](https://github.com/colonel-byte/cargoship/commit/3d0f8a28e16aa5d2ca7bebac9130c6b5285ec4d7))
* **deps:** bump github.com/nwaples/rardecode/v2 from 2.4.4 to 2.4.5 ([#827](https://github.com/colonel-byte/cargoship/issues/827)) ([c1128b1](https://github.com/colonel-byte/cargoship/commit/c1128b10a2ca552cb154fd7db872c0a5a2bd2ba3))
* **deps:** bump github.com/open-policy-agent/opa from 1.21.1 to 1.21.2 ([#817](https://github.com/colonel-byte/cargoship/issues/817)) ([9dc23d6](https://github.com/colonel-byte/cargoship/commit/9dc23d6e121c5089d62bec41b2969be4e492bd39))
* **deps:** bump github.com/sigstore/sigstore from 1.11.0 to 1.11.1 in the sigstore group ([#853](https://github.com/colonel-byte/cargoship/issues/853)) ([9f5d8f6](https://github.com/colonel-byte/cargoship/commit/9f5d8f60a467385fc069f57c7d547468917af8eb))
* **deps:** bump google.golang.org/api from 0.301.0 to 0.302.0 ([#829](https://github.com/colonel-byte/cargoship/issues/829)) ([a3caf75](https://github.com/colonel-byte/cargoship/commit/a3caf75edcee3d9e5bb75a50a14d29615bb81f2a))
* **deps:** bump google.golang.org/api from 0.302.0 to 0.304.0 ([#856](https://github.com/colonel-byte/cargoship/issues/856)) ([b6f7c7f](https://github.com/colonel-byte/cargoship/commit/b6f7c7f6d6efb305be01928f8fa6cb986e2921b1))
* **deps:** bump https://github.com/sirosen/texthooks from 0.7.1 to 1.0.0 ([#851](https://github.com/colonel-byte/cargoship/issues/851)) ([845e4ae](https://github.com/colonel-byte/cargoship/commit/845e4aedb909469ad984175753b01d88885d7885))
* **deps:** bump oras.land/oras-go/v2 from 2.6.2 to 2.6.3 ([#828](https://github.com/colonel-byte/cargoship/issues/828)) ([0e241d1](https://github.com/colonel-byte/cargoship/commit/0e241d146388526f78199d26d7c7b91e0fdc85e7))
* **deps:** bump the core group with 2 updates ([#820](https://github.com/colonel-byte/cargoship/issues/820)) ([80e8e5b](https://github.com/colonel-byte/cargoship/commit/80e8e5b9167a14be2100f96d68e4115b0e1bb89b))
* **deps:** bump the core group with 3 updates ([#861](https://github.com/colonel-byte/cargoship/issues/861)) ([5c0cad7](https://github.com/colonel-byte/cargoship/commit/5c0cad78829e18628bddbf611e41993ed7efe2bf))
* **deps:** bump the opentelemetry group with 6 updates ([#852](https://github.com/colonel-byte/cargoship/issues/852)) ([1f94b91](https://github.com/colonel-byte/cargoship/commit/1f94b910e149f87a7e629fc30dba93719304cf88))

## [0.33.0](https://github.com/colonel-byte/cargoship/compare/v0.32.1...v0.33.0) (2026-10-14)


### ⚠ BREAKING CHANGES

* record the colonel-byte.dev API group move and its transition window ([#798](https://github.com/colonel-byte/cargoship/issues/798))
* **schema:** rename the generated schema files off the zarf- prefix ([#796](https://github.com/colonel-byte/cargoship/issues/796))
* **api:** drop the Zarf prefix from the owned API types ([#794](https://github.com/colonel-byte/cargoship/issues/794))
* **api:** move api/zarf.dev to api/colonel-byte.dev ([#793](https://github.com/colonel-byte/cargoship/issues/793))

### Features

* **api:** accept colonel-byte.dev/v1alpha1 with Cluster and Distro kinds ([#795](https://github.com/colonel-byte/cargoship/issues/795)) ([3b1ac3c](https://github.com/colonel-byte/cargoship/commit/3b1ac3ccdcd691f427ee0913efedf2f70213959a))
* **cli:** add --receipt-path to the lifecycle commands ([#781](https://github.com/colonel-byte/cargoship/issues/781)) ([63ceeaa](https://github.com/colonel-byte/cargoship/commit/63ceeaa1315253555b6a1c11723e1082de0cfc80))
* **cli:** add redact-receipt for sharing a run receipt ([#783](https://github.com/colonel-byte/cargoship/issues/783)) ([d03cc39](https://github.com/colonel-byte/cargoship/commit/d03cc395b1caf64e93928d26e9608d0efbac0787))
* **cli:** print a per-host summary table and document run receipts ([#784](https://github.com/colonel-byte/cargoship/issues/784)) ([39cc614](https://github.com/colonel-byte/cargoship/commit/39cc614c37b4020ef4b63fcea64c63669c384b87))
* **cli:** wire --receipt-path into the config file ([#815](https://github.com/colonel-byte/cargoship/issues/815)) ([9da1dc6](https://github.com/colonel-byte/cargoship/commit/9da1dc696b756d277c90aceffd75f0c344ff839c))
* **phase:** report per-host changes and per-phase duration ([#779](https://github.com/colonel-byte/cargoship/issues/779)) ([6cf4e53](https://github.com/colonel-byte/cargoship/commit/6cf4e53796425e0dc0131c07ca4a4cf22bc7318d))
* **phase:** report which hosts changed, with diffs where the file was read ([#782](https://github.com/colonel-byte/cargoship/issues/782)) ([5257c0e](https://github.com/colonel-byte/cargoship/commit/5257c0e9afd81e9f6f5db8179483d59fc34fb6f1))
* **receipt:** add the run receipt document and its writer ([#780](https://github.com/colonel-byte/cargoship/issues/780)) ([4c81c0e](https://github.com/colonel-byte/cargoship/commit/4c81c0edf3904975591778616d9320d2b8ff9a7f))


### Refactoring

* **api:** drop the Zarf prefix from the owned API types ([#794](https://github.com/colonel-byte/cargoship/issues/794)) ([ed30c85](https://github.com/colonel-byte/cargoship/commit/ed30c854408bcaa00d1678836e1b24fc19e84834))
* **api:** move api/zarf.dev to api/colonel-byte.dev ([#793](https://github.com/colonel-byte/cargoship/issues/793)) ([738c7dc](https://github.com/colonel-byte/cargoship/commit/738c7dcd7884dcff10e25e4a559837168c87dd37))
* **schema:** rename the generated schema files off the zarf- prefix ([#796](https://github.com/colonel-byte/cargoship/issues/796)) ([29f5f69](https://github.com/colonel-byte/cargoship/commit/29f5f697f50b479dedd4025062968e184484e0f7))


### Documentation

* record the colonel-byte.dev API group move and its transition window ([#798](https://github.com/colonel-byte/cargoship/issues/798)) ([c9ce7f1](https://github.com/colonel-byte/cargoship/commit/c9ce7f102f1df92b1a66a9946cc08159fa071747))


### Miscellaneous

* **example:** regenerate example packages for the colonel-byte.dev group ([#797](https://github.com/colonel-byte/cargoship/issues/797)) ([0511fd3](https://github.com/colonel-byte/cargoship/commit/0511fd3cdde7cf12883c44c9df48b52ed3acf27d))


### Build

* **deps:** bump github.com/aws/aws-sdk-go-v2/service/ecrpublic from 1.47.3 to 1.47.4 ([#806](https://github.com/colonel-byte/cargoship/issues/806)) ([b05ecf7](https://github.com/colonel-byte/cargoship/commit/b05ecf74ca104990b6160f3f096256a7d8566350))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/kms from 1.61.3 to 1.61.4 ([#808](https://github.com/colonel-byte/cargoship/issues/808)) ([9bb808b](https://github.com/colonel-byte/cargoship/commit/9bb808bbdc04b1b858753ac67f7e1e995f2262fe))
* **deps:** bump github.com/fvbommel/sortorder from 1.2.0 to 1.2.1 ([#804](https://github.com/colonel-byte/cargoship/issues/804)) ([8007542](https://github.com/colonel-byte/cargoship/commit/800754286ed459350d1603b0a8b768483d78d0fd))
* **deps:** bump github.com/nwaples/rardecode/v2 from 2.4.2 to 2.4.3 ([#812](https://github.com/colonel-byte/cargoship/issues/812)) ([8ce9758](https://github.com/colonel-byte/cargoship/commit/8ce9758727c373a8250d1d54ea7f3ba75b203b0c))
* **deps:** bump github.com/prometheus/client_golang from 1.24.1 to 1.25.0 ([#811](https://github.com/colonel-byte/cargoship/issues/811)) ([632a2e4](https://github.com/colonel-byte/cargoship/commit/632a2e4496849478a71a2ef6bfbbd095dae1d15c))
* **deps:** bump github.com/prometheus/common from 0.72.0 to 0.72.1 ([#805](https://github.com/colonel-byte/cargoship/issues/805)) ([782e76a](https://github.com/colonel-byte/cargoship/commit/782e76a32187a00e97f37dd9f99c82249871ab19))
* **deps:** bump github.com/prometheus/procfs from 0.21.1 to 0.22.0 ([#802](https://github.com/colonel-byte/cargoship/issues/802)) ([ec06714](https://github.com/colonel-byte/cargoship/commit/ec06714f14eb91590b70b88f26b1ad10422c7c09))
* **deps:** bump github.com/pterm/pterm from 0.12.83 to 0.12.84 ([#810](https://github.com/colonel-byte/cargoship/issues/810)) ([70e2beb](https://github.com/colonel-byte/cargoship/commit/70e2beb4e8713448fc9a097d2eeb229164ca3034))
* **deps:** bump golang.org/x/vuln from 1.8.0 to 1.9.0 ([#803](https://github.com/colonel-byte/cargoship/issues/803)) ([c8dc4c8](https://github.com/colonel-byte/cargoship/commit/c8dc4c8e96a1a2edd4e4b08613bd8b04a678a02a))
* **deps:** bump ossf/scorecard-action from 2.4.4 to 2.5.0 in the core group ([#807](https://github.com/colonel-byte/cargoship/issues/807)) ([31f6b39](https://github.com/colonel-byte/cargoship/commit/31f6b3978225a3fdc087a3a3b3b6c6c2f5e5cdba))

## [0.32.1](https://github.com/colonel-byte/cargoship/compare/v0.32.0...v0.32.1) (2026-10-13)


### Documentation

* **agent:** prefer prek over pre-commit ([#731](https://github.com/colonel-byte/cargoship/issues/731)) ([154af7d](https://github.com/colonel-byte/cargoship/commit/154af7d20e01796ee2c45f8f674e1602e8a44859))
* **agent:** require an updater or dependabot entry for every pin ([#745](https://github.com/colonel-byte/cargoship/issues/745)) ([3594775](https://github.com/colonel-byte/cargoship/commit/359477530efe011a7cb2206bc908768e37284702))


### CI/CD

* **actions:** exempt dependabot pull request titles from the 100-char cap ([#730](https://github.com/colonel-byte/cargoship/issues/730)) ([9edcc87](https://github.com/colonel-byte/cargoship/commit/9edcc87e57edf10d514a66f7036d2453c0ab9ee8))
* **bot:** raise the dependabot open pull request limit for gomod ([#739](https://github.com/colonel-byte/cargoship/issues/739)) ([2762460](https://github.com/colonel-byte/cargoship/commit/27624607e5d6da29ab2437fe2eeb75b00ed5ce95))


### Build

* **deps:** bump cloud.google.com/go/auth from 0.24.1-0.20261001053825-dbc26066f70a to 0.24.1 ([#761](https://github.com/colonel-byte/cargoship/issues/761)) ([911c84b](https://github.com/colonel-byte/cargoship/commit/911c84b3870e1225b7d28214f3283d4262ed8d47))
* **deps:** bump github.com/aws/aws-sdk-go-v2/.../accept-encoding from 1.13.19 to 1.13.20 ([#722](https://github.com/colonel-byte/cargoship/issues/722)) ([9a0471c](https://github.com/colonel-byte/cargoship/commit/9a0471c153a77ae02e099ea367c110780041040c))
* **deps:** bump github.com/aws/aws-sdk-go-v2/config from 1.33.6 to 1.33.9 ([#760](https://github.com/colonel-byte/cargoship/issues/760)) ([276cd89](https://github.com/colonel-byte/cargoship/commit/276cd896b941ca2e135ecd1936bbf2fc4c69f7a5))
* **deps:** bump github.com/aws/aws-sdk-go-v2/feature/ec2/imds from 1.20.1 to 1.20.2 ([#725](https://github.com/colonel-byte/cargoship/issues/725)) ([277295e](https://github.com/colonel-byte/cargoship/commit/277295e62b944c801b3626bb685a7efe9bfee6f7))
* **deps:** bump github.com/aws/aws-sdk-go-v2/internal/v4a from 1.5.4 to 1.5.5 ([#752](https://github.com/colonel-byte/cargoship/issues/752)) ([3288f6c](https://github.com/colonel-byte/cargoship/commit/3288f6c193a1390c3049ac59d7b9690058fa1c59))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/ecr from 1.66.1 to 1.66.4 ([#753](https://github.com/colonel-byte/cargoship/issues/753)) ([b959d02](https://github.com/colonel-byte/cargoship/commit/b959d02ff956cab2552f4ba41020d8e5eceb56a7))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/ecrpublic from 1.47.1 to 1.47.3 ([#724](https://github.com/colonel-byte/cargoship/issues/724)) ([78d7da3](https://github.com/colonel-byte/cargoship/commit/78d7da359dff22cbdefe28bfbd6591de6b6379e4))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/internal/presigned-url from 1.14.4 to 1.14.5 ([#741](https://github.com/colonel-byte/cargoship/issues/741)) ([f3e4180](https://github.com/colonel-byte/cargoship/commit/f3e4180e9379321654dd1f8f810c9e7364f9a6ec))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/kms from 1.61.1 to 1.61.3 ([#727](https://github.com/colonel-byte/cargoship/issues/727)) ([cd857c8](https://github.com/colonel-byte/cargoship/commit/cd857c84a80e7be04f3d2043e380b5148b47d682))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/signin from 1.10.1 to 1.10.4 ([#764](https://github.com/colonel-byte/cargoship/issues/764)) ([f2dc08e](https://github.com/colonel-byte/cargoship/commit/f2dc08e720ff4f6e1384b8ca07a79c26f77645fd))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/sso from 1.38.1 to 1.38.3 ([#772](https://github.com/colonel-byte/cargoship/issues/772)) ([bcfb114](https://github.com/colonel-byte/cargoship/commit/bcfb114838c601589ddbfc8a7049502e613a9e53))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/ssooidc from 1.43.1 to 1.43.4 ([#746](https://github.com/colonel-byte/cargoship/issues/746)) ([6a4953f](https://github.com/colonel-byte/cargoship/commit/6a4953ffac818c01be27619fe1df9aeb24f9d12b))
* **deps:** bump github.com/aws/aws-sdk-go-v2/service/sts from 1.51.1 to 1.51.3 ([#775](https://github.com/colonel-byte/cargoship/issues/775)) ([fbbe552](https://github.com/colonel-byte/cargoship/commit/fbbe552108d2e70f2112440a00dccc91921b8b77))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore from 1.23.2 to 1.23.3 ([#749](https://github.com/colonel-byte/cargoship/issues/749)) ([5600d98](https://github.com/colonel-byte/cargoship/commit/5600d98d30034edd7b1ce9f3b9a97aa6cd47a8b1))
* **deps:** bump github.com/docker/cli from 29.8.2+incompatible to 29.9.0+incompatible ([#743](https://github.com/colonel-byte/cargoship/issues/743)) ([c2684ab](https://github.com/colonel-byte/cargoship/commit/c2684abad19d38e78d414c44705f783e70501e05))
* **deps:** bump github.com/docker/docker-credential-helpers from 0.9.9 to 0.9.10 ([#766](https://github.com/colonel-byte/cargoship/issues/766)) ([41070d9](https://github.com/colonel-byte/cargoship/commit/41070d954aa62a2a833903a4554e593df4faf750))
* **deps:** bump github.com/emicklei/go-restful/v3 from 3.13.0 to 3.14.0 ([#755](https://github.com/colonel-byte/cargoship/issues/755)) ([f8d0c6a](https://github.com/colonel-byte/cargoship/commit/f8d0c6a6766a71a418d7c065eb38df5be0dfdfb4))
* **deps:** bump github.com/fxamacker/cbor/v2 from 2.9.4 to 2.9.6 ([#771](https://github.com/colonel-byte/cargoship/issues/771)) ([f3eb304](https://github.com/colonel-byte/cargoship/commit/f3eb3041c6cbcd981f6cf5beb581071895907655))
* **deps:** bump github.com/go-git/go-git/v5 from 5.19.2 to 5.19.3 ([#770](https://github.com/colonel-byte/cargoship/issues/770)) ([cac2936](https://github.com/colonel-byte/cargoship/commit/cac2936e4382299cc91a168f1d9af5807ddd98d6))
* **deps:** bump github.com/go-openapi/runtime from 0.33.2 to 0.33.3 ([#728](https://github.com/colonel-byte/cargoship/issues/728)) ([1478337](https://github.com/colonel-byte/cargoship/commit/1478337fc0e2db4758715da40f23d612bb0f0d9a))
* **deps:** bump github.com/googleapis/enterprise-certificate-proxy from 0.3.22 to 0.3.23 ([#776](https://github.com/colonel-byte/cargoship/issues/776)) ([0344bae](https://github.com/colonel-byte/cargoship/commit/0344bae819c34d150f5e0fe079825bac373ec96e))
* **deps:** bump github.com/hashicorp/go-plugin from 1.7.0 to 1.8.0 ([#765](https://github.com/colonel-byte/cargoship/issues/765)) ([98217cb](https://github.com/colonel-byte/cargoship/commit/98217cb5b7ed7fcbb7adae9b9bc8170944b98696))
* **deps:** bump github.com/hashicorp/terraform-registry-address from 0.4.0 to 0.5.0 ([#756](https://github.com/colonel-byte/cargoship/issues/756)) ([028e75f](https://github.com/colonel-byte/cargoship/commit/028e75fd3afe2e7c7980db16cc7fc94529b6a6d7))
* **deps:** bump github.com/hashicorp/terraform-svchost from 0.1.1 to 0.2.1 ([#773](https://github.com/colonel-byte/cargoship/issues/773)) ([63fa042](https://github.com/colonel-byte/cargoship/commit/63fa042bf2d0dd6a0ae3fa42e2471a6206aef43b))
* **deps:** bump github.com/klauspost/pgzip from 1.2.6 to 1.2.7 ([#758](https://github.com/colonel-byte/cargoship/issues/758)) ([55c7846](https://github.com/colonel-byte/cargoship/commit/55c78460bb13ca9c45a89c99d1b5967f4292c7db))
* **deps:** bump github.com/mattn/go-colorable from 0.1.15 to 0.1.16 ([#768](https://github.com/colonel-byte/cargoship/issues/768)) ([82b9154](https://github.com/colonel-byte/cargoship/commit/82b9154dd8d122e2425e57c1342aad525d466549))
* **deps:** bump github.com/mattn/go-runewidth from 0.0.30 to 0.0.31 ([#769](https://github.com/colonel-byte/cargoship/issues/769)) ([4d7b347](https://github.com/colonel-byte/cargoship/commit/4d7b347f0c8b0866d7d9d3f6953a18abca5f430a))
* **deps:** bump github.com/moby/moby/client from 0.6.0 to 0.6.2 ([#723](https://github.com/colonel-byte/cargoship/issues/723)) ([32bbcc6](https://github.com/colonel-byte/cargoship/commit/32bbcc6faa1787033e48102824178f13fca8dff5))
* **deps:** bump github.com/nwaples/rardecode/v2 from 2.4.1 to 2.4.2 ([#744](https://github.com/colonel-byte/cargoship/issues/744)) ([791bb33](https://github.com/colonel-byte/cargoship/commit/791bb334de7f03cd83ec48b6d0a22a93391dae77))
* **deps:** bump github.com/olekukonko/ll from 0.1.8 to 0.1.9 ([#762](https://github.com/colonel-byte/cargoship/issues/762)) ([8a53e55](https://github.com/colonel-byte/cargoship/commit/8a53e557065c25c50b7390d672eefdff0674707f))
* **deps:** bump github.com/open-policy-agent/opa from 1.21.0 to 1.21.1 ([#777](https://github.com/colonel-byte/cargoship/issues/777)) ([dcdb2df](https://github.com/colonel-byte/cargoship/commit/dcdb2df52112c390733a64b37b654f7840c48709))
* **deps:** bump github.com/pjbgf/sha1cd from 0.6.0 to 0.7.0 ([#747](https://github.com/colonel-byte/cargoship/issues/747)) ([fc26850](https://github.com/colonel-byte/cargoship/commit/fc2685063e4d06bb998e093569595e42ca5d7d25))
* **deps:** bump github.com/shopspring/decimal from 1.4.0 to 1.5.0 ([#754](https://github.com/colonel-byte/cargoship/issues/754)) ([1ae2caa](https://github.com/colonel-byte/cargoship/commit/1ae2caa2da5d1179857f714486fdd3610838fa60))
* **deps:** bump github.com/sigstore/timestamp-authority/v2 from 2.1.3 to 2.1.4 ([#751](https://github.com/colonel-byte/cargoship/issues/751)) ([cebb46a](https://github.com/colonel-byte/cargoship/commit/cebb46a0f13dd0de0fec33e7ca0a55d849d97d92))
* **deps:** bump github.com/vektah/gqlparser/v2 from 2.5.58 to 2.5.62 ([#774](https://github.com/colonel-byte/cargoship/issues/774)) ([72ef884](https://github.com/colonel-byte/cargoship/commit/72ef884b3476b8b21d88b288f4b6d1a1835b04cd))
* **deps:** bump go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc from 0.71.0 to 0.72.0 ([#759](https://github.com/colonel-byte/cargoship/issues/759)) ([4881a09](https://github.com/colonel-byte/cargoship/commit/4881a09a5a6a4e9820bc507102553c06a1da4b25))
* **deps:** bump golang.org/x/mod from 0.41.0 to 0.42.0 ([#778](https://github.com/colonel-byte/cargoship/issues/778)) ([1955983](https://github.com/colonel-byte/cargoship/commit/195598325ce95a366916cc55c823553b569d9c9a))
* **deps:** bump google.golang.org/api from 0.299.0 to 0.301.0 ([#721](https://github.com/colonel-byte/cargoship/issues/721)) ([e723ad4](https://github.com/colonel-byte/cargoship/commit/e723ad4e896ebff3477bbd7b8cb591de7e0d3b71))
* **deps:** bump https://github.com/astral-sh/ruff-pre-commit from v0.16.10 to 0.17.0 ([#740](https://github.com/colonel-byte/cargoship/issues/740)) ([13ffece](https://github.com/colonel-byte/cargoship/commit/13ffeceebe9f36d132442f733fd1516dcd0f24b4))
* **deps:** bump sigs.k8s.io/controller-runtime from 0.25.1 to 0.25.2 ([#767](https://github.com/colonel-byte/cargoship/issues/767)) ([37efa93](https://github.com/colonel-byte/cargoship/commit/37efa9322caab7efe2c5775ef4fd09866d3bedd4))
* **deps:** bump the core group with 6 updates ([#750](https://github.com/colonel-byte/cargoship/issues/750)) ([de03019](https://github.com/colonel-byte/cargoship/commit/de0301962e3529e0624ce38b5d06066d14d7b6dc))

## [0.32.0](https://github.com/colonel-byte/cargoship/compare/v0.31.0...v0.32.0) (2026-10-12)


### ⚠ BREAKING CHANGES

* **example:** release floor for kubernetes engines ([#681](https://github.com/colonel-byte/cargoship/issues/681))
* **tofu:** read a fleet's facts through the provider ([#616](https://github.com/colonel-byte/cargoship/issues/616))

### Features

* **cmd:** add a verify command for package signatures ([#691](https://github.com/colonel-byte/cargoship/issues/691)) ([648d920](https://github.com/colonel-byte/cargoship/commit/648d9207992eddd73c504f158d9a159fa4bbf27e))
* **distro:** add spec.config.os.selinux to the package schema ([#661](https://github.com/colonel-byte/cargoship/issues/661)) ([3525140](https://github.com/colonel-byte/cargoship/commit/352514098bb5a71206f0862e4eccf2b45a9a293c))
* **distro:** reset a named subset of hosts ([#707](https://github.com/colonel-byte/cargoship/issues/707)) ([360677d](https://github.com/colonel-byte/cargoship/commit/360677db28eceab290702c15040c481b24179761))
* **examples:** add the recommended SELinux settings to the distro templates ([#665](https://github.com/colonel-byte/cargoship/issues/665)) ([ffb5cd8](https://github.com/colonel-byte/cargoship/commit/ffb5cd8624f1769edee6d101a447348646235282))
* **examples:** bake a CNI into the upstream examples ([#682](https://github.com/colonel-byte/cargoship/issues/682)) ([b5e22cc](https://github.com/colonel-byte/cargoship/commit/b5e22cceb5dc16418d13477e99736b187f465a0f))
* **examples:** render upstream-cilium, upstream-canal, upstream-flannel ([#683](https://github.com/colonel-byte/cargoship/issues/683)) ([790de49](https://github.com/colonel-byte/cargoship/commit/790de49aa8c519fc9ba383d47d76fcc70680ba6f))
* **magefiles:** add dev:vmUp and dev:vmDown targets for the VM fleet ([#700](https://github.com/colonel-byte/cargoship/issues/700)) ([e9d9d53](https://github.com/colonel-byte/cargoship/commit/e9d9d53fbec1a4065f6528f02cd219b5a018a757))
* **microvm:** add a rootless qemu VM fleet for local Enterprise Linux testing ([#699](https://github.com/colonel-byte/cargoship/issues/699)) ([d05b4ab](https://github.com/colonel-byte/cargoship/commit/d05b4abd41ae7d463bff7276eae94870a9c9503e))
* **microvm:** add an opt-in Ubuntu guest for a mixed fleet ([#720](https://github.com/colonel-byte/cargoship/issues/720)) ([c343aed](https://github.com/colonel-byte/cargoship/commit/c343aedc4a2291f289df8f8632dd4e39d6d14bdf))
* **phase:** apply the package's SELinux policy on enforcing hosts ([#662](https://github.com/colonel-byte/cargoship/issues/662)) ([b2bd693](https://github.com/colonel-byte/cargoship/commit/b2bd693a42cf4017e08095ff43a4455eeb006ca6))
* **phase:** remove the SELinux policy cargoship applied on reset ([#663](https://github.com/colonel-byte/cargoship/issues/663)) ([6b84de9](https://github.com/colonel-byte/cargoship/commit/6b84de927c99d531394299ca8f77a226b6c85fc8))
* **tofu:** read a fleet's facts through the provider ([#616](https://github.com/colonel-byte/cargoship/issues/616)) ([4209a45](https://github.com/colonel-byte/cargoship/commit/4209a456df2ef10a921119547b6114c3c8ca8aec))


### Bug Fixes

* **deps:** bump x/net to v0.61.0 and the go directive to 1.27.2 ([#687](https://github.com/colonel-byte/cargoship/issues/687)) ([9001e9b](https://github.com/colonel-byte/cargoship/commit/9001e9ba7507416846a4d86a3ccb60b95515de17))
* **distro:** match a host to its node by any identifier they share ([#711](https://github.com/colonel-byte/cargoship/issues/711)) ([ff4166a](https://github.com/colonel-byte/cargoship/commit/ff4166ab82e40e19fe53e35056ff44c59a167f6c))
* **distro:** remove the engine's directories on uninstall ([#712](https://github.com/colonel-byte/cargoship/issues/712)) ([3c6ca37](https://github.com/colonel-byte/cargoship/commit/3c6ca37a4062e109348aab521b4b4aa9a02c486b))
* **distro:** render the engine's node-ip from the host's private address ([#717](https://github.com/colonel-byte/cargoship/issues/717)) ([0ff3770](https://github.com/colonel-byte/cargoship/commit/0ff37708d7fc8417ecf0d61262f57350b5bb2dc2))
* **distro:** repoint the controllers a removal keeps, on the right port ([#718](https://github.com/colonel-byte/cargoship/issues/718)) ([1258ed5](https://github.com/colonel-byte/cargoship/commit/1258ed59cf51d799b200a6360cc36b0a378959a6))


### Refactoring

* **e2e:** describe the cluster fleet independently of bootloose ([#701](https://github.com/colonel-byte/cargoship/issues/701)) ([d074b39](https://github.com/colonel-byte/cargoship/commit/d074b39437d84d1a6496c26357335499fdc3c198))


### Documentation

* **agent:** record the SELinux policy design decisions ([#664](https://github.com/colonel-byte/cargoship/issues/664)) ([4f6c5a4](https://github.com/colonel-byte/cargoship/commit/4f6c5a416ac8c6a5e9e91ca5eb49e4f1319e18d8))
* **agents:** record issue tracking, stacked PR, and README upkeep rules ([#675](https://github.com/colonel-byte/cargoship/issues/675)) ([8ffec03](https://github.com/colonel-byte/cargoship/commit/8ffec0343e27b3261743f4323acbe4f72fce4185))
* correct drift in README, docs/, and the agent rules files ([#692](https://github.com/colonel-byte/cargoship/issues/692)) ([33b821f](https://github.com/colonel-byte/cargoship/commit/33b821f5649c866297b5d482399f826eef8b254a))
* **examples:** document the upstream CNI flavors ([#684](https://github.com/colonel-byte/cargoship/issues/684)) ([1da789c](https://github.com/colonel-byte/cargoship/commit/1da789cdea067bb28c0c9eea859abee1fcf3710b))


### Miscellaneous

* **example:** release floor for kubernetes engines ([#681](https://github.com/colonel-byte/cargoship/issues/681)) ([cdcd038](https://github.com/colonel-byte/cargoship/commit/cdcd038f14229b98624b3f217a24134bbf43ddfa))
* **examples:** regenerate the example packages ([#666](https://github.com/colonel-byte/cargoship/issues/666)) ([d70614b](https://github.com/colonel-byte/cargoship/commit/d70614b0fbb87886d165ab7f52d4307a97b0a447))


### CI/CD

* **repo:** add issue forms for build, test, bug, feature, docs, and stack reports ([#706](https://github.com/colonel-byte/cargoship/issues/706)) ([815fec2](https://github.com/colonel-byte/cargoship/commit/815fec269e30e437b867a3a118da0e05e4e959c8))


### Build

* **deps:** bump github.com/go-openapi/analysis from 1.0.0 to 1.0.1 ([#648](https://github.com/colonel-byte/cargoship/issues/648)) ([3f5b368](https://github.com/colonel-byte/cargoship/commit/3f5b368faf80c7307d247cb53c966a095f9aed94))
* **deps:** bump github.com/go-openapi/strfmt from 0.27.2 to 0.27.3 ([#651](https://github.com/colonel-byte/cargoship/issues/651)) ([0caf1ce](https://github.com/colonel-byte/cargoship/commit/0caf1ce69de485fcfa54a0297ab83c26354d5048))
* **deps:** bump github.com/Microsoft/go-winio from 0.6.3-0.20251027160822-ad3df93bed29 to 0.6.3 ([#656](https://github.com/colonel-byte/cargoship/issues/656)) ([25c5250](https://github.com/colonel-byte/cargoship/commit/25c52509614a26ded78d0747521a3ff7c65ce85c))
* **deps:** bump github.com/minio/minlz from 1.2.0 to 1.2.2 ([#657](https://github.com/colonel-byte/cargoship/issues/657)) ([1c4604c](https://github.com/colonel-byte/cargoship/commit/1c4604c040e7e485f056767d7cc66eb6c5e1616a))
* **deps:** bump github.com/oklog/run from 1.1.0 to 1.2.0 ([#658](https://github.com/colonel-byte/cargoship/issues/658)) ([a055faf](https://github.com/colonel-byte/cargoship/commit/a055faf6a392ffcb63ce7c5c4ca856419bdbd295))
* **deps:** bump github.com/phuslu/lru from 1.0.18 to 1.0.24 ([#652](https://github.com/colonel-byte/cargoship/issues/652)) ([7e43c50](https://github.com/colonel-byte/cargoship/commit/7e43c508bef153dfaaaaabe44a3d9648ce788dac))
* **deps:** bump github.com/spiffe/go-spiffe/v2 from 2.8.2 to 2.9.0 ([#659](https://github.com/colonel-byte/cargoship/issues/659)) ([d52ce3a](https://github.com/colonel-byte/cargoship/commit/d52ce3aee199f2948af6633ca8361d71226ba0e9))
* **deps:** bump go.opentelemetry.io/.../otlpmetricgrpc from 1.46.0 to 1.47.0 ([#649](https://github.com/colonel-byte/cargoship/issues/649)) ([f70a166](https://github.com/colonel-byte/cargoship/commit/f70a166ce42dd14073e58dc710215e7ad1099f98))
* **deps:** bump go.opentelemetry.io/.../otlptracegrpc from 1.46.0 to 1.47.0 ([#660](https://github.com/colonel-byte/cargoship/issues/660)) ([662ab8b](https://github.com/colonel-byte/cargoship/commit/662ab8bf7f5c0fed3eda6c0b7c357749844f5697))
* **deps:** bump j178/prek-action from 3.0.0 to 3.0.1 in the core group ([#653](https://github.com/colonel-byte/cargoship/issues/653)) ([b60781b](https://github.com/colonel-byte/cargoship/commit/b60781b64c0da668559b9091d9527f4195e86698))
* **deps:** bump library/debian from `a99cfc5` to `a29215f` in /containers/deb ([#655](https://github.com/colonel-byte/cargoship/issues/655)) ([b43f33d](https://github.com/colonel-byte/cargoship/commit/b43f33d652f43b259aefed14c0337365a2c5674c))
* **deps:** bump sigs.k8s.io/kustomize/api from 0.21.1 to 0.21.2 ([#650](https://github.com/colonel-byte/cargoship/issues/650)) ([81e67a4](https://github.com/colonel-byte/cargoship/commit/81e67a426d137060705c2541a8da6e0297163a71))

## [0.31.0](https://github.com/colonel-byte/cargoship/compare/v0.30.0...v0.31.0) (2026-10-06)


### ⚠ BREAKING CHANGES

* **ansible:** add read-only zarf modules and the roles that wrap them ([#630](https://github.com/colonel-byte/cargoship/issues/630))

### Features

* **ansible:** add read-only zarf modules and the roles that wrap them ([#630](https://github.com/colonel-byte/cargoship/issues/630)) ([6021940](https://github.com/colonel-byte/cargoship/commit/60219405d1f2ed3b8a1fe2d12803edb9a2cd3dcb))
* **ansible:** let zarf_package_inspect require a package signature ([#633](https://github.com/colonel-byte/cargoship/issues/633)) ([5e81e2c](https://github.com/colonel-byte/cargoship/commit/5e81e2c5dbfcac7716e2b74bdf4595108ce5f0dc))
* **ansible:** withhold the credentials in the zarf-state Secret ([#632](https://github.com/colonel-byte/cargoship/issues/632)) ([6ce4a4d](https://github.com/colonel-byte/cargoship/commit/6ce4a4d84160a439081e016a96fc1a595e262c1f))


### Refactoring

* **ansible:** share the read-only zarf plugins' plumbing and cover their contract ([#631](https://github.com/colonel-byte/cargoship/issues/631)) ([a82287b](https://github.com/colonel-byte/cargoship/commit/a82287b155d159362e27e49b085ea1e6888cbd4c))


### Documentation

* **ansible:** describe the read-only modules and render version_added ([#635](https://github.com/colonel-byte/cargoship/issues/635)) ([5821f40](https://github.com/colonel-byte/cargoship/commit/5821f40b1175ae0ab043b4fa7307843ff46ce6b5))


### Build

* **deps:** bump anchore/sbom-action/download-syft from 0.24.2 to 0.24.3 in the core group ([#628](https://github.com/colonel-byte/cargoship/issues/628)) ([fc5d082](https://github.com/colonel-byte/cargoship/commit/fc5d08208557a0616f9db560d47d636064e6ff2a))
* **deps:** bump github.com/google/s2a-go from 0.1.10 to 0.1.11 ([#642](https://github.com/colonel-byte/cargoship/issues/642)) ([85cc30c](https://github.com/colonel-byte/cargoship/commit/85cc30c461b322e797f10cf16ac23faba1b70024))
* **deps:** bump github.com/huandu/xstrings from 1.6.1 to 1.6.2 ([#626](https://github.com/colonel-byte/cargoship/issues/626)) ([33d493a](https://github.com/colonel-byte/cargoship/commit/33d493a806fdef974bffa40b178da4274a3e8e2a))
* **deps:** bump github.com/moby/moby/api from 1.56.0 to 1.56.1 ([#640](https://github.com/colonel-byte/cargoship/issues/640)) ([6efe78f](https://github.com/colonel-byte/cargoship/commit/6efe78f222ad8a6739aa773b462e074e1ec32be0))
* **deps:** bump github.com/mozillazg/docker-credential-acr-helper from 0.4.0 to 0.4.1 ([#623](https://github.com/colonel-byte/cargoship/issues/623)) ([a93fd7b](https://github.com/colonel-byte/cargoship/commit/a93fd7b1442a908cdfc7e85d53ebb94c9068f466))
* **deps:** bump github.com/pierrec/lz4/v4 from 4.1.31 to 4.1.32 ([#625](https://github.com/colonel-byte/cargoship/issues/625)) ([00ab3cc](https://github.com/colonel-byte/cargoship/commit/00ab3cc897de55b9cf6df3ebbc04ef5e661b87c1))
* **deps:** bump github.com/pierrec/lz4/v4 from 4.1.32 to 4.1.33 ([#641](https://github.com/colonel-byte/cargoship/issues/641)) ([b1da6c0](https://github.com/colonel-byte/cargoship/commit/b1da6c0304faa2388cb0ed6dc238c6f859a62676))
* **deps:** bump go.opentelemetry.io/.../otelhttp from 0.71.0 to 0.72.0 ([#639](https://github.com/colonel-byte/cargoship/issues/639)) ([5b9aaa5](https://github.com/colonel-byte/cargoship/commit/5b9aaa586ae2021fbfc2f74e70af8cfd61ed456b))
* **deps:** bump go.opentelemetry.io/.../stdoutmetric from 1.46.0 to 1.47.0 ([#638](https://github.com/colonel-byte/cargoship/issues/638)) ([c34887c](https://github.com/colonel-byte/cargoship/commit/c34887c0a5c3e0560050d3a41c9d27f2aa122e3e))
* **deps:** bump go.opentelemetry.io/otel from 1.46.0 to 1.47.0 ([#624](https://github.com/colonel-byte/cargoship/issues/624)) ([bdae158](https://github.com/colonel-byte/cargoship/commit/bdae15827a33b2425dfa34af9fc8ea2390406995))
* **deps:** bump sigs.k8s.io/release-utils from 0.12.4 to 0.12.5 ([#627](https://github.com/colonel-byte/cargoship/issues/627)) ([aeeed12](https://github.com/colonel-byte/cargoship/commit/aeeed125b113876642d3832b45703f9d604e77f6))
* **pre-commit:** lint the collections' Python for errors with ruff ([#634](https://github.com/colonel-byte/cargoship/issues/634)) ([1ae77dc](https://github.com/colonel-byte/cargoship/commit/1ae77dc90adf7dc92713ca40737434911576e49e))

## [0.30.0](https://github.com/colonel-byte/cargoship/compare/v0.29.0...v0.30.0) (2026-10-05)


### ⚠ BREAKING CHANGES

* **distro:** upstream validate engine config against kubeadm API types ([#517](https://github.com/colonel-byte/cargoship/issues/517))
* **distro:** render kubeadm v1beta4 config documents ([#511](https://github.com/colonel-byte/cargoship/issues/511))
* **ansible:** add the colonel_byte.zarf collection ([#599](https://github.com/colonel-byte/cargoship/issues/599))
* **zarfmod:** answer Ansible as zarf_init and zarf_package_deploy ([#598](https://github.com/colonel-byte/cargoship/issues/598))

### Features

* **ansible:** add the colonel_byte.zarf collection ([#599](https://github.com/colonel-byte/cargoship/issues/599)) ([592ffb3](https://github.com/colonel-byte/cargoship/commit/592ffb3281a4bc4a861c8a896f81d2da1baa0fa8))
* bootstrap single-controller upstream cluster ([#512](https://github.com/colonel-byte/cargoship/issues/512)) ([9c4abc6](https://github.com/colonel-byte/cargoship/commit/9c4abc64223ede6c36db22703bbfed2616d89cd6))
* **distro/upstream:** join additional controllers via kubeadm HA path ([#514](https://github.com/colonel-byte/cargoship/issues/514)) ([45fc6b6](https://github.com/colonel-byte/cargoship/commit/45fc6b6fc32790ea0de39ac911bd31e5b4aa9473))
* **distro:** render kubeadm v1beta4 config documents ([#511](https://github.com/colonel-byte/cargoship/issues/511)) ([f5a1018](https://github.com/colonel-byte/cargoship/commit/f5a10189832185cc68ee0470a676cec5cf875b44))
* **distro:** upstream validate engine config against kubeadm API types ([#517](https://github.com/colonel-byte/cargoship/issues/517)) ([a656ab2](https://github.com/colonel-byte/cargoship/commit/a656ab2388b521e20b589132c6d4f47df8b11774))
* **distro:** upstream: reset with kubeadm reset ([#516](https://github.com/colonel-byte/cargoship/issues/516)) ([7996bfe](https://github.com/colonel-byte/cargoship/commit/7996bfed05ba858a97c8976215121fad6389e14b))
* **distro:** upstream: upgrade with kubeadm upgrade ([#515](https://github.com/colonel-byte/cargoship/issues/515)) ([070a758](https://github.com/colonel-byte/cargoship/commit/070a75861dcfadcaa418332dc19b33e48b5b9c00))
* **docs:** generate a reference per Ansible collection ([#602](https://github.com/colonel-byte/cargoship/issues/602)) ([7b84a08](https://github.com/colonel-byte/cargoship/commit/7b84a08b6947f073ebecb253700a8be914821fde))
* **release:** build, package and smoke-test the zarf module files ([#601](https://github.com/colonel-byte/cargoship/issues/601)) ([4121315](https://github.com/colonel-byte/cargoship/commit/4121315866b2fda11b7261224b8cfaff8f861964))
* **schema:** mark the properties that can carry a secret ([#606](https://github.com/colonel-byte/cargoship/issues/606)) ([1efa64a](https://github.com/colonel-byte/cargoship/commit/1efa64acc88d1a2f5c706b8b84f58824ab917969))
* **tofu:** publish the provider to ghcr.io as an OpenTofu mirror ([#609](https://github.com/colonel-byte/cargoship/issues/609)) ([7a687f9](https://github.com/colonel-byte/cargoship/commit/7a687f90fa54258bd3be913d60447125a0360d09))
* **upstream:** apply a CNI manifest after bootstrap ([#513](https://github.com/colonel-byte/cargoship/issues/513)) ([bea8299](https://github.com/colonel-byte/cargoship/commit/bea8299a3c7a86f7fa6cc242371dd274d13b9e1a))
* **zarfmod:** answer Ansible as zarf_init and zarf_package_deploy ([#598](https://github.com/colonel-byte/cargoship/issues/598)) ([5b96891](https://github.com/colonel-byte/cargoship/commit/5b96891a98b0628e0b4de2c37a56d325ce02531b))


### Bug Fixes

* **distro:** refuse a downgrade before any phase writes to a host ([#607](https://github.com/colonel-byte/cargoship/issues/607)) ([9f66dda](https://github.com/colonel-byte/cargoship/commit/9f66dda354ae09b832ac1ec5e3b0c319b14955c3))


### Refactoring

* **cmd:** build the released binary from cmd/cargoship ([#596](https://github.com/colonel-byte/cargoship/issues/596)) ([8127dbe](https://github.com/colonel-byte/cargoship/commit/8127dbef8fcc558170ea706eee8e18b25d37d8ef))
* **containers:** base the ubi image on almalinux 10-base ([#593](https://github.com/colonel-byte/cargoship/issues/593)) ([e3b8574](https://github.com/colonel-byte/cargoship/commit/e3b85749acb4dd2e3f0aea547ad33b6c6d14abaa))
* **containers:** remove labels from docker files ([#594](https://github.com/colonel-byte/cargoship/issues/594)) ([abd7476](https://github.com/colonel-byte/cargoship/commit/abd747690b23cf17949228b1bad0e050c521569e))


### Documentation

* **zarf:** document the collection and record why it is a proof ([#604](https://github.com/colonel-byte/cargoship/issues/604)) ([77b526a](https://github.com/colonel-byte/cargoship/commit/77b526a0b67385de86d4c7d75020a613268df7f1))


### Miscellaneous

* **git:** mark every generated path linguist-generated ([#597](https://github.com/colonel-byte/cargoship/issues/597)) ([6a552e4](https://github.com/colonel-byte/cargoship/commit/6a552e4fbdb02b398fa458f5478d46ed558253fc))


### Build

* **deps:** bump github.com/andybalholm/brotli from 1.2.5 to 1.2.6 ([#612](https://github.com/colonel-byte/cargoship/issues/612)) ([27d3f41](https://github.com/colonel-byte/cargoship/commit/27d3f410e272a6f9fc244fe7eec1e1ab55fe8c23))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/internal from 1.12.0 to 1.13.0 ([#613](https://github.com/colonel-byte/cargoship/issues/613)) ([08dd9c6](https://github.com/colonel-byte/cargoship/commit/08dd9c6d31c891f64b5c37bcb7e5d1b2d6ab110d))
* **deps:** bump github.com/go-git/go-billy/v5 from 5.9.1 to 5.9.2 ([#591](https://github.com/colonel-byte/cargoship/issues/591)) ([89ae5ac](https://github.com/colonel-byte/cargoship/commit/89ae5aca7044cf3136f7603fe071cf1a8bd75398))
* **deps:** bump github.com/goccy/go-json from 0.11.1 to 0.11.2 ([#611](https://github.com/colonel-byte/cargoship/issues/611)) ([671a196](https://github.com/colonel-byte/cargoship/commit/671a1961c738683efea4baf431c3b054a7b4a6ad))
* **deps:** bump github.com/zarf-dev/zarf from 0.86.0 to 0.87.0 ([#615](https://github.com/colonel-byte/cargoship/issues/615)) ([85538ef](https://github.com/colonel-byte/cargoship/commit/85538ef4b6c86d7a12681977b36b820548ebac55))
* **deps:** bump go.opentelemetry.io/proto/otlp from 1.11.0 to 1.11.1 ([#614](https://github.com/colonel-byte/cargoship/issues/614)) ([84c19d0](https://github.com/colonel-byte/cargoship/commit/84c19d05fbc79bb8dd3346c7177ba376eeba45a9))
* **tofu:** add the provider binary and record where it lives ([#605](https://github.com/colonel-byte/cargoship/issues/605)) ([d7f6126](https://github.com/colonel-byte/cargoship/commit/d7f61260ba115a32b8f0cef64ed514381616ef0a))

## [0.29.0](https://github.com/colonel-byte/cargoship/compare/v0.28.2...v0.29.0) (2026-10-02)


### ⚠ BREAKING CHANGES

* remove 32bit support ([#590](https://github.com/colonel-byte/cargoship/issues/590))
* **reset:** remove the hosts, firewall, and fapolicyd flags it never read ([#573](https://github.com/colonel-byte/cargoship/issues/573))
* enable merge queue on main branch ([#552](https://github.com/colonel-byte/cargoship/issues/552))

### Features

* **create:** add --file-override to mirror file downloads ([#548](https://github.com/colonel-byte/cargoship/issues/548)) ([814694e](https://github.com/colonel-byte/cargoship/commit/814694e6fb5f4ebbb05f8cd1fe5011b6640f08c0))
* **create:** record per-file provenance for overridden downloads ([#549](https://github.com/colonel-byte/cargoship/issues/549)) ([ac27c42](https://github.com/colonel-byte/cargoship/commit/ac27c42f037bc7e2b92d0ce35e5826ff8823039c))
* **examples:** extract rke2 files straight from the release tarball ([#567](https://github.com/colonel-byte/cargoship/issues/567)) ([0423ca0](https://github.com/colonel-byte/cargoship/commit/0423ca087123349ecd30288da5945ad1437dae51))
* render containerd config and hosts.toml, import bundled images ([#510](https://github.com/colonel-byte/cargoship/issues/510)) ([0bf420e](https://github.com/colonel-byte/cargoship/commit/0bf420e5352b9a1f7e27698a3e9f0989460ecdf0))


### Bug Fixes

* **cmd:** check inputs before the --confirm gate and report each failure once ([#571](https://github.com/colonel-byte/cargoship/issues/571)) ([0b0f17f](https://github.com/colonel-byte/cargoship/commit/0b0f17f960298dbf94e40ec20b4dc84342504e00))
* **config:** expand a leading ~ in age identity and recipients file paths ([#586](https://github.com/colonel-byte/cargoship/issues/586)) ([931ed0a](https://github.com/colonel-byte/cargoship/commit/931ed0a57eaf8edcac3a94ffa3908d7050a945fe))
* **create:** validate extracted-file shasum, not the downloaded archive ([#566](https://github.com/colonel-byte/cargoship/issues/566)) ([7ce6811](https://github.com/colonel-byte/cargoship/commit/7ce68116b11d865e1276d6e77cc851567302c88c))
* **lang:** correct typos and miswording in command help and phase titles ([#575](https://github.com/colonel-byte/cargoship/issues/575)) ([7e3029b](https://github.com/colonel-byte/cargoship/commit/7e3029bdb93223a188d31132d16b1f78b71ce4ae))
* **reset:** remove the hosts, firewall, and fapolicyd flags it never read ([#573](https://github.com/colonel-byte/cargoship/issues/573)) ([2a3cf37](https://github.com/colonel-byte/cargoship/commit/2a3cf37eaf12dda145de3172fe8a5487c20d3123))


### Refactoring

* **cmd:** collapse the duplicate flag-name constants onto one each ([#574](https://github.com/colonel-byte/cargoship/issues/574)) ([7585b71](https://github.com/colonel-byte/cargoship/commit/7585b71986a02b4a6695889c8f3f62ae1d89eae6))
* **magefiles:** split large package files by topic ([#547](https://github.com/colonel-byte/cargoship/issues/547)) ([82ea3b4](https://github.com/colonel-byte/cargoship/commit/82ea3b488eb9937de7351303827b4f99aa4707df))
* **phase:** drop the unused InstallFapolicy phase ([#577](https://github.com/colonel-byte/cargoship/issues/577)) ([d90456b](https://github.com/colonel-byte/cargoship/commit/d90456b89eb43da6271c7d8dc008637a1e0b2ac9))


### Documentation

* **lang:** add long help for the core lifecycle and package commands ([#572](https://github.com/colonel-byte/cargoship/issues/572)) ([6e47965](https://github.com/colonel-byte/cargoship/commit/6e479651109d7a4bc42d9d42c2ea978910260b70))
* **readme:** add installation instructions and --confirm to the examples ([#570](https://github.com/colonel-byte/cargoship/issues/570)) ([69a763a](https://github.com/colonel-byte/cargoship/commit/69a763a2c8ee8d1b0184122d8ed5cefe3646fef5))


### Miscellaneous

* **engine:** update rke2 and k3s ([#563](https://github.com/colonel-byte/cargoship/issues/563)) ([26b1bd0](https://github.com/colonel-byte/cargoship/commit/26b1bd0c26573ed1731ede5a319f36815082140d))
* **examples:** generate new distro ([#564](https://github.com/colonel-byte/cargoship/issues/564)) ([cee3ea2](https://github.com/colonel-byte/cargoship/commit/cee3ea2fa71ec713ed4e0b3f12768e2917a04b80))
* **examples:** regenerate the rke2 packages from the new template ([#568](https://github.com/colonel-byte/cargoship/issues/568)) ([18969dd](https://github.com/colonel-byte/cargoship/commit/18969dd0b8a05dbf5084e466cd733c9fbc2bb6cd))


### CI/CD

* enable merge queue on main branch ([#552](https://github.com/colonel-byte/cargoship/issues/552)) ([3beec00](https://github.com/colonel-byte/cargoship/commit/3beec00dac3bf032753ec44d9d31cf785755b787))
* ignore crypto11 in Dependabot, its module path moved upstream ([#587](https://github.com/colonel-byte/cargoship/issues/587)) ([d5e37e7](https://github.com/colonel-byte/cargoship/commit/d5e37e700a5088f0e02c008e6e2e0384d20f94ec))
* **lint:** run golangci-lint at the version the hooks pin ([#551](https://github.com/colonel-byte/cargoship/issues/551)) ([ee97211](https://github.com/colonel-byte/cargoship/commit/ee97211e0f9079b3688983c727fe8c288418547c))
* re-work dependabot config ([#557](https://github.com/colonel-byte/cargoship/issues/557)) ([934972b](https://github.com/colonel-byte/cargoship/commit/934972b783fedb6194e62b8e54bd00e04f8cea65))
* remove 32bit support ([#590](https://github.com/colonel-byte/cargoship/issues/590)) ([d7a59b8](https://github.com/colonel-byte/cargoship/commit/d7a59b8b799f347744831a757fb084ef758ef42a))
* update Dependabot schedule to daily for gomod and pre-commit ([#578](https://github.com/colonel-byte/cargoship/issues/578)) ([8b2df63](https://github.com/colonel-byte/cargoship/commit/8b2df63f48cedf203a7054ad796373910760f739))


### Build

* **deps:** bump almalinux/10-base from `f110fee` to `ed618ca` in /containers/ansible ([#580](https://github.com/colonel-byte/cargoship/issues/580)) ([15c57d0](https://github.com/colonel-byte/cargoship/commit/15c57d092d9658d56b4246b48cc26e261e481ce6))
* **deps:** bump almalinux/10-minimal from `ee053be` to `1c0191d` in /containers/ubi ([#579](https://github.com/colonel-byte/cargoship/issues/579)) ([829a09e](https://github.com/colonel-byte/cargoship/commit/829a09e0351a2c57f2ebb68f8e91cb7ae1de0199))
* **deps:** bump github.com/Azure/azure-sdk-for-go/sdk/azcore from 1.23.1 to 1.23.2 ([#585](https://github.com/colonel-byte/cargoship/issues/585)) ([43b6dbd](https://github.com/colonel-byte/cargoship/commit/43b6dbdd3ef75ec512aefa33765b71095ca7a968))
* **deps:** bump github.com/AzureAD/microsoft-authentication-library-for-go from 1.10.0 to 1.10.1 ([#584](https://github.com/colonel-byte/cargoship/issues/584)) ([ff7f71b](https://github.com/colonel-byte/cargoship/commit/ff7f71bfdf35bbbd085eac7cc2fa0f00d4236bac))
* **deps:** bump github.com/buildkite/go-pipeline from 0.18.0 to 0.18.1 ([#581](https://github.com/colonel-byte/cargoship/issues/581)) ([4b13f5a](https://github.com/colonel-byte/cargoship/commit/4b13f5ab126aadb81723fef9ced7a48b727b9f3a))
* **deps:** bump github.com/docker/cli from 29.8.1+incompatible to 29.8.2+incompatible ([#555](https://github.com/colonel-byte/cargoship/issues/555)) ([2d580cf](https://github.com/colonel-byte/cargoship/commit/2d580cf2859c94f6ba94e631a068dbe2c072eb62))
* **deps:** bump github.com/go-openapi/jsonreference from 1.0.2 to 1.0.3 ([#562](https://github.com/colonel-byte/cargoship/issues/562)) ([559b1b1](https://github.com/colonel-byte/cargoship/commit/559b1b1cfedb67fc729b61ee1cec0c4206304569))
* **deps:** bump github.com/goccy/go-json from 0.10.6 to 0.11.1 ([#559](https://github.com/colonel-byte/cargoship/issues/559)) ([6e5d1de](https://github.com/colonel-byte/cargoship/commit/6e5d1deece392839c60ea27158fb9397400d680f))
* **deps:** bump github.com/googleapis/gax-go/v2 from 2.26.0 to 2.26.2 ([#558](https://github.com/colonel-byte/cargoship/issues/558)) ([42275b3](https://github.com/colonel-byte/cargoship/commit/42275b3094468dc35c4a0ba03f34f90c9ea50631))
* **deps:** bump github.com/grpc-ecosystem/grpc-gateway/v2 from 2.30.0 to 2.31.0 ([#560](https://github.com/colonel-byte/cargoship/issues/560)) ([6140c26](https://github.com/colonel-byte/cargoship/commit/6140c26daf83bdbce961320320226f8f696b5d34))
* **deps:** bump github.com/nao1215/markdown from 1.1.0 to 1.1.1 ([#561](https://github.com/colonel-byte/cargoship/issues/561)) ([d9683bd](https://github.com/colonel-byte/cargoship/commit/d9683bd647ece62ae63c0e3596194ae05c66c6c1))
* **deps:** bump github.com/pb33f/go-yaml from 0.1.0 to 0.1.1 ([#589](https://github.com/colonel-byte/cargoship/issues/589)) ([54a52da](https://github.com/colonel-byte/cargoship/commit/54a52dad409fdb2ba425ea0e853911fe8e0a6bae))
* **deps:** bump github.com/pb33f/ordered-map/v2 from 2.3.1 to 2.3.2 ([#582](https://github.com/colonel-byte/cargoship/issues/582)) ([5b0b1e2](https://github.com/colonel-byte/cargoship/commit/5b0b1e2d551013a40a89aa38080f3b662ebe27d0))
* **deps:** bump github.com/pierrec/lz4/v4 from 4.1.30 to 4.1.31 ([#583](https://github.com/colonel-byte/cargoship/issues/583)) ([ad1e0d0](https://github.com/colonel-byte/cargoship/commit/ad1e0d05b390344b4aa29ee6e1599dd96c99aaca))
* **deps:** bump sigs.k8s.io/kustomize/kyaml from 0.21.1 to 0.21.2 ([#588](https://github.com/colonel-byte/cargoship/issues/588)) ([70668f0](https://github.com/colonel-byte/cargoship/commit/70668f0383b25fd20be2ed13c9e61ccc4ba6f8e9))

## [0.28.2](https://github.com/colonel-byte/cargoship/compare/v0.28.1...v0.28.2) (2026-09-30)


### Features

* **install:** address issue when dnf pin is not present ([#543](https://github.com/colonel-byte/cargoship/issues/543)) ([d27943c](https://github.com/colonel-byte/cargoship/commit/d27943c1816b3324985f813b72d2bb554ea1f66e))


### Bug Fixes

* **gitattributes:** drop stale src/ prefix from the generated Go pattern ([#544](https://github.com/colonel-byte/cargoship/issues/544)) ([8241486](https://github.com/colonel-byte/cargoship/commit/824148639afe89b52a8ba3e99e9217c0220adefb))


### Documentation

* **agents:** symlink CLAUDE.md to AGENTS.md and warn on its root-only scope ([#545](https://github.com/colonel-byte/cargoship/issues/545)) ([09d5858](https://github.com/colonel-byte/cargoship/commit/09d5858c40fb33dc3ad09890765ae81ceabc48f8))


### Build

* **deps:** bump https://github.com/golangci/golangci-lint from v2.13.2 to 2.14.0 in the core group ([#541](https://github.com/colonel-byte/cargoship/issues/541)) ([4328aab](https://github.com/colonel-byte/cargoship/commit/4328aab4c822632b2dd8625403da34a2c18c67eb))

## [0.28.1](https://github.com/colonel-byte/cargoship/compare/v0.28.0...v0.28.1) (2026-09-30)


### Features

* **drift:** move files around to make sense ([#540](https://github.com/colonel-byte/cargoship/issues/540)) ([098ac1b](https://github.com/colonel-byte/cargoship/commit/098ac1b109ec5accc5e905e84bacf6dd5fed9880))
* install and pin upstream kubeadm packages ([#509](https://github.com/colonel-byte/cargoship/issues/509)) ([dbe72cb](https://github.com/colonel-byte/cargoship/commit/dbe72cb9495912dc01c45732a7cf311d4e910805))


### Documentation

* **agent:** add Go test formatting rule and align repo with it ([#534](https://github.com/colonel-byte/cargoship/issues/534)) ([9d3e246](https://github.com/colonel-byte/cargoship/commit/9d3e2465d42ccca89c0f564763d5968e985dfa1e))


### CI/CD

* **examples:** include version for upstream ([#536](https://github.com/colonel-byte/cargoship/issues/536)) ([6468cbf](https://github.com/colonel-byte/cargoship/commit/6468cbf55232a57ac2a1ae6796bf8db080ca3a49))
* **examples:** update versions ([#537](https://github.com/colonel-byte/cargoship/issues/537)) ([dd0959b](https://github.com/colonel-byte/cargoship/commit/dd0959b821ca42265dbf71f609c866f0382a1fa8))
* **releaser:** update config to address build issues ([#539](https://github.com/colonel-byte/cargoship/issues/539)) ([10ef7cc](https://github.com/colonel-byte/cargoship/commit/10ef7ccf562f02aa3ebaff5813fb5fd873f56906))


### Build

* **deps:** bump github.com/ProtonMail/go-crypto from 1.5.1 to 1.5.2 ([#532](https://github.com/colonel-byte/cargoship/issues/532)) ([0696e8a](https://github.com/colonel-byte/cargoship/commit/0696e8a60d33827d10f0ecfd444874fc643537ed))
* **deps:** bump the core group with 3 updates ([#533](https://github.com/colonel-byte/cargoship/issues/533)) ([11c1e7f](https://github.com/colonel-byte/cargoship/commit/11c1e7f2a829041e228bc3155fdab634fea328d1))
* **deps:** bump the cosign group with 15 updates ([#529](https://github.com/colonel-byte/cargoship/issues/529)) ([634975a](https://github.com/colonel-byte/cargoship/commit/634975a82d3766d2b6c372f19a64d6597d07d2a6))
* **deps:** bump the k8s group with 7 updates ([#528](https://github.com/colonel-byte/cargoship/issues/528)) ([f203186](https://github.com/colonel-byte/cargoship/commit/f203186fc286b5987174df15c2baaa8a772a69f3))
* **deps:** bump the misc group with 19 updates ([#530](https://github.com/colonel-byte/cargoship/issues/530)) ([fd2cfca](https://github.com/colonel-byte/cargoship/commit/fd2cfcaf96666ce54561dc087d96b44f0c2ffbe3))

## [0.28.0](https://github.com/colonel-byte/cargoship/compare/v0.27.0...v0.28.0) (2026-09-27)


### ⚠ BREAKING CHANGES

* move src/ contents to repo root ([#503](https://github.com/colonel-byte/cargoship/issues/503))
* update to v2 rig ([#214](https://github.com/colonel-byte/cargoship/issues/214))

### Features

* add k3s single-controller topology for e2e-cluster CI ([#504](https://github.com/colonel-byte/cargoship/issues/504)) ([f95b31b](https://github.com/colonel-byte/cargoship/commit/f95b31b08b0dcb930fe41b18b4261fc21cd348f9))
* finish the apply walk, from the engine config to disconnect ([#273](https://github.com/colonel-byte/cargoship/issues/273)) ([8f4830c](https://github.com/colonel-byte/cargoship/commit/8f4830c7ab17706221df2ab6133abccdbaea0285))
* generate example/upstream/distro.yaml instead of hand-writing it ([#519](https://github.com/colonel-byte/cargoship/issues/519)) ([853f22d](https://github.com/colonel-byte/cargoship/commit/853f22d1cf389346507d4829a87fd65b2c4b95ff))
* register upstream (kubeadm) distro type ([#508](https://github.com/colonel-byte/cargoship/issues/508)) ([8934c6d](https://github.com/colonel-byte/cargoship/commit/8934c6d7f9c3ed9753f008af45e12c3fcefea223))
* tear the distro back off the cluster at the end of the run ([#276](https://github.com/colonel-byte/cargoship/issues/276)) ([2d67c45](https://github.com/colonel-byte/cargoship/commit/2d67c452dbe02f9b01506d29edbb690ad429aaab))
* update to v2 rig ([#214](https://github.com/colonel-byte/cargoship/issues/214)) ([b7c5440](https://github.com/colonel-byte/cargoship/commit/b7c54404bc323b4ba5c3b14d8cef7d39a69d22ca))
* walk the apply phases a second time against the installed cluster ([#274](https://github.com/colonel-byte/cargoship/issues/274)) ([1f04e4e](https://github.com/colonel-byte/cargoship/commit/1f04e4ed6324164e7b0a1a50411585d5f09f9a60))
* walk the phases a third time to upgrade the installed cluster ([#275](https://github.com/colonel-byte/cargoship/issues/275)) ([c13eaa3](https://github.com/colonel-byte/cargoship/commit/c13eaa329e2c92444fe9100ed0072ba2894ca3be))


### Bug Fixes

* mark engine populated only when a phase actually uploaded files ([#502](https://github.com/colonel-byte/cargoship/issues/502)) ([9e78c0d](https://github.com/colonel-byte/cargoship/commit/9e78c0d0b93de68204430ee188774aaa2ca526c1))


### Refactoring

* move src/ contents to repo root ([#503](https://github.com/colonel-byte/cargoship/issues/503)) ([cdf9b5f](https://github.com/colonel-byte/cargoship/commit/cdf9b5f298892ee45d96d54ae0fc83d9c79e5205))
* move test/ out of src/ and consolidate shared internal/ packages ([#495](https://github.com/colonel-byte/cargoship/issues/495)) ([cd771c4](https://github.com/colonel-byte/cargoship/commit/cd771c4c8a95a2626308716ecc09aea9a1aee841))


### Documentation

* add src/fuzz AGENTS.md and rename FuzzParseRecipient to avoid -fuzz ambiguity ([#500](https://github.com/colonel-byte/cargoship/issues/500)) ([970d154](https://github.com/colonel-byte/cargoship/commit/970d154534efeb2d2c54bc0cb213959d85aea91b))
* **agent:** require pre-commit before commit, drop em dash ([#523](https://github.com/colonel-byte/cargoship/issues/523)) ([458cc4d](https://github.com/colonel-byte/cargoship/commit/458cc4d8b2b0e3b46ad319480535e3aa30158c92))
* ai disclosure ([#496](https://github.com/colonel-byte/cargoship/issues/496)) ([770b931](https://github.com/colonel-byte/cargoship/commit/770b931e38bae7343c2a16517962a59123662ca0))
* generate godoc and schema reference pages ([#524](https://github.com/colonel-byte/cargoship/issues/524)) ([157ab95](https://github.com/colonel-byte/cargoship/commit/157ab95031db179949ff03434c7edcbdbd34f2a0))
* **security:** annotate Binary-Artifacts scorecard finding ([#491](https://github.com/colonel-byte/cargoship/issues/491)) ([705db3f](https://github.com/colonel-byte/cargoship/commit/705db3f8d1e4e3eac7885655815af9694b9cdbc1))
* **workflows:** add per-workflow explanations under docs/workflows ([#525](https://github.com/colonel-byte/cargoship/issues/525)) ([d4467af](https://github.com/colonel-byte/cargoship/commit/d4467af21eaf772431540dad78c2ed7041439c67))


### Miscellaneous

* **deps:** update Kubernetes upstream pin in thirdparty-src/pins.json ([#526](https://github.com/colonel-byte/cargoship/issues/526)) ([e85c04d](https://github.com/colonel-byte/cargoship/commit/e85c04dc4d572e98873f26d2bb71ce00380df263))
* regenerate example/upstream from the new generator ([#520](https://github.com/colonel-byte/cargoship/issues/520)) ([b4ac7c4](https://github.com/colonel-byte/cargoship/commit/b4ac7c49828c5616621bde48e397fe5ab8c3a2e9))


### CI/CD

* **fuzz:** address found error in parser ([#506](https://github.com/colonel-byte/cargoship/issues/506)) ([a41ca5f](https://github.com/colonel-byte/cargoship/commit/a41ca5fd7b20c7a799c394c0b7d60480644af3b8))
* publish artifacts on regular basis ([#445](https://github.com/colonel-byte/cargoship/issues/445)) ([89085d7](https://github.com/colonel-byte/cargoship/commit/89085d78629533be47af69ddbca8ea0b700af079))
* test-build container images on dependabot docker bumps ([#499](https://github.com/colonel-byte/cargoship/issues/499)) ([a76827f](https://github.com/colonel-byte/cargoship/commit/a76827fd0792c649f36d4f5ea1cc3d8aaa6b0567))


### Build

* **deps:** bump chainguard/cgr.dev/chainguard/static from `90b7f22` to `a6d1bbf` ([#490](https://github.com/colonel-byte/cargoship/issues/490)) ([b547eae](https://github.com/colonel-byte/cargoship/commit/b547eaef57371719c48acd2ec48eb04b091c1fcb))
* **deps:** bump chainguard/cgr.dev/chainguard/static from `a6d1bbf` to `f2787f1` ([#497](https://github.com/colonel-byte/cargoship/issues/497)) ([c25c5e8](https://github.com/colonel-byte/cargoship/commit/c25c5e858b2e2a69288d6c705da309fb0f90950e))
* **deps:** bump github.com/containerd/containerd/v2 from 2.4.0 to 2.4.1 ([#507](https://github.com/colonel-byte/cargoship/issues/507)) ([d0e9b6c](https://github.com/colonel-byte/cargoship/commit/d0e9b6c858880d61bcea220cf5feef9622087456))
* **deps:** bump k8s.io/streaming from 0.37.0 to 0.37.1 in the k8s group ([#492](https://github.com/colonel-byte/cargoship/issues/492)) ([b78c39e](https://github.com/colonel-byte/cargoship/commit/b78c39ef0b87329f5f9add4845624387ca8b8eb9))
* **deps:** bump the golang group with 2 updates ([#493](https://github.com/colonel-byte/cargoship/issues/493)) ([24a532c](https://github.com/colonel-byte/cargoship/commit/24a532c94f37fbe2cc5622aa06fce06d7fb00baf))
* **deps:** bump the misc group with 5 updates ([#494](https://github.com/colonel-byte/cargoship/issues/494)) ([e9f76d2](https://github.com/colonel-byte/cargoship/commit/e9f76d21bd4c21aef0089b624986acd6c1d185f5))

## [0.27.0](https://github.com/colonel-byte/cargoship/compare/v0.26.2...v0.27.0) (2026-09-24)


### ⚠ BREAKING CHANGES

* **release:** add windows support ([#487](https://github.com/colonel-byte/cargoship/issues/487))

### Documentation

* address some drift ([#486](https://github.com/colonel-byte/cargoship/issues/486)) ([093b943](https://github.com/colonel-byte/cargoship/commit/093b943a18f6f8b0ca5a86548f59501d665a7e8a))


### CI/CD

* **release:** add windows support ([#487](https://github.com/colonel-byte/cargoship/issues/487)) ([b80834d](https://github.com/colonel-byte/cargoship/commit/b80834d56607079d2d638fa14f3147021e773839))

## [0.26.2](https://github.com/colonel-byte/cargoship/compare/v0.26.1...v0.26.2) (2026-09-23)


### Documentation

* **ansible:** declare the module and role interfaces in the collection ([#481](https://github.com/colonel-byte/cargoship/issues/481)) ([c4437fe](https://github.com/colonel-byte/cargoship/commit/c4437fe9c8ebb7f1dcb8830253c0367140ee2449))
* **ansible:** generate the collection reference pages ([#482](https://github.com/colonel-byte/cargoship/issues/482)) ([d53be49](https://github.com/colonel-byte/cargoship/commit/d53be499eef7737ff9ebacc3cb4811182c988866))
* fix drift for new features ([#479](https://github.com/colonel-byte/cargoship/issues/479)) ([060493c](https://github.com/colonel-byte/cargoship/commit/060493c9572ad1a87db4892f631c93103079a3b2))
* generate the book's front matter from README.md and SECURITY.md ([#484](https://github.com/colonel-byte/cargoship/issues/484)) ([6e77cef](https://github.com/colonel-byte/cargoship/commit/6e77cef3ba1eb931ea7499c56d2a09d1a82a8787))


### CI/CD

* **actions:** address some issues with score-card ([#485](https://github.com/colonel-byte/cargoship/issues/485)) ([c57d82d](https://github.com/colonel-byte/cargoship/commit/c57d82d34b6a6bad8ea949791532c2657a6bf793))
* **deps:** add workflow for adding back osv-scanned toml ([#480](https://github.com/colonel-byte/cargoship/issues/480)) ([8286777](https://github.com/colonel-byte/cargoship/commit/8286777566c25592539629ba7e13a2cae27cdf20))
* modify Cosign verification steps in .goreleaser.yaml ([#477](https://github.com/colonel-byte/cargoship/issues/477)) ([efbf83d](https://github.com/colonel-byte/cargoship/commit/efbf83d388c0830b12376092ce57c46b9db12cf1))

## [0.26.1](https://github.com/colonel-byte/cargoship/compare/v0.26.0...v0.26.1) (2026-09-22)


### Features

* **cli:** add flag for overriding version ([#469](https://github.com/colonel-byte/cargoship/issues/469)) ([472b4b2](https://github.com/colonel-byte/cargoship/commit/472b4b28c64e6e34baa2f0e277ff1cd5723b744b))
* **example:** allow overriding pod sec ([#470](https://github.com/colonel-byte/cargoship/issues/470)) ([9055c02](https://github.com/colonel-byte/cargoship/commit/9055c02843f68821a5601ac9097a40d0cdab5944))
* **examples:** update pod sec overrides ([#471](https://github.com/colonel-byte/cargoship/issues/471)) ([42412ec](https://github.com/colonel-byte/cargoship/commit/42412ec53de9a1bf4ca1edb54837d7e0c17fc2f9))


### Miscellaneous

* **deps:** update shadow utils 4.15.0-11.el10 ([#476](https://github.com/colonel-byte/cargoship/issues/476)) ([089b468](https://github.com/colonel-byte/cargoship/commit/089b468e4a56afeba7380db518af089fbb001b1b))


### CI/CD

* **actions:** fix look up ([#474](https://github.com/colonel-byte/cargoship/issues/474)) ([c02d2db](https://github.com/colonel-byte/cargoship/commit/c02d2db069a6ca84be2c9edfdafcb47a97703deb))
* **container:** pin dnf packages ([#468](https://github.com/colonel-byte/cargoship/issues/468)) ([259f717](https://github.com/colonel-byte/cargoship/commit/259f717ce3c605cb7fd5408d1bc0a5cdc58d2079))
* **pin:** update issue search ([#473](https://github.com/colonel-byte/cargoship/issues/473)) ([01e35fd](https://github.com/colonel-byte/cargoship/commit/01e35fd93a8d1c1fcf198ef9af1709f3fb585855))


### Build

* **deps:** bump github.com/ulikunitz/xz from 0.5.16 to 0.5.17 in the misc group ([#465](https://github.com/colonel-byte/cargoship/issues/465)) ([b00556d](https://github.com/colonel-byte/cargoship/commit/b00556d59fdb203c3c5c08f7346301487cf3262e))
* **deps:** bump the cosign group with 2 updates ([#464](https://github.com/colonel-byte/cargoship/issues/464)) ([7963065](https://github.com/colonel-byte/cargoship/commit/79630658b6dd5a9d8d71bd5c67bce861f2792049))

## [0.26.0](https://github.com/colonel-byte/cargoship/compare/v0.25.0...v0.26.0) (2026-09-22)


### ⚠ BREAKING CHANGES

* address various unsafe repo settings ([#446](https://github.com/colonel-byte/cargoship/issues/446))

### Features

* **ansible:** add container to goreleaser ([#456](https://github.com/colonel-byte/cargoship/issues/456)) ([25667e2](https://github.com/colonel-byte/cargoship/commit/25667e2ac09563d97620a4b6b633afead9540457))
* **ansible:** add heartbeat to ansible logs ([#458](https://github.com/colonel-byte/cargoship/issues/458)) ([7998f65](https://github.com/colonel-byte/cargoship/commit/7998f65c0144b0279e1a88a2217d5fdf044b5944))
* **ansible:** add the apply, prepare, reset and kube-config modules ([#433](https://github.com/colonel-byte/cargoship/issues/433)) ([f611cfb](https://github.com/colonel-byte/cargoship/commit/f611cfbc8abcf891124572815aaf0228a6d4353b))
* **ansible:** build and publish the collection with the release ([#434](https://github.com/colonel-byte/cargoship/issues/434)) ([ec48f76](https://github.com/colonel-byte/cargoship/commit/ec48f76d5a2eeeecef177f00e802618aea5d18cd))
* **ansible:** expand flags passed in from ansible ([#459](https://github.com/colonel-byte/cargoship/issues/459)) ([a6fa3f3](https://github.com/colonel-byte/cargoship/commit/a6fa3f31a7511896bd6492bec7c87d483e0b00a2))
* **ansible:** generate a cluster inventory from an Ansible inventory ([#429](https://github.com/colonel-byte/cargoship/issues/429)) ([46f6de8](https://github.com/colonel-byte/cargoship/commit/46f6de80b89a5c22c8c4cc095054ee645ecae9d3))
* **ansible:** report changed from what the phases did ([#432](https://github.com/colonel-byte/cargoship/issues/432)) ([732df4e](https://github.com/colonel-byte/cargoship/commit/732df4edef5c379aae87bb7090fba7cb0d36011e))
* **ansible:** run the cargoship binary as an Ansible module ([#430](https://github.com/colonel-byte/cargoship/issues/430)) ([95763f9](https://github.com/colonel-byte/cargoship/commit/95763f9b906ef160755957cea0f249e242f724bf))
* **cli:** loosen check on registry mismatch when encrypted ([#460](https://github.com/colonel-byte/cargoship/issues/460)) ([4e59787](https://github.com/colonel-byte/cargoship/commit/4e59787246dd8c582384dbbc71757e8570a49533))
* **fuzz:** add ansible ([#436](https://github.com/colonel-byte/cargoship/issues/436)) ([cbcf7c5](https://github.com/colonel-byte/cargoship/commit/cbcf7c59e8e9cadbb1475115d3f2f5b869c1ebdc))
* **release:** add rpm, deb, and apk signing ([#461](https://github.com/colonel-byte/cargoship/issues/461)) ([7c58b2c](https://github.com/colonel-byte/cargoship/commit/7c58b2c7f77a567fe8b3bc56ca9f4d3bc8be40be))


### Bug Fixes

* **clustercfg:** correct six YAML splice defects ([#438](https://github.com/colonel-byte/cargoship/issues/438)) ([f2f0730](https://github.com/colonel-byte/cargoship/commit/f2f07302fad3c04ac01f0b5f9671a5049b110749))


### Documentation

* add ideas for inventory from-x ([#437](https://github.com/colonel-byte/cargoship/issues/437)) ([0707742](https://github.com/colonel-byte/cargoship/commit/070774254ca08b05288919d84e74e2bb426ef0ab))
* **agent:** refine pr description ([#440](https://github.com/colonel-byte/cargoship/issues/440)) ([9d5c4d6](https://github.com/colonel-byte/cargoship/commit/9d5c4d6b2d3de698b5b49b4e626952830d16b0d6))
* **agent:** update docs folder agent ([#441](https://github.com/colonel-byte/cargoship/issues/441)) ([7017588](https://github.com/colonel-byte/cargoship/commit/7017588f1ac944263630a942582e103395124f81))
* **ansible:** readme's and examples ([#462](https://github.com/colonel-byte/cargoship/issues/462)) ([ec651cb](https://github.com/colonel-byte/cargoship/commit/ec651cb28acad96bb87bfd72ba5b77d8e1bd3d9a))
* security md ([#444](https://github.com/colonel-byte/cargoship/issues/444)) ([aca4a58](https://github.com/colonel-byte/cargoship/commit/aca4a58794fe67479ea7649c3ac11f18194c27cc))


### CI/CD

* add openssf score card run ([#443](https://github.com/colonel-byte/cargoship/issues/443)) ([83f657c](https://github.com/colonel-byte/cargoship/commit/83f657cc62af7a61e5825d127e135a1aa92f6f98))
* address various unsafe repo settings ([#446](https://github.com/colonel-byte/cargoship/issues/446)) ([d487baa](https://github.com/colonel-byte/cargoship/commit/d487baa462047edffedc5b3aed53fd072f4b88ad))
* **ansible:** add version checking ([#455](https://github.com/colonel-byte/cargoship/issues/455)) ([d198d4b](https://github.com/colonel-byte/cargoship/commit/d198d4b3e9cc018080ef98ec36f47056ab254870))
* **codeql:** add advanced setup for codeql ([#428](https://github.com/colonel-byte/cargoship/issues/428)) ([b9134df](https://github.com/colonel-byte/cargoship/commit/b9134dfca3416119454d4ff9ac0a79162273817d))
* **e2e:** add ansible tests ([#435](https://github.com/colonel-byte/cargoship/issues/435)) ([f2acff9](https://github.com/colonel-byte/cargoship/commit/f2acff9b2f15ceb812517e389f6a829a4d76a96e))
* **flow:** add check for image drift in docker files ([#442](https://github.com/colonel-byte/cargoship/issues/442)) ([22d8106](https://github.com/colonel-byte/cargoship/commit/22d810658ea7c25c190bf68587981562b94cb6ae))
* **mage:** expose osv overrides ([#463](https://github.com/colonel-byte/cargoship/issues/463)) ([7838fd9](https://github.com/colonel-byte/cargoship/commit/7838fd9292579da6e1460fbeb62a294d30e293ee))
* **vendor:** stop scoring vendored JavaScript and Python as cargoship vulns ([#447](https://github.com/colonel-byte/cargoship/issues/447)) ([d757666](https://github.com/colonel-byte/cargoship/commit/d757666d4179529dee89b883f8c9ca969890d842))


### Build

* **deps:** bump github.com/docker/cli from 29.8.0 to 29.8.1 ([#451](https://github.com/colonel-byte/cargoship/issues/451)) ([54c34a2](https://github.com/colonel-byte/cargoship/commit/54c34a29ab0fa8915ca4ec0aa440b852f0883b1a))
* **deps:** bump github.com/zarf-dev/zarf from 0.85.0 to 0.86.0 in the zarf group ([#449](https://github.com/colonel-byte/cargoship/issues/449)) ([ee26849](https://github.com/colonel-byte/cargoship/commit/ee26849a9b715ab4348ad23836d91bb1328eaa76))
* **deps:** bump library/alpine from `28bd5fe` to `294b683` in /containers/base ([#466](https://github.com/colonel-byte/cargoship/issues/466)) ([17025c5](https://github.com/colonel-byte/cargoship/commit/17025c5d2968f4909dcc90aa831f27899280e3d4))
* **deps:** bump the core group with 2 updates ([#425](https://github.com/colonel-byte/cargoship/issues/425)) ([d7cfa2f](https://github.com/colonel-byte/cargoship/commit/d7cfa2f89c53909d95b30ce8a71e8bbd334811d0))
* **deps:** bump the core group with 3 updates ([#452](https://github.com/colonel-byte/cargoship/issues/452)) ([85bcdf8](https://github.com/colonel-byte/cargoship/commit/85bcdf87756b1e99088cded5b672040901497f3f))
* **deps:** bump the cosign group with 10 updates ([#453](https://github.com/colonel-byte/cargoship/issues/453)) ([03eaa90](https://github.com/colonel-byte/cargoship/commit/03eaa90fc082584a5bbf608cc82b2ec9884eed89))
* **deps:** bump the golang group with 2 updates ([#450](https://github.com/colonel-byte/cargoship/issues/450)) ([0c68c6a](https://github.com/colonel-byte/cargoship/commit/0c68c6a8f33f298f073a06b36aa7f370f45e0959))
* **deps:** bump the misc group with 13 updates ([#454](https://github.com/colonel-byte/cargoship/issues/454)) ([8f4b952](https://github.com/colonel-byte/cargoship/commit/8f4b9529bd6e7cd76d20e14022cb6a9ad9eaaafd))
* **deps:** bump ubi9/ubi-minimal from `7b8e25a` to `984df0a` ([#448](https://github.com/colonel-byte/cargoship/issues/448)) ([fdcd56c](https://github.com/colonel-byte/cargoship/commit/fdcd56c6145cb43a868c1539b92f0eb951a9620d))

## [0.25.0](https://github.com/colonel-byte/cargoship/compare/v0.24.0...v0.25.0) (2026-09-18)


### ⚠ BREAKING CHANGES

* **dagger:** remove dagger config ([#419](https://github.com/colonel-byte/cargoship/issues/419))

### Features

* **vault:** add age receipts ([#424](https://github.com/colonel-byte/cargoship/issues/424)) ([1d814ee](https://github.com/colonel-byte/cargoship/commit/1d814ee6033ec80947042b33c11c64a7e5a51e43))


### Bug Fixes

* **clustercfg:** stop corrupting flow mappings and CRLF documents ([#422](https://github.com/colonel-byte/cargoship/issues/422)) ([687baea](https://github.com/colonel-byte/cargoship/commit/687baea02af045c653b33a84bbe4a512ade40650))


### Documentation

* **github:** add AGENTS.md for pull request descriptions ([#423](https://github.com/colonel-byte/cargoship/issues/423)) ([083794e](https://github.com/colonel-byte/cargoship/commit/083794e2b6487cc1afb5a6cc29b43db67c6bc9b0))


### CI/CD

* **dagger:** remove dagger config ([#419](https://github.com/colonel-byte/cargoship/issues/419)) ([fb5be40](https://github.com/colonel-byte/cargoship/commit/fb5be4031933b1fe19e360c63f264ec241f5dabb))
* **fuzzing:** testing ([#421](https://github.com/colonel-byte/cargoship/issues/421)) ([8d8eeff](https://github.com/colonel-byte/cargoship/commit/8d8eeffaf5e0ea39c425ae82bf3766384d3f4218))

## [0.24.0](https://github.com/colonel-byte/cargoship/compare/v0.23.0...v0.24.0) (2026-09-17)


### ⚠ BREAKING CHANGES

* **cli:** add validate command ([#417](https://github.com/colonel-byte/cargoship/issues/417))
* **schema:** generate schema file ([#416](https://github.com/colonel-byte/cargoship/issues/416))

### Features

* **assemble:** resolve values before the build runs ([#403](https://github.com/colonel-byte/cargoship/issues/403)) ([8c62cb5](https://github.com/colonel-byte/cargoship/commit/8c62cb5aa36318f4bac81e0cc8dce8d259fba8df))
* **cli:** add validate command ([#417](https://github.com/colonel-byte/cargoship/issues/417)) ([d0ca618](https://github.com/colonel-byte/cargoship/commit/d0ca61866d5b121935f46b38add40d7e978e3f78))
* **engine-config-sync:** report the files written in place ([#405](https://github.com/colonel-byte/cargoship/issues/405)) ([c52caef](https://github.com/colonel-byte/cargoship/commit/c52caeffc081bd3b811f08ca7b2229ea1c0eadfb))
* **engineconfig:** validate disable values against generated addon lists ([#409](https://github.com/colonel-byte/cargoship/issues/409)) ([9947469](https://github.com/colonel-byte/cargoship/commit/994746920f1c50c8fb8fc85cfeff9fd661e3c91f))
* **examples:** give the example packages values files and schemas ([#401](https://github.com/colonel-byte/cargoship/issues/401)) ([a6ec737](https://github.com/colonel-byte/cargoship/commit/a6ec7373db841096424cdda5c5c3198cbfa52a4b))
* **examples:** show values templating, and document it ([#406](https://github.com/colonel-byte/cargoship/issues/406)) ([129b4ef](https://github.com/colonel-byte/cargoship/commit/129b4ef63d3911d93810f2e21fc4ad313e99dfc8))
* **helmvalues:** add Helm-style value templating and values plumbing ([#400](https://github.com/colonel-byte/cargoship/issues/400)) ([a74a2af](https://github.com/colonel-byte/cargoship/commit/a74a2af721a322943d43acdee14dc50d8e2edf2d))
* **helmvalues:** add the Helm serialization functions sprig lacks ([#402](https://github.com/colonel-byte/cargoship/issues/402)) ([adafd63](https://github.com/colonel-byte/cargoship/commit/adafd63aafc3155c66a6e1891d5d5e0172b4f969))
* refine schema more ([#415](https://github.com/colonel-byte/cargoship/issues/415)) ([459ba17](https://github.com/colonel-byte/cargoship/commit/459ba17e03389279b85d25a45ca2b89484e77631))
* **schema:** generate schema file ([#416](https://github.com/colonel-byte/cargoship/issues/416)) ([b20df28](https://github.com/colonel-byte/cargoship/commit/b20df28fe486db5a9ba7b3fe15a9b28272c92e6e))
* **values:** disable bundled engine addons from the inventory ([#408](https://github.com/colonel-byte/cargoship/issues/408)) ([92c9ba5](https://github.com/colonel-byte/cargoship/commit/92c9ba5f6a33c190cf7575f89c7e333d59dd7b5e))
* **values:** render the engine configuration and templated files at … ([#404](https://github.com/colonel-byte/cargoship/issues/404)) ([0545780](https://github.com/colonel-byte/cargoship/commit/05457801ced792e2f30a4d0faf027da08f1008cb))


### CI/CD

* **example:** add schema support in-editor ([#414](https://github.com/colonel-byte/cargoship/issues/414)) ([47443df](https://github.com/colonel-byte/cargoship/commit/47443dff9f75fc028ce9f6816173a4de5bad2754))
* **example:** expand packages ([#413](https://github.com/colonel-byte/cargoship/issues/413)) ([4bcb523](https://github.com/colonel-byte/cargoship/commit/4bcb52331d56d6f1425a31712eb74b9bde440202))
* **example:** generate all examples ([#412](https://github.com/colonel-byte/cargoship/issues/412)) ([4326533](https://github.com/colonel-byte/cargoship/commit/4326533f3922c4a9bfd4132e9edd7290f6ec57b1))


### Build

* **deps:** bump chainguard/cgr.dev/chainguard/static from `fa805e7` to `90b7f22` ([#411](https://github.com/colonel-byte/cargoship/issues/411)) ([902711a](https://github.com/colonel-byte/cargoship/commit/902711ac30eddeac653cc184db532c7adfaa77d1))

## [0.23.0](https://github.com/colonel-byte/cargoship/compare/v0.22.1...v0.23.0) (2026-09-16)


### ⚠ BREAKING CHANGES

* change base image for non-ubi image ([#399](https://github.com/colonel-byte/cargoship/issues/399))

### Features

* **cluster:** accept SSH keys as age keys ([#391](https://github.com/colonel-byte/cargoship/issues/391)) ([1323ef9](https://github.com/colonel-byte/cargoship/commit/1323ef946c2e4b2897c279efdf2de7904ca5f77e))
* **clustercfg:** report registry credentials encrypt-file unchanged ([#387](https://github.com/colonel-byte/cargoship/issues/387)) ([b850c09](https://github.com/colonel-byte/cargoship/commit/b850c0946bb958e7273733a5bb866d8516d96611))
* detect a host removed from the config ([#340](https://github.com/colonel-byte/cargoship/issues/340)) ([89278c0](https://github.com/colonel-byte/cargoship/commit/89278c0bd84c7c48750cc5195b93182920aedd25))
* **distrocfg:** record installed distro release metadata on hosts ([#378](https://github.com/colonel-byte/cargoship/issues/378)) ([6a15aac](https://github.com/colonel-byte/cargoship/commit/6a15aac77a21a59fbd75425ecf1df04bec8fd455))
* **engineconfig:** add k3s and rke2 v1.37 generated engine config ([#377](https://github.com/colonel-byte/cargoship/issues/377)) ([2a2ffdc](https://github.com/colonel-byte/cargoship/commit/2a2ffdcec105c0af22990ab4e6341f77ff3d42e8))
* **utils:** add DownloadToCache helper ([#379](https://github.com/colonel-byte/cargoship/issues/379)) ([fa4b120](https://github.com/colonel-byte/cargoship/commit/fa4b12023e422995a0be02c3c527b89e712cd8bc))
* **vault:** support age alongside ansible vault ([#386](https://github.com/colonel-byte/cargoship/issues/386)) ([d838275](https://github.com/colonel-byte/cargoship/commit/d838275f1976736ba1a62d057e70a02c1d829958))
* **vault:** vendor age-keygen ([#389](https://github.com/colonel-byte/cargoship/issues/389)) ([4efb76c](https://github.com/colonel-byte/cargoship/commit/4efb76cbf73fd041d6674916552ce35b3382eea3))


### Miscellaneous

* **examples:** cache downloaded release asset lists ([#376](https://github.com/colonel-byte/cargoship/issues/376)) ([a8a04d1](https://github.com/colonel-byte/cargoship/commit/a8a04d1c42bf945a0f4008519688fecb1ff6c8c5))


### CI/CD

* **action:** disable require main pr check ([#390](https://github.com/colonel-byte/cargoship/issues/390)) ([a6502d2](https://github.com/colonel-byte/cargoship/commit/a6502d2d44cecdf6c08db65d420d662b93551994))
* add language_version tied to go.mod ([#375](https://github.com/colonel-byte/cargoship/issues/375)) ([6c191c5](https://github.com/colonel-byte/cargoship/commit/6c191c5e90be4c36bf3953dc812e79aea693801a))
* change base image for non-ubi image ([#399](https://github.com/colonel-byte/cargoship/issues/399)) ([4d9f93a](https://github.com/colonel-byte/cargoship/commit/4d9f93a8261474266deaa7f138453df7087b7835))
* **dependabot:** add docker registry auth ([#395](https://github.com/colonel-byte/cargoship/issues/395)) ([30c4623](https://github.com/colonel-byte/cargoship/commit/30c462306750177ffd7a350a3a1fc4bd4ba5a31b))
* **dependabot:** add registry1 auth ([#398](https://github.com/colonel-byte/cargoship/issues/398)) ([863afa8](https://github.com/colonel-byte/cargoship/commit/863afa85830258c07e57c4f9331cbed826fc0179))


### Build

* **deps:** bump sigs.k8s.io/controller-runtime from 0.25.0 to 0.25.1 ([#396](https://github.com/colonel-byte/cargoship/issues/396)) ([2a24295](https://github.com/colonel-byte/cargoship/commit/2a24295f7d659776a5790dc6084f918f996a538a))
* **deps:** bump the misc group across 1 directory with 2 updates ([#397](https://github.com/colonel-byte/cargoship/issues/397)) ([8b57a7e](https://github.com/colonel-byte/cargoship/commit/8b57a7e0aa36cf9b855a7354347d0eb6a9c66a04))
* **deps:** bump ubi9/ubi-minimal from `186a94b` to `e5161a7` ([#381](https://github.com/colonel-byte/cargoship/issues/381)) ([4811f95](https://github.com/colonel-byte/cargoship/commit/4811f95af6ba39b77fde86f64c7d308d59f9a689))
* **deps:** bump ubi9/ubi-minimal from `d235f60` to `186a94b` ([#373](https://github.com/colonel-byte/cargoship/issues/373)) ([3ff2627](https://github.com/colonel-byte/cargoship/commit/3ff26277b26c635dc4422798a870617bd880c1cf))
* **deps:** bump ubi9/ubi-minimal from `e5161a7` to `7b8e25a` ([#393](https://github.com/colonel-byte/cargoship/issues/393)) ([eae8bbc](https://github.com/colonel-byte/cargoship/commit/eae8bbcd9f2a00a73a0b611c7e7bd71d8da2c17a))

## [0.22.1](https://github.com/colonel-byte/cargoship/compare/v0.22.0...v0.22.1) (2026-09-13)


### CI/CD

* **gorelease:** add 'latest' tag ([#372](https://github.com/colonel-byte/cargoship/issues/372)) ([d4c0f1e](https://github.com/colonel-byte/cargoship/commit/d4c0f1ed892ef7fce3f742116e75e76c55554912))


### Build

* **deps:** Bump the cosign group with 20 updates ([#369](https://github.com/colonel-byte/cargoship/issues/369)) ([8f00046](https://github.com/colonel-byte/cargoship/commit/8f000467b5f612f6bf61f77718a30eb3e70a2367))
* **deps:** Bump the misc group with 6 updates ([#370](https://github.com/colonel-byte/cargoship/issues/370)) ([7bc188f](https://github.com/colonel-byte/cargoship/commit/7bc188fc74c85e0ffcdbfb5cd3c3f2ed7c996701))

## [0.22.0](https://github.com/colonel-byte/cargoship/compare/v0.21.0...v0.22.0) (2026-09-13)


### ⚠ BREAKING CHANGES

* add docker images ([#364](https://github.com/colonel-byte/cargoship/issues/364))
* add code owners file ([#366](https://github.com/colonel-byte/cargoship/issues/366))

### Features

* **cli:** remove unneeded global flags ([#361](https://github.com/colonel-byte/cargoship/issues/361)) ([1185e46](https://github.com/colonel-byte/cargoship/commit/1185e460b5eec1e160adf95cd1e8dbeb5d006e65))


### Refactoring

* **test:** make it more easy to track ([#362](https://github.com/colonel-byte/cargoship/issues/362)) ([bde3b68](https://github.com/colonel-byte/cargoship/commit/bde3b68d026850b3568b907b96a390d975869c93))


### CI/CD

* add code owners file ([#366](https://github.com/colonel-byte/cargoship/issues/366)) ([5053f9e](https://github.com/colonel-byte/cargoship/commit/5053f9eecd347aebc189236a05fe1b36f8ce25f7))
* add docker images ([#364](https://github.com/colonel-byte/cargoship/issues/364)) ([a3a5070](https://github.com/colonel-byte/cargoship/commit/a3a5070695757712f3d13f8d5c60f39490843b20))
* add pre-commit checking ([#365](https://github.com/colonel-byte/cargoship/issues/365)) ([e19472a](https://github.com/colonel-byte/cargoship/commit/e19472a34b7e9bdd99b1357fd260d4d08989b5d5))


### Build

* **deps:** Bump alpine from 3.22 to 3.24 ([#368](https://github.com/colonel-byte/cargoship/issues/368)) ([6f85407](https://github.com/colonel-byte/cargoship/commit/6f85407a36937f2f82f56906a3b1032f706a6127))
* **deps:** Bump the golang group 11 updates ([#367](https://github.com/colonel-byte/cargoship/issues/367)) ([d727bd3](https://github.com/colonel-byte/cargoship/commit/d727bd3037b57900654fda92be9b97357e97647f))

## [0.21.0](https://github.com/colonel-byte/cargoship/compare/v0.20.1...v0.21.0) (2026-09-11)


### ⚠ BREAKING CHANGES

* kubeconfig as value ([#337](https://github.com/colonel-byte/cargoship/issues/337))

### Features

* allow passing yaml blocks for helm manifests ([#341](https://github.com/colonel-byte/cargoship/issues/341)) ([d493a7c](https://github.com/colonel-byte/cargoship/commit/d493a7ce8fdfa4d1e25bbbe5582acb62b1346f1b))
* kubeconfig as value ([#337](https://github.com/colonel-byte/cargoship/issues/337)) ([d718299](https://github.com/colonel-byte/cargoship/commit/d7182994c711bcb8a78cd122eb6192fd3fc1f076))
* **vault:** add "vault decrypt" and "vault decrypt-path" ([#346](https://github.com/colonel-byte/cargoship/issues/346)) ([4d687ad](https://github.com/colonel-byte/cargoship/commit/4d687ad49fec8e8fd24cbe7bfbdc3cd830cb97a8))
* **vault:** add "vault encrypt-file" and "vault decrypt-file" ([#347](https://github.com/colonel-byte/cargoship/issues/347)) ([a3304fb](https://github.com/colonel-byte/cargoship/commit/a3304fb50c005b4cd789162efcfc9324a6415c83))
* **vault:** add "vault encrypt-path" to encrypt a value in place ([#345](https://github.com/colonel-byte/cargoship/issues/345)) ([72eef41](https://github.com/colonel-byte/cargoship/commit/72eef4110139cb9b6b22c68ee9e1e28eb9c9e3b5))
* **vault:** add "vault rekey" to move a config to a new vault password ([#351](https://github.com/colonel-byte/cargoship/issues/351)) ([84c743f](https://github.com/colonel-byte/cargoship/commit/84c743fd406da2c10ac7840a6275423900125306))
* **vault:** group the vault commands under a "vault" subcommand ([#344](https://github.com/colonel-byte/cargoship/issues/344)) ([67c435c](https://github.com/colonel-byte/cargoship/commit/67c435cb2044d6303ea9c72b7891931ae1e61695))
* **vault:** make the new rekey password optional and re-salt in place ([#354](https://github.com/colonel-byte/cargoship/issues/354)) ([b06854a](https://github.com/colonel-byte/cargoship/commit/b06854a7bbfe17cb011200828b23f6e6e6608345))
* **vault:** resolve anchors and aliases before walking a config ([#356](https://github.com/colonel-byte/cargoship/issues/356)) ([dc16a42](https://github.com/colonel-byte/cargoship/commit/dc16a42df8740be654937b646b56d72ad4837cf1))
* **vault:** take several YAML paths per encrypt-path and decrypt-path run ([#355](https://github.com/colonel-byte/cargoship/issues/355)) ([3cc9b2e](https://github.com/colonel-byte/cargoship/commit/3cc9b2e59b9aa85a115410858ba93f78f152ffb3))


### Bug Fixes

* **vault:** rewrite a credential two registries share only once ([#357](https://github.com/colonel-byte/cargoship/issues/357)) ([a91971a](https://github.com/colonel-byte/cargoship/commit/a91971a1914c0d3c74f7af50eeedd06472da2e7b))


### Refactoring

* **examples:** show off yaml block ([#342](https://github.com/colonel-byte/cargoship/issues/342)) ([82ffe23](https://github.com/colonel-byte/cargoship/commit/82ffe23c8ef10bd617a50fc819df539a2d39ab27))


### Documentation

* **vault:** add a guide to vault encryption and decryption ([#348](https://github.com/colonel-byte/cargoship/issues/348)) ([6f1ad35](https://github.com/colonel-byte/cargoship/commit/6f1ad356c3f62605be55152ab9577994f6bb338b))


### CI/CD

* build required action always ([#352](https://github.com/colonel-byte/cargoship/issues/352)) ([43137fa](https://github.com/colonel-byte/cargoship/commit/43137fa8d767424b278cda63a02507fa5c04e4af))
* delete a pull request's example packages on close, and sweep stale ones after 30 days ([#359](https://github.com/colonel-byte/cargoship/issues/359)) ([f6a922a](https://github.com/colonel-byte/cargoship/commit/f6a922aeba4ee6effb9a6eb60e4086b07ccea1ed))
* run publish-example once goreleaser has uploaded the release ([#350](https://github.com/colonel-byte/cargoship/issues/350)) ([90b9c13](https://github.com/colonel-byte/cargoship/commit/90b9c138c8fec836d028bb1bdb74572e17f34147))
* update logic on clean ([#360](https://github.com/colonel-byte/cargoship/issues/360)) ([d42991e](https://github.com/colonel-byte/cargoship/commit/d42991ea71f7f10b6ea131d5a251271051c7ef0e))

## [0.20.1](https://github.com/colonel-byte/cargoship/compare/v0.20.0...v0.20.1) (2026-09-10)


### Features

* add mage function for generating packages ([#335](https://github.com/colonel-byte/cargoship/issues/335)) ([5dd0c19](https://github.com/colonel-byte/cargoship/commit/5dd0c19079f41b6ac6934ca2ceaf291547ac0e07))
* **engine-config:** remove files cargoship no longer writes ([#331](https://github.com/colonel-byte/cargoship/issues/331)) ([2f9de30](https://github.com/colonel-byte/cargoship/commit/2f9de30a6448a74a683b7f9c8d1105ae706e1e99))
* **engine-config:** write each engine config file with its own mode ([#330](https://github.com/colonel-byte/cargoship/issues/330)) ([d9fe4bf](https://github.com/colonel-byte/cargoship/commit/d9fe4bfaec4fa3d0c90c3be05453e9027499e9de))
* make the registry proxy optional ([#328](https://github.com/colonel-byte/cargoship/issues/328)) ([d5da3d7](https://github.com/colonel-byte/cargoship/commit/d5da3d74b61ccabcfd83f81dfc50735fd0b7668b))
* **registry:** check vault-encrypted registry values before connecting ([#332](https://github.com/colonel-byte/cargoship/issues/332)) ([e9b7f60](https://github.com/colonel-byte/cargoship/commit/e9b7f603251580ca4fac6c3d58d959924a343914))
* **registry:** support per-registry TLS configuration ([#329](https://github.com/colonel-byte/cargoship/issues/329)) ([46f6486](https://github.com/colonel-byte/cargoship/commit/46f648663c3b481f4164fee57c4dfff8071be068))
* respect image compress on uploaded images ([#265](https://github.com/colonel-byte/cargoship/issues/265)) ([c517e71](https://github.com/colonel-byte/cargoship/commit/c517e71ea889c378252719af6dd1b75eb02dcf24))


### Bug Fixes

* write the registry keys the engines actually read ([#327](https://github.com/colonel-byte/cargoship/issues/327)) ([ab1565b](https://github.com/colonel-byte/cargoship/commit/ab1565bbcc0ef98238a5e7c884e5b41118e287fc))


### Refactoring

* **example:** expand examples and dev setup ([#334](https://github.com/colonel-byte/cargoship/issues/334)) ([2c49dfd](https://github.com/colonel-byte/cargoship/commit/2c49dfdbe5f16bf853ff41e1150806acab9d102a))

## [0.20.0](https://github.com/colonel-byte/cargoship/compare/v0.19.0...v0.20.0) (2026-09-09)


### ⚠ BREAKING CHANGES

* rework backend selection ([#264](https://github.com/colonel-byte/cargoship/issues/264))

### Features

* add dry-run support ([#312](https://github.com/colonel-byte/cargoship/issues/312)) ([c1a2cf4](https://github.com/colonel-byte/cargoship/commit/c1a2cf429f75021b8a1d070f51504a853145dde8))
* assemble multi-arch packages with an OCI image index ([#263](https://github.com/colonel-byte/cargoship/issues/263)) ([db8d106](https://github.com/colonel-byte/cargoship/commit/db8d106e0710e4dbd835143512b44e9bb2d00716))
* assert the firewall and the three upload phases ([#272](https://github.com/colonel-byte/cargoship/issues/272)) ([e5bc4c2](https://github.com/colonel-byte/cargoship/commit/e5bc4c2cd7e89fb71a0b6defb1cf52324c93b794))
* **multi-arch:** export an image tarball per host architecture ([#269](https://github.com/colonel-byte/cargoship/issues/269)) ([765dfe5](https://github.com/colonel-byte/cargoship/commit/765dfe5efb772907d3279cd8c6f4d34daf884ed1))
* **multi-arch:** generate multi-architecture examples for rke2, k3s, and upstream ([#323](https://github.com/colonel-byte/cargoship/issues/323)) ([cb4d556](https://github.com/colonel-byte/cargoship/commit/cb4d55602d8b4a75d93e317ff4969f2fc6e332bf))
* **multi-arch:** publish a package index per architecture and pull across architectures ([#322](https://github.com/colonel-byte/cargoship/issues/322)) ([93ac0d3](https://github.com/colonel-byte/cargoship/commit/93ac0d3a5e95e0ae9b39fe48e8776abd7325edab))
* **multi-arch:** upload the files a host's own architecture selects ([#268](https://github.com/colonel-byte/cargoship/issues/268)) ([ca40e5d](https://github.com/colonel-byte/cargoship/commit/ca40e5d5972a58298117928fbc9194592ce58c1a))
* reject a host the package carries no architecture for ([#267](https://github.com/colonel-byte/cargoship/issues/267)) ([fe73d68](https://github.com/colonel-byte/cargoship/commit/fe73d68f237935a562958925c127ea13eea37c29))
* rework backend selection ([#264](https://github.com/colonel-byte/cargoship/issues/264)) ([7181dda](https://github.com/colonel-byte/cargoship/commit/7181dda2b99931ace258cbb312c91d0354282aae))
* run the staging phases against a smaller cluster in CI ([#293](https://github.com/colonel-byte/cargoship/issues/293)) ([2b62d54](https://github.com/colonel-byte/cargoship/commit/2b62d54cfe65e6c5bb482b6ea66ab6e16bc5dd54))
* start work on multi-arch support ([#261](https://github.com/colonel-byte/cargoship/issues/261)) ([d5661d1](https://github.com/colonel-byte/cargoship/commit/d5661d11b090f81dc10fbfcfe4cf8af6a3501a46))
* walk the apply phases against a live cluster, through ModifyHosts ([#271](https://github.com/colonel-byte/cargoship/issues/271)) ([5886029](https://github.com/colonel-byte/cargoship/commit/5886029296576fd359dc1ac7c4ec42ebdeb96b3b))


### Bug Fixes

* export image tarballs for the package architecture ([#266](https://github.com/colonel-byte/cargoship/issues/266)) ([dbe65d7](https://github.com/colonel-byte/cargoship/commit/dbe65d7fa8bb12243566ee443e896955678c408a))
* honour --architecture on package create and package pull ([#262](https://github.com/colonel-byte/cargoship/issues/262)) ([4665c85](https://github.com/colonel-byte/cargoship/commit/4665c850b71f89d0f7472e659f805fd70f313217))


### Refactoring

* **distro:** drop the concrete-type switch from the uninstall phase ([#318](https://github.com/colonel-byte/cargoship/issues/318)) ([7e8f8ad](https://github.com/colonel-byte/cargoship/commit/7e8f8ad20e42ac7ea5ec5e4b11b4245c9efc3928))
* **distro:** move the engine version regex off Common ([#317](https://github.com/colonel-byte/cargoship/issues/317)) ([d2149a4](https://github.com/colonel-byte/cargoship/commit/d2149a48a0f6d763bba43fa153823d0860b2ae5e))
* **distro:** read admin kubeconfig credentials through the distro interface ([#319](https://github.com/colonel-byte/cargoship/issues/319)) ([74c792a](https://github.com/colonel-byte/cargoship/commit/74c792af85834e8501228c3c4ad4f7d86606a91e))
* **example:** retune the cilium defaults and unquote the sysctl values ([#324](https://github.com/colonel-byte/cargoship/issues/324)) ([bb06592](https://github.com/colonel-byte/cargoship/commit/bb06592f46794372dd9da9ca1db4c3f649292e05))


### Documentation

* play with cleaner print-able ([#254](https://github.com/colonel-byte/cargoship/issues/254)) ([c751bf4](https://github.com/colonel-byte/cargoship/commit/c751bf4a4f661fc006772eafd3a34723190d82e1))


### CI/CD

* add extra label for release ([#295](https://github.com/colonel-byte/cargoship/issues/295)) ([fb865a0](https://github.com/colonel-byte/cargoship/commit/fb865a0f98fa8e3c2114d100bda3e50b43aaf7a4))
* keep the cluster on failure and upload node diagnostics ([#296](https://github.com/colonel-byte/cargoship/issues/296)) ([a542a53](https://github.com/colonel-byte/cargoship/commit/a542a5344e1b43051ee7eafeccdf9366a6496030))
* publish an example package to GHCR with setup-cargoship ([#326](https://github.com/colonel-byte/cargoship/issues/326)) ([a9be49d](https://github.com/colonel-byte/cargoship/commit/a9be49d0d846cbe2e9d8ed5f7ff405cb17210914))
* unhide refactor section ([#321](https://github.com/colonel-byte/cargoship/issues/321)) ([f45dcd6](https://github.com/colonel-byte/cargoship/commit/f45dcd68eef60ced3c6403b54ee5c3b928dd19b6))
* update dependabot config ([#303](https://github.com/colonel-byte/cargoship/issues/303)) ([920e515](https://github.com/colonel-byte/cargoship/commit/920e51591355d08934cf88eeaa4c8649d3563ffe))


### Build

* **deps:** Bump github.com/docker/cli from 29.7.2 to 29.8.0 ([#300](https://github.com/colonel-byte/cargoship/issues/300)) ([f399338](https://github.com/colonel-byte/cargoship/commit/f3993388e016d1b1c76932f1d25812686049a111))
* **deps:** Bump github.com/zarf-dev/zarf from 0.84.0 to 0.85.0 ([#297](https://github.com/colonel-byte/cargoship/issues/297)) ([8ffbd14](https://github.com/colonel-byte/cargoship/commit/8ffbd145990ebdb83fc2659c04e11f2f5b10245c))
* **deps:** Bump sigs.k8s.io/controller-runtime from 0.24.1 to 0.25.0 ([#298](https://github.com/colonel-byte/cargoship/issues/298)) ([8d6e542](https://github.com/colonel-byte/cargoship/commit/8d6e5422a504c89047a7f584d02ffe938440a7f1))
* **deps:** Bump the cosign group with 15 updates ([#314](https://github.com/colonel-byte/cargoship/issues/314)) ([7fca7b6](https://github.com/colonel-byte/cargoship/commit/7fca7b6494222252ef45eea580e8a2d29f949478))
* **deps:** bump the cosign group with 9 updates ([#301](https://github.com/colonel-byte/cargoship/issues/301)) ([b3cd234](https://github.com/colonel-byte/cargoship/commit/b3cd234084fc3761943c03e5e3a85d094da3ba2f))
* **deps:** Bump the docker group with 2 updates ([#316](https://github.com/colonel-byte/cargoship/issues/316)) ([22ffa2b](https://github.com/colonel-byte/cargoship/commit/22ffa2b408fb10c21bfa3fb27457840078110779))
* **deps:** Bump the golang group with 2 updates ([#299](https://github.com/colonel-byte/cargoship/issues/299)) ([f18c2ba](https://github.com/colonel-byte/cargoship/commit/f18c2ba2c0ae26ae66fbf8f532d23086b4d3ae67))
* **deps:** Bump the misc group across 1 directory with 36 updates ([#313](https://github.com/colonel-byte/cargoship/issues/313)) ([1574582](https://github.com/colonel-byte/cargoship/commit/15745826331aa09ee51c6a1baba85d9723dc3702))

## [0.19.0](https://github.com/colonel-byte/cargoship/compare/v0.18.0...v0.19.0) (2026-09-01)


### ⚠ BREAKING CHANGES

* rework to add ufw support ([#249](https://github.com/colonel-byte/cargoship/issues/249))
* drop the update- prefix from the host modification flags ([#250](https://github.com/colonel-byte/cargoship/issues/250))

### Features

* add an nftables firewall backend ([#251](https://github.com/colonel-byte/cargoship/issues/251)) ([7541115](https://github.com/colonel-byte/cargoship/commit/7541115416e50159d54e351de0f87cb959e35772))
* drop the update- prefix from the host modification flags ([#250](https://github.com/colonel-byte/cargoship/issues/250)) ([39d0d47](https://github.com/colonel-byte/cargoship/commit/39d0d4734939093f563e81752f7ad3720584c0f9))
* rework to add ufw support ([#249](https://github.com/colonel-byte/cargoship/issues/249)) ([8576563](https://github.com/colonel-byte/cargoship/commit/8576563efae70748eb21ba019651df29e979829b))

## [0.18.0](https://github.com/colonel-byte/cargoship/compare/v0.17.0...v0.18.0) (2026-09-01)


### ⚠ BREAKING CHANGES

* add package verification ([#248](https://github.com/colonel-byte/cargoship/issues/248))

### Features

* add package verification ([#248](https://github.com/colonel-byte/cargoship/issues/248)) ([231030b](https://github.com/colonel-byte/cargoship/commit/231030b60eea38478c9903a0b8dc6025e0dcf01b))


### Build

* **deps:** Bump github.com/docker/docker-credential-helpers from 0.9.8 to 0.9.9 ([#241](https://github.com/colonel-byte/cargoship/issues/241)) ([0c0d8e8](https://github.com/colonel-byte/cargoship/commit/0c0d8e81b9834c8fe85a99f790a621898096a39d))
* **deps:** Bump golangci-lint from v2.13.1 to 2.13.2 in the core group across 1 directory ([#239](https://github.com/colonel-byte/cargoship/issues/239)) ([e9bdab8](https://github.com/colonel-byte/cargoship/commit/e9bdab85d00a5086bb19ba0e7762aaba3af594b5))
* **deps:** Bump google.golang.org/api from 0.293.0 to 0.295.0 ([#247](https://github.com/colonel-byte/cargoship/issues/247)) ([a42d408](https://github.com/colonel-byte/cargoship/commit/a42d408f32ddb7fd8c39b8d210566d324d93ebb8))
* **deps:** Bump the core group across 1 directory with 2 updates ([#242](https://github.com/colonel-byte/cargoship/issues/242)) ([2d16203](https://github.com/colonel-byte/cargoship/commit/2d16203465a88c083b87a74d7a9cc9c792e775ac))
* **deps:** Bump the cosign group across 1 directory with 20 updates ([#244](https://github.com/colonel-byte/cargoship/issues/244)) ([b31baad](https://github.com/colonel-byte/cargoship/commit/b31baad73a9b46b343a2b546bde450b5e783486c))
* **deps:** Bump the k8s group across 1 directory with 7 updates ([#243](https://github.com/colonel-byte/cargoship/issues/243)) ([afb47df](https://github.com/colonel-byte/cargoship/commit/afb47df68d62f5da2260d44c0f68371fe698f68a))
* **deps:** Bump the opentelemetry group across 1 directory with 11 updates ([#245](https://github.com/colonel-byte/cargoship/issues/245)) ([5d15c69](https://github.com/colonel-byte/cargoship/commit/5d15c695e518b4b6bce5598c0eee6f7340205edf))

## [0.17.0](https://github.com/colonel-byte/cargoship/compare/v0.16.0...v0.17.0) (2026-08-31)


### ⚠ BREAKING CHANGES

* make package signature verification actually run on publish and local sources ([#236](https://github.com/colonel-byte/cargoship/issues/236))

### Bug Fixes

* add logging into debug on config ([#238](https://github.com/colonel-byte/cargoship/issues/238)) ([28a9aba](https://github.com/colonel-byte/cargoship/commit/28a9aba305574e8e6c13976fff3ec16a4362e06c))
* make package signature verification actually run on publish and local sources ([#236](https://github.com/colonel-byte/cargoship/issues/236)) ([bc34895](https://github.com/colonel-byte/cargoship/commit/bc348957d657c2780fc68a5d363dc22cadf4166f))
* remove no-op --skip-sbom flag, unblock vault-encrypt env fallbacks ([#235](https://github.com/colonel-byte/cargoship/issues/235)) ([8a5c5bc](https://github.com/colonel-byte/cargoship/commit/8a5c5bc3faa0f34f64c01c756dc518493bdcefe3))


### CI/CD

* add commit into mage build ([#237](https://github.com/colonel-byte/cargoship/issues/237)) ([abca83e](https://github.com/colonel-byte/cargoship/commit/abca83e06d0b5769cb3ba156523c944972391dd3))
* update actions ([#232](https://github.com/colonel-byte/cargoship/issues/232)) ([c62b748](https://github.com/colonel-byte/cargoship/commit/c62b748a1f3bf4e79e0e60b58aae3082f902f537))

## [0.16.0](https://github.com/colonel-byte/cargoship/compare/v0.15.1...v0.16.0) (2026-08-30)


### ⚠ BREAKING CHANGES

* generate rke2 and k3s example packages per CNI flavor ([#228](https://github.com/colonel-byte/cargoship/issues/228))

### Features

* generate rke2 and k3s example packages per CNI flavor ([#228](https://github.com/colonel-byte/cargoship/issues/228)) ([d9e5c0d](https://github.com/colonel-byte/cargoship/commit/d9e5c0d2dec0be80a48cdac082b4d5f4fbb91126))
* generate typed engine config structs per distro and version ([#226](https://github.com/colonel-byte/cargoship/issues/226)) ([c2649b3](https://github.com/colonel-byte/cargoship/commit/c2649b3e10c2f5f88139dd8d841dce70b76997db))
* pull pinned k3s and rke2 source into thirdparty-src ([#225](https://github.com/colonel-byte/cargoship/issues/225)) ([b8ee106](https://github.com/colonel-byte/cargoship/commit/b8ee10659b87616d67108cacacf7dcdd66aca27e))
* validate engine config keys against the generated schemas ([#227](https://github.com/colonel-byte/cargoship/issues/227)) ([b959ef5](https://github.com/colonel-byte/cargoship/commit/b959ef581a873d2188625daf8fac90ae845ecb50))


### Documentation

* add usage examples to every cargoship subcommand ([#230](https://github.com/colonel-byte/cargoship/issues/230)) ([d4d7528](https://github.com/colonel-byte/cargoship/commit/d4d7528940ee174847782d754f3a532743e309ed))
* expand the mage target reference ([#224](https://github.com/colonel-byte/cargoship/issues/224)) ([84c60f7](https://github.com/colonel-byte/cargoship/commit/84c60f77bc3a0758b73b02c3ee66faaa8c2f8501))


### CI/CD

* add commit hash ([#231](https://github.com/colonel-byte/cargoship/issues/231)) ([b9ac48a](https://github.com/colonel-byte/cargoship/commit/b9ac48aacab5675b1af960d5503d60a2ee78a20a))

## [0.15.1](https://github.com/colonel-byte/cargoship/compare/v0.15.0...v0.15.1) (2026-08-29)


### Features

* reduce binary ([#221](https://github.com/colonel-byte/cargoship/issues/221)) ([43a17fc](https://github.com/colonel-byte/cargoship/commit/43a17fc5e96d73277d82ced969b462a86876987a))

## [0.15.0](https://github.com/colonel-byte/cargoship/compare/v0.14.0...v0.15.0) (2026-08-28)


### ⚠ BREAKING CHANGES

* add profile concurrency ([#219](https://github.com/colonel-byte/cargoship/issues/219))
* allow registry overrides ([#215](https://github.com/colonel-byte/cargoship/issues/215))

### Features

* add profile concurrency ([#219](https://github.com/colonel-byte/cargoship/issues/219)) ([1abcc66](https://github.com/colonel-byte/cargoship/commit/1abcc66b9a50168c30fb9ac388a7a9800b4df872))
* allow registry overrides ([#215](https://github.com/colonel-byte/cargoship/issues/215)) ([cac56ee](https://github.com/colonel-byte/cargoship/commit/cac56ee52a83071d4a0dbc414c5d9d4b25387ac9))


### Bug Fixes

* logging on rig ([#217](https://github.com/colonel-byte/cargoship/issues/217)) ([4e00e99](https://github.com/colonel-byte/cargoship/commit/4e00e9959943955149f8ded82075995e55a8cddf))

## [0.14.0](https://github.com/colonel-byte/cargoship/compare/v0.13.0...v0.14.0) (2026-08-27)


### ⚠ BREAKING CHANGES

* add logging to file ([#213](https://github.com/colonel-byte/cargoship/issues/213))
* add logic for keeping track of files uploaded ([#212](https://github.com/colonel-byte/cargoship/issues/212))
* add registry overrides ([#211](https://github.com/colonel-byte/cargoship/issues/211))

### Features

* add ability to sign packages ([#208](https://github.com/colonel-byte/cargoship/issues/208)) ([3646edf](https://github.com/colonel-byte/cargoship/commit/3646edff8d641eabd9570db483b1c1eef5dd45bc))
* add logging to file ([#213](https://github.com/colonel-byte/cargoship/issues/213)) ([b9ee105](https://github.com/colonel-byte/cargoship/commit/b9ee105cfc6f99d681c7f480e89b9961ee60ccb0))
* add logic for keeping track of files uploaded ([#212](https://github.com/colonel-byte/cargoship/issues/212)) ([de757a9](https://github.com/colonel-byte/cargoship/commit/de757a9b0376a0d73bc53ba961651dc83e2dad29))
* add registry overrides ([#211](https://github.com/colonel-byte/cargoship/issues/211)) ([cb65777](https://github.com/colonel-byte/cargoship/commit/cb65777bcf77f2c9bd6e0a8a43547d6380d1f6ac))
* add the ability to create reproducible packages ([#209](https://github.com/colonel-byte/cargoship/issues/209)) ([2737a87](https://github.com/colonel-byte/cargoship/commit/2737a873bc441c4ef49eec1b45e9bdd4973a57f8))

## [0.13.0](https://github.com/colonel-byte/cargoship/compare/v0.12.0...v0.13.0) (2026-08-24)


### ⚠ BREAKING CHANGES

* add caching of artifacts ([#204](https://github.com/colonel-byte/cargoship/issues/204))

### Features

* add caching of artifacts ([#204](https://github.com/colonel-byte/cargoship/issues/204)) ([854111d](https://github.com/colonel-byte/cargoship/commit/854111dd521c03b7eb2b275c5906dc23c0e2a77a))
* add shell completion for arch ([#207](https://github.com/colonel-byte/cargoship/issues/207)) ([e81b2fb](https://github.com/colonel-byte/cargoship/commit/e81b2fbf3befe062c8e39adf04141bb50b560f7e))
* fix permissions when pulling package ([#206](https://github.com/colonel-byte/cargoship/issues/206)) ([8990299](https://github.com/colonel-byte/cargoship/commit/89902995bdc4fc75aa2d4f08864e04adf6bf62ac))


### CI/CD

* update dependabot config ([#196](https://github.com/colonel-byte/cargoship/issues/196)) ([3ca50fd](https://github.com/colonel-byte/cargoship/commit/3ca50fddde487d5916b35823bdc77bf9602cf412))


### Build

* **deps:** Bump google.golang.org/grpc from 1.83.0 to 1.83.1 ([#195](https://github.com/colonel-byte/cargoship/issues/195)) ([8878453](https://github.com/colonel-byte/cargoship/commit/88784531588e37eeb94694e8327bf60cd370230a))
* **deps:** Bump the core group across 1 directory with 2 updates ([#198](https://github.com/colonel-byte/cargoship/issues/198)) ([1b6324e](https://github.com/colonel-byte/cargoship/commit/1b6324e93ad3a94422e62d77c351959eb9ed52c1))
* **deps:** Bump the cosign group across 1 directory with 16 updates ([#199](https://github.com/colonel-byte/cargoship/issues/199)) ([3bbb43d](https://github.com/colonel-byte/cargoship/commit/3bbb43d4e09ffd3c238a270883a48eae20f2f3d3))
* **deps:** Bump the k8s group across 1 directory with 8 updates ([#194](https://github.com/colonel-byte/cargoship/issues/194)) ([9b49268](https://github.com/colonel-byte/cargoship/commit/9b49268de160d6ce6040570cc161050dab95f90b))
* **deps:** Bump the misc group across 1 directory with 28 updates ([#201](https://github.com/colonel-byte/cargoship/issues/201)) ([dfb9e29](https://github.com/colonel-byte/cargoship/commit/dfb9e2973390e93c8f4949f53203237f072d9341))

## [0.12.0](https://github.com/colonel-byte/cargoship/compare/v0.11.0...v0.12.0) (2026-08-23)


### ⚠ BREAKING CHANGES

* rework viper config ([#191](https://github.com/colonel-byte/cargoship/issues/191))

### Features

* add shell completion for flags ([#190](https://github.com/colonel-byte/cargoship/issues/190)) ([9c4046a](https://github.com/colonel-byte/cargoship/commit/9c4046a77ee96911930cae4c0df9b379b0158a2d))
* rework viper config ([#191](https://github.com/colonel-byte/cargoship/issues/191)) ([5513027](https://github.com/colonel-byte/cargoship/commit/5513027781368449747342ad12f685dfb3ae9318))


### CI/CD

* move mage main to allow vendoring ([#188](https://github.com/colonel-byte/cargoship/issues/188)) ([75c6d46](https://github.com/colonel-byte/cargoship/commit/75c6d464621ea3e128087d4376ec315d92fefe8f))

## [0.11.0](https://github.com/colonel-byte/cargoship/compare/v0.10.2...v0.11.0) (2026-08-21)


### ⚠ BREAKING CHANGES

* update zarf version ([#187](https://github.com/colonel-byte/cargoship/issues/187))

### Features

* update zarf version ([#187](https://github.com/colonel-byte/cargoship/issues/187)) ([13c9595](https://github.com/colonel-byte/cargoship/commit/13c95955fecc3fca242f847befc0f1f65dc0069c))


### Build

* **deps:** Bump the cosign group across 1 directory with 20 updates ([#183](https://github.com/colonel-byte/cargoship/issues/183)) ([eb4a6ff](https://github.com/colonel-byte/cargoship/commit/eb4a6ff3669d650d29a7591b137e0defe8915074))
* **deps:** Bump the golang group across 1 directory with 10 updates ([#182](https://github.com/colonel-byte/cargoship/issues/182)) ([a9deafc](https://github.com/colonel-byte/cargoship/commit/a9deafcedd1cce6addcd103d0cc16b2a370a1a69))
* **deps:** Bump the misc group across 1 directory with 17 updates ([#186](https://github.com/colonel-byte/cargoship/issues/186)) ([b20ea24](https://github.com/colonel-byte/cargoship/commit/b20ea24431fc0e3ac99f414ed4f5a00f22cb8bac))
* **deps:** Bump the opentelemetry group across 1 directory with 5 updates ([#184](https://github.com/colonel-byte/cargoship/issues/184)) ([61ce493](https://github.com/colonel-byte/cargoship/commit/61ce4938316fc0388463542ec11c9e685fa04207))

## [0.10.2](https://github.com/colonel-byte/cargoship/compare/v0.10.1...v0.10.2) (2026-08-14)


### Features

* remove ingests folder from tarball ([#180](https://github.com/colonel-byte/cargoship/issues/180)) ([29ded7b](https://github.com/colonel-byte/cargoship/commit/29ded7b16f47e9434f9e721b82af055ca29db074))


### Documentation

* add asd ste1000 ([#179](https://github.com/colonel-byte/cargoship/issues/179)) ([6fed7f5](https://github.com/colonel-byte/cargoship/commit/6fed7f5c709087d33403eac0fa5793abe739226e))

## [0.10.1](https://github.com/colonel-byte/cargoship/compare/v0.10.0...v0.10.1) (2026-08-12)


### Documentation

* simplify markdown ([#177](https://github.com/colonel-byte/cargoship/issues/177)) ([37511a5](https://github.com/colonel-byte/cargoship/commit/37511a5ca3c8db665ea3d5f8b1bda99cbfe7a91d))

## [0.10.0](https://github.com/colonel-byte/cargoship/compare/v0.9.0...v0.10.0) (2026-08-11)


### ⚠ BREAKING CHANGES

* add profiles for the config ([#176](https://github.com/colonel-byte/cargoship/issues/176))
* schema generator includes golang comments ([#165](https://github.com/colonel-byte/cargoship/issues/165))

### Features

* add profiles for the config ([#176](https://github.com/colonel-byte/cargoship/issues/176)) ([cda1112](https://github.com/colonel-byte/cargoship/commit/cda1112ef8c1f284b7abff2a71d33380910b7d4a))
* add the built dagger artifacts ([#158](https://github.com/colonel-byte/cargoship/issues/158)) ([9f61630](https://github.com/colonel-byte/cargoship/commit/9f6163021dcd1300a522b44101d652ee7c6a6e23))
* schema generator includes golang comments ([#165](https://github.com/colonel-byte/cargoship/issues/165)) ([68364ff](https://github.com/colonel-byte/cargoship/commit/68364ff101da6177193702a1d82ac68c978a53da))
* standardize the location distro interaction ([#159](https://github.com/colonel-byte/cargoship/issues/159)) ([3ba592e](https://github.com/colonel-byte/cargoship/commit/3ba592eb0e1549cc36eba7cd21e8991bcb958de4))


### Documentation

* expand info about the project ([#166](https://github.com/colonel-byte/cargoship/issues/166)) ([4d672f5](https://github.com/colonel-byte/cargoship/commit/4d672f52f66f4b715946dc2ee681f80866b640d9))


### CI/CD

* update dependabot to update indirect goland modules ([#138](https://github.com/colonel-byte/cargoship/issues/138)) ([5cd3b69](https://github.com/colonel-byte/cargoship/commit/5cd3b69b1e7e98afa7a686601eae25fa5c1e0dbf))
* update the dependabot ([#174](https://github.com/colonel-byte/cargoship/issues/174)) ([8061c61](https://github.com/colonel-byte/cargoship/commit/8061c61c8d755c168e61b15a6c0c2bab8a78b547))
* update the dependabot config ([#172](https://github.com/colonel-byte/cargoship/issues/172)) ([aa6652a](https://github.com/colonel-byte/cargoship/commit/aa6652a756d87b1fc52d029c14eb1a9b8a123478))
* update the dependabot logic ([#150](https://github.com/colonel-byte/cargoship/issues/150)) ([d7b2fef](https://github.com/colonel-byte/cargoship/commit/d7b2fef1d05514ff6dab86cba825d3768caf0ec9))


### Build

* **deps:** Bump github.com/alibabacloud-go/debug from 1.0.0 to 1.0.1 ([#149](https://github.com/colonel-byte/cargoship/issues/149)) ([6891f31](https://github.com/colonel-byte/cargoship/commit/6891f31721473f27187f5ff8d6e79f6e57b5c1b1))
* **deps:** Bump github.com/aws/aws-sdk-go-v2/internal/configsources from 1.4.29 to 1.4.34 ([#144](https://github.com/colonel-byte/cargoship/issues/144)) ([45d3e40](https://github.com/colonel-byte/cargoship/commit/45d3e40af149ad24077947d705e4a0eb33635e66))
* **deps:** Bump github.com/Azure/go-autorest/autorest/date from 0.3.0 to 0.3.1 ([#143](https://github.com/colonel-byte/cargoship/issues/143)) ([e3e647f](https://github.com/colonel-byte/cargoship/commit/e3e647fdd29828a90462870d2c2a53b06764d805))
* **deps:** Bump github.com/docker/cli in the docker group across 1 directory ([#167](https://github.com/colonel-byte/cargoship/issues/167)) ([8ef1011](https://github.com/colonel-byte/cargoship/commit/8ef1011324325f20ba402ba926daeefbfcab4eba))
* **deps:** Bump github.com/felixge/httpsnoop from 1.0.4 to 1.1.0 ([#154](https://github.com/colonel-byte/cargoship/issues/154)) ([be7dd60](https://github.com/colonel-byte/cargoship/commit/be7dd60e0ff6411047cb9f518cfd20b7c9f334a6))
* **deps:** Bump github.com/gabriel-vasile/mimetype from 1.4.13 to 1.4.15 ([#142](https://github.com/colonel-byte/cargoship/issues/142)) ([e620467](https://github.com/colonel-byte/cargoship/commit/e6204675d75d92cb628809fbd702f539db785fdd))
* **deps:** Bump github.com/go-git/go-git/v5 from 5.19.1 to 5.19.2 ([#163](https://github.com/colonel-byte/cargoship/issues/163)) ([8300cdd](https://github.com/colonel-byte/cargoship/commit/8300cdd909c8d1776da9681f8efee81fccf252eb))
* **deps:** Bump github.com/go-openapi/swag/pools from 0.27.3 to 0.28.0 ([#145](https://github.com/colonel-byte/cargoship/issues/145)) ([f712628](https://github.com/colonel-byte/cargoship/commit/f71262804b2d5bf8c85ad4fb38a29e617439a78c))
* **deps:** Bump github.com/lestrrat-go/dsig from 1.2.1 to 1.3.0 ([#141](https://github.com/colonel-byte/cargoship/issues/141)) ([b280e61](https://github.com/colonel-byte/cargoship/commit/b280e611deca47e94afe143790513bef47876abb))
* **deps:** Bump github.com/lestrrat-go/jwx/v3 from 3.1.1 to 3.2.0 ([#157](https://github.com/colonel-byte/cargoship/issues/157)) ([b077c77](https://github.com/colonel-byte/cargoship/commit/b077c77cf1c1389d7cf4e11d79403f815a27f3ac))
* **deps:** Bump github.com/moby/sys/sequential from 0.6.0 to 0.7.0 ([#156](https://github.com/colonel-byte/cargoship/issues/156)) ([081a016](https://github.com/colonel-byte/cargoship/commit/081a016e156054bfab5c53560dc38354a641f7ff))
* **deps:** Bump go.opentelemetry.io/.../google.golang.org/grpc/otelgrpc from 0.68.0 to 0.69.0 ([#155](https://github.com/colonel-byte/cargoship/issues/155)) ([457dfa7](https://github.com/colonel-byte/cargoship/commit/457dfa73706876bc6e83fd61c0f5321aafc2f192))
* **deps:** Bump go.opentelemetry.io/otel/metric from 1.44.0 to 1.45.0 ([#162](https://github.com/colonel-byte/cargoship/issues/162)) ([91435aa](https://github.com/colonel-byte/cargoship/commit/91435aade9ee9314128098209cca29802cac24f9))
* **deps:** Bump go.opentelemetry.io/otel/metric from 1.44.0 to 1.45.0 in /.dagger ([#164](https://github.com/colonel-byte/cargoship/issues/164)) ([268f75a](https://github.com/colonel-byte/cargoship/commit/268f75a576f0eaafc73c43e94220d6e4a22c4add))
* **deps:** Bump the aws group across 1 directory with 14 updates ([#151](https://github.com/colonel-byte/cargoship/issues/151)) ([4af8fdf](https://github.com/colonel-byte/cargoship/commit/4af8fdf824d75e0560dbca32fd3b9e789aa698ff))
* **deps:** Bump the aws group across 1 directory with 15 updates ([#168](https://github.com/colonel-byte/cargoship/issues/168)) ([56ea0cf](https://github.com/colonel-byte/cargoship/commit/56ea0cf5a6ff7394db5d4cf61ea44cf21cd69909))
* **deps:** Bump the azure group across 1 directory with 6 updates ([#152](https://github.com/colonel-byte/cargoship/issues/152)) ([26a3688](https://github.com/colonel-byte/cargoship/commit/26a36884bff38842e998da83e38b3b337ea3e999))
* **deps:** Bump the docker group across 1 directory with 2 updates ([#140](https://github.com/colonel-byte/cargoship/issues/140)) ([9fce9c0](https://github.com/colonel-byte/cargoship/commit/9fce9c0f27321a350e03bf049c34765b2ae70928))
* **deps:** Bump the misc group across 1 directory with 28 updates ([#175](https://github.com/colonel-byte/cargoship/issues/175)) ([031dc81](https://github.com/colonel-byte/cargoship/commit/031dc819298f708ae3d18e598635c97bbc62d6f4))
* **deps:** Bump the openapi group across 1 directory with 11 updates ([#153](https://github.com/colonel-byte/cargoship/issues/153)) ([8273afb](https://github.com/colonel-byte/cargoship/commit/8273afb4ab79b0501994c6d5843b68a4c9702d4b))
* **deps:** Bump the sigstore group across 1 directory with 6 updates ([#161](https://github.com/colonel-byte/cargoship/issues/161)) ([26f65d3](https://github.com/colonel-byte/cargoship/commit/26f65d3919ddee72f2a3feeecce74bbb61b4cf33))

## [0.9.0](https://github.com/colonel-byte/cargoship/compare/v0.8.0...v0.9.0) (2026-08-05)


### ⚠ BREAKING CHANGES

* add framework for publishing and pulling packages ([#134](https://github.com/colonel-byte/cargoship/issues/134))

### Features

* add framework for publishing and pulling packages ([#134](https://github.com/colonel-byte/cargoship/issues/134)) ([9f97253](https://github.com/colonel-byte/cargoship/commit/9f972535442cd50c596424ae6610bd7fbc8671ea))

## [0.8.0](https://github.com/colonel-byte/cargoship/compare/v0.7.0...v0.8.0) (2026-08-04)


### ⚠ BREAKING CHANGES

* add sha256sum command ([#136](https://github.com/colonel-byte/cargoship/issues/136))

### Features

* add sha256sum command ([#136](https://github.com/colonel-byte/cargoship/issues/136)) ([a1b5f8b](https://github.com/colonel-byte/cargoship/commit/a1b5f8b8b67c78a6d8daa3fbe7db6a9a0eec0425))


### Documentation

* add mdbook site builder ([#135](https://github.com/colonel-byte/cargoship/issues/135)) ([fa31b78](https://github.com/colonel-byte/cargoship/commit/fa31b78f796838e57b97afe233269be13e45900a))


### CI/CD

* fix gitignore settings ([#133](https://github.com/colonel-byte/cargoship/issues/133)) ([47d77bc](https://github.com/colonel-byte/cargoship/commit/47d77bc842aa90f0c9d45639de6f3d3c471f2046))
* remove bootloose images ([#131](https://github.com/colonel-byte/cargoship/issues/131)) ([49bc60c](https://github.com/colonel-byte/cargoship/commit/49bc60cf344ad9b22bb22a4f425dc46501cef11d))

## [0.7.0](https://github.com/colonel-byte/cargoship/compare/v0.6.0...v0.7.0) (2026-07-28)


### ⚠ BREAKING CHANGES

* vendor the golang dep ([#128](https://github.com/colonel-byte/cargoship/issues/128))

### CI/CD

* add envrc config ([#123](https://github.com/colonel-byte/cargoship/issues/123)) ([8e3154d](https://github.com/colonel-byte/cargoship/commit/8e3154d0b04026e3dbff7f63eeaea9ad5ee3e6f6))
* address dependabot issues ([#129](https://github.com/colonel-byte/cargoship/issues/129)) ([07c3a04](https://github.com/colonel-byte/cargoship/commit/07c3a04402cd70ea0631b5416731884affb8c681))
* vendor the golang dep ([#128](https://github.com/colonel-byte/cargoship/issues/128)) ([832f376](https://github.com/colonel-byte/cargoship/commit/832f376f9f47c88db9e514f626a8b389091be36f))


### Build

* **deps:** Bump actions/checkout from 7.0.0 to 7.0.1 ([#122](https://github.com/colonel-byte/cargoship/issues/122)) ([0d77578](https://github.com/colonel-byte/cargoship/commit/0d7757876902877b16439e69cc63873b699a591d))
* **deps:** Bump actions/setup-go from 6.5.0 to 7.0.0 ([#120](https://github.com/colonel-byte/cargoship/issues/120)) ([4276e9d](https://github.com/colonel-byte/cargoship/commit/4276e9d88ea8c3e30bf368505b81d86732a81ec4))
* **deps:** Bump actions/setup-node from 6.4.0 to 7.0.0 ([#119](https://github.com/colonel-byte/cargoship/issues/119)) ([bde75d1](https://github.com/colonel-byte/cargoship/commit/bde75d1f5d46cc7d2c58bef43eab9cbfe4b847dc))
* **deps:** Bump docker/build-push-action from 7.2.0 to 7.3.0 ([#109](https://github.com/colonel-byte/cargoship/issues/109)) ([d201529](https://github.com/colonel-byte/cargoship/commit/d201529be28daf91a5765633064b0a8ae87b3ef0))
* **deps:** Bump docker/login-action from 4.2.0 to 4.3.0 ([#112](https://github.com/colonel-byte/cargoship/issues/112)) ([902d370](https://github.com/colonel-byte/cargoship/commit/902d37052e58910ba9055e56e3bf37add29b9d43))
* **deps:** Bump docker/login-action from 4.3.0 to 4.4.0 ([#114](https://github.com/colonel-byte/cargoship/issues/114)) ([a6ae875](https://github.com/colonel-byte/cargoship/commit/a6ae87501ccccf51016de905a24d3c13938b816c))
* **deps:** Bump docker/login-action from 4.4.0 to 4.5.1 ([#126](https://github.com/colonel-byte/cargoship/issues/126)) ([3d087d1](https://github.com/colonel-byte/cargoship/commit/3d087d13fd762d4999918343fb801b7444700ad2))
* **deps:** Bump docker/login-action from 4.5.1 to 4.5.2 ([#130](https://github.com/colonel-byte/cargoship/issues/130)) ([e93e7c1](https://github.com/colonel-byte/cargoship/commit/e93e7c1aa0105a0b0afe034c674c5030dceb1846))
* **deps:** Bump docker/setup-buildx-action from 4.1.0 to 4.2.0 ([#113](https://github.com/colonel-byte/cargoship/issues/113)) ([92a726b](https://github.com/colonel-byte/cargoship/commit/92a726b183c79ff65960b43db5c6c24736643b78))
* **deps:** Bump github.com/containerd/containerd/v2 from 2.3.2 to 2.3.3 ([#118](https://github.com/colonel-byte/cargoship/issues/118)) ([8992739](https://github.com/colonel-byte/cargoship/commit/8992739a282470c05fdab24716cf5d16366c8b87))
* **deps:** Bump golang.org/x/sync from 0.21.0 to 0.22.0 ([#115](https://github.com/colonel-byte/cargoship/issues/115)) ([1ec8814](https://github.com/colonel-byte/cargoship/commit/1ec8814a986568b0d776e088e47b7032e6f2a397))
* **deps:** Bump https://github.com/google/keep-sorted from v0.9.0 to 0.9.1 ([#110](https://github.com/colonel-byte/cargoship/issues/110)) ([773b5f3](https://github.com/colonel-byte/cargoship/commit/773b5f3dd4f97527208a0c2b744033442653bee7))
* **deps:** Bump k8s.io/client-go from 0.36.2 to 0.36.3 in the k8s group across 1 directory ([#125](https://github.com/colonel-byte/cargoship/issues/125)) ([7126818](https://github.com/colonel-byte/cargoship/commit/7126818bf2719da6bd692a49583353ca41889d7f))
* **deps:** Bump oras.land/oras-go/v2 from 2.6.1 to 2.6.2 ([#116](https://github.com/colonel-byte/cargoship/issues/116)) ([7140d42](https://github.com/colonel-byte/cargoship/commit/7140d42428c8fa09ba6ceaa3202a7227c91a1e4d))

## [0.6.0](https://github.com/colonel-byte/cargoship/compare/v0.5.0...v0.6.0) (2026-06-30)


### ⚠ BREAKING CHANGES

* add firewalld policy management ([#107](https://github.com/colonel-byte/cargoship/issues/107))
* reduce binary size ([#101](https://github.com/colonel-byte/cargoship/issues/101))

### Features

* add firewalld policy management ([#107](https://github.com/colonel-byte/cargoship/issues/107)) ([4a52030](https://github.com/colonel-byte/cargoship/commit/4a520304207ee9c7ebe1fe555cd2a9917198259f))
* reduce binary size ([#101](https://github.com/colonel-byte/cargoship/issues/101)) ([81bd7ea](https://github.com/colonel-byte/cargoship/commit/81bd7ea8d26f8bb180a494d72c837f6b6b9a338e))


### Build

* **deps:** Bump golangci/golangci-lint-action from 9.2.1 to 9.3.0 ([#105](https://github.com/colonel-byte/cargoship/issues/105)) ([a314b7c](https://github.com/colonel-byte/cargoship/commit/a314b7c9b40a75c0ab5dd363f0bb51d2dea656a0))
* **deps:** Bump goreleaser/goreleaser-action from 7.2.2 to 7.2.3 ([#106](https://github.com/colonel-byte/cargoship/issues/106)) ([0b32174](https://github.com/colonel-byte/cargoship/commit/0b32174b9bb006681159c561909c5e918184d8ea))

## [0.5.0](https://github.com/colonel-byte/cargoship/compare/v0.4.0...v0.5.0) (2026-06-25)


### ⚠ BREAKING CHANGES

* add prepare command ([#99](https://github.com/colonel-byte/cargoship/issues/99))

### Features

* add prepare command ([#99](https://github.com/colonel-byte/cargoship/issues/99)) ([9f191aa](https://github.com/colonel-byte/cargoship/commit/9f191aa097f8ffb01af7c124751c792deb695a29))
* **logging:** add better logic for distro output ([#97](https://github.com/colonel-byte/cargoship/issues/97)) ([8e96e83](https://github.com/colonel-byte/cargoship/commit/8e96e830dcc26d3b3d50549668bd80353fd4d3d6))
* update the rig version to use upstream package ([#92](https://github.com/colonel-byte/cargoship/issues/92)) ([6e34be6](https://github.com/colonel-byte/cargoship/commit/6e34be68204ee361e943be360dbdfdd37180c29e))


### CI/CD

* **dagger:** update version ([#88](https://github.com/colonel-byte/cargoship/issues/88)) ([a1643cb](https://github.com/colonel-byte/cargoship/commit/a1643cb3a38a6edda63fe5aa2cf672d87f93de54))
* update dagger to 0.21.7 ([#96](https://github.com/colonel-byte/cargoship/issues/96)) ([da2b4f8](https://github.com/colonel-byte/cargoship/commit/da2b4f857320875add6b1a61a9d36eabf2534d5b))


### Build

* **deps:** Bump actions/checkout from 6.0.2 to 6.0.3 ([#85](https://github.com/colonel-byte/cargoship/issues/85)) ([e059838](https://github.com/colonel-byte/cargoship/commit/e0598381202f9fa518e1b0ffc2f8d9564eb29cdc))
* **deps:** Bump actions/checkout from 6.0.3 to 7.0.0 ([#94](https://github.com/colonel-byte/cargoship/issues/94)) ([2c55700](https://github.com/colonel-byte/cargoship/commit/2c55700306c9bf2612ccee98ebad0b005f50e2ef))
* **deps:** Bump actions/setup-go from 6.4.0 to 6.5.0 ([#98](https://github.com/colonel-byte/cargoship/issues/98)) ([6686e60](https://github.com/colonel-byte/cargoship/commit/6686e607f59d268220478d4585ddae6c41201821))
* **deps:** Bump github.com/k0sproject/rig from 0.21.10 to 0.21.11 ([#100](https://github.com/colonel-byte/cargoship/issues/100)) ([8152958](https://github.com/colonel-byte/cargoship/commit/8152958517d74b16d37b3c2050132976d1f0fe5f))
* **deps:** Bump github.com/txn2/txeh from 1.8.0 to 1.8.1 ([#86](https://github.com/colonel-byte/cargoship/issues/86)) ([cc8160e](https://github.com/colonel-byte/cargoship/commit/cc8160ebb763501ba62860d33200084b4926cd20))
* **deps:** Bump github.com/zarf-dev/zarf from 0.76.0 to 0.77.0 ([#83](https://github.com/colonel-byte/cargoship/issues/83)) ([c9edcb8](https://github.com/colonel-byte/cargoship/commit/c9edcb8fd8e08531eeed9f9bd83ca2ba05d38c56))
* **deps:** Bump https://github.com/google/keep-sorted from v0.8.0 to 0.9.0 ([#87](https://github.com/colonel-byte/cargoship/issues/87)) ([682a63b](https://github.com/colonel-byte/cargoship/commit/682a63b555b97c04c331575cff2ac814b66416d7))
* **deps:** Bump k8s.io/client-go from 0.36.1 to 0.36.2 in the k8s group across 1 directory ([#91](https://github.com/colonel-byte/cargoship/issues/91)) ([1138748](https://github.com/colonel-byte/cargoship/commit/11387482588fbe86f9f240fd8529774e0ec85bbd))
* **deps:** Bump oras.land/oras-go/v2 from 2.6.0 to 2.6.1 ([#89](https://github.com/colonel-byte/cargoship/issues/89)) ([b4a51f8](https://github.com/colonel-byte/cargoship/commit/b4a51f8ae1e7b619fea8ad2f4f73d3d69422b8e2))

## [0.4.0](https://github.com/colonel-byte/cargoship/compare/v0.3.0...v0.4.0) (2026-05-23)


### ⚠ BREAKING CHANGES

* add dagger for ci building ([#59](https://github.com/colonel-byte/cargoship/issues/59))

### Features

* add dagger for ci building ([#59](https://github.com/colonel-byte/cargoship/issues/59)) ([2545844](https://github.com/colonel-byte/cargoship/commit/2545844143f8e6b002c1d08631e455a067ee49e0))
* add mage for make like tool ([#63](https://github.com/colonel-byte/cargoship/issues/63)) ([e35aed7](https://github.com/colonel-byte/cargoship/commit/e35aed7198b429f5f5bf3fcc5e87dc8fb749afba))
* change sysctl to create a file ([#62](https://github.com/colonel-byte/cargoship/issues/62)) ([aba7d57](https://github.com/colonel-byte/cargoship/commit/aba7d57b69239ee11aab2b4018672f1d7aa0e6e4))
* **cmd:** expand version debug info ([#68](https://github.com/colonel-byte/cargoship/issues/68)) ([29fd345](https://github.com/colonel-byte/cargoship/commit/29fd345eb2d01230f4a1e9442d6b058372cde588))
* **distro:** update the upgrade logic for rancher ([#66](https://github.com/colonel-byte/cargoship/issues/66)) ([7c4da85](https://github.com/colonel-byte/cargoship/commit/7c4da855420d44e44fc36831cec236ce4287dfbf))
* update version to include deps ([#60](https://github.com/colonel-byte/cargoship/issues/60)) ([9304ae9](https://github.com/colonel-byte/cargoship/commit/9304ae98b7c8e506f1ddd573dbc96cc71d66b9b6))


### Miscellaneous

* **deps:** updates rig version ([#69](https://github.com/colonel-byte/cargoship/issues/69)) ([cf0afc0](https://github.com/colonel-byte/cargoship/commit/cf0afc037e66ec886eb0ac52bc5d28b9b42aa877))
* **mage:** move generate logic to mage ([#70](https://github.com/colonel-byte/cargoship/issues/70)) ([413eea0](https://github.com/colonel-byte/cargoship/commit/413eea0345aed3b30adb5a97c37236598ead4d16))


### CI/CD

* allow building on host system ([20cac43](https://github.com/colonel-byte/cargoship/commit/20cac43bc4b65516f4828d488dde834f2c3ca548))
* remove the mage sub-modules ([#74](https://github.com/colonel-byte/cargoship/issues/74)) ([9c073a4](https://github.com/colonel-byte/cargoship/commit/9c073a4266601a9935e8e459a14d6b5585289a22))
* update dagger deps ([#64](https://github.com/colonel-byte/cargoship/issues/64)) ([96ad0c8](https://github.com/colonel-byte/cargoship/commit/96ad0c834feb236c169c71634c9164db994accd0))


### Build

* **deps:** Bump actions/create-github-app-token from 3.1.1 to 3.2.0 ([#61](https://github.com/colonel-byte/cargoship/issues/61)) ([ac2c0b7](https://github.com/colonel-byte/cargoship/commit/ac2c0b733af9bedef407a769a9d4d12b6314861a))
* **deps:** Bump docker/build-push-action from 7.1.0 to 7.2.0 ([#79](https://github.com/colonel-byte/cargoship/issues/79)) ([a0b4da1](https://github.com/colonel-byte/cargoship/commit/a0b4da139a540ac6440f0637e1677983f4bc05e4))
* **deps:** Bump docker/login-action from 4.1.0 to 4.2.0 ([#80](https://github.com/colonel-byte/cargoship/issues/80)) ([5d69ede](https://github.com/colonel-byte/cargoship/commit/5d69ede09a3a9980d80016e341d5beffc03f3785))
* **deps:** Bump docker/setup-buildx-action from 4.0.0 to 4.1.0 ([#82](https://github.com/colonel-byte/cargoship/issues/82)) ([f147cf5](https://github.com/colonel-byte/cargoship/commit/f147cf53a6dc6ea93507421b348430e1d314eb28))
* **deps:** Bump github.com/containerd/containerd/v2 from 2.2.3 to 2.3.0 ([#73](https://github.com/colonel-byte/cargoship/issues/73)) ([9639439](https://github.com/colonel-byte/cargoship/commit/9639439f51afc00fda7a0d601f93f4e316c02991))
* **deps:** Bump github.com/containerd/containerd/v2 from 2.3.0 to 2.3.1 ([#78](https://github.com/colonel-byte/cargoship/issues/78)) ([e6f1bd1](https://github.com/colonel-byte/cargoship/commit/e6f1bd10f13decef4e0296e5a716aae56ad8b6e5))
* **deps:** Bump github.com/invopop/jsonschema from 0.13.0 to 0.14.0 ([#77](https://github.com/colonel-byte/cargoship/issues/77)) ([d899d71](https://github.com/colonel-byte/cargoship/commit/d899d714fcda4e366b292466dcb754372a61524a))
* **deps:** Bump github.com/magefile/mage from 1.15.0 to 1.17.2 ([#75](https://github.com/colonel-byte/cargoship/issues/75)) ([9ac36d1](https://github.com/colonel-byte/cargoship/commit/9ac36d1ddd2ac990a720ac30566ba9cb0278b15a))
* **deps:** Bump github.com/stoewer/go-strcase from 1.3.0 to 1.3.1 ([#76](https://github.com/colonel-byte/cargoship/issues/76)) ([df7314c](https://github.com/colonel-byte/cargoship/commit/df7314c3b53393bde9eae1bb7882dd7f447663a4))
* **deps:** Bump github.com/zarf-dev/zarf from 0.75.1 to 0.76.0 ([#67](https://github.com/colonel-byte/cargoship/issues/67)) ([589b14f](https://github.com/colonel-byte/cargoship/commit/589b14fba97a810dc0b53d8a62941a4eb35eb2ec))
* **deps:** Bump golangci/golangci-lint-action from 9.2.0 to 9.2.1 ([#81](https://github.com/colonel-byte/cargoship/issues/81)) ([220e939](https://github.com/colonel-byte/cargoship/commit/220e9394ffec1004b8b46d04c724dea2808945b4))
* **deps:** Bump goreleaser/goreleaser-action from 7.2.1 to 7.2.2 ([#71](https://github.com/colonel-byte/cargoship/issues/71)) ([e27ed7b](https://github.com/colonel-byte/cargoship/commit/e27ed7bc1d39c2a230cd5440cc86d7c296ad58d8))
* **deps:** Bump k8s.io/client-go from 0.36.0 to 0.36.1 in the k8s group across 1 directory ([#72](https://github.com/colonel-byte/cargoship/issues/72)) ([920efb9](https://github.com/colonel-byte/cargoship/commit/920efb9976899afd81826ad96dacbc9882a91066))
* **deps:** Bump sigstore/cosign-installer from 4.1.1 to 4.1.2 ([#57](https://github.com/colonel-byte/cargoship/issues/57)) ([3aa3636](https://github.com/colonel-byte/cargoship/commit/3aa36365be6395e9c0e0e81cabd370fcd68a5c2d))

## [0.3.0](https://github.com/colonel-byte/cargoship/compare/v0.2.5...v0.3.0) (2026-05-07)


### ⚠ BREAKING CHANGES

* add proper code attribution ([#55](https://github.com/colonel-byte/cargoship/issues/55))

### Features

* add command to get kubeconfig ([#41](https://github.com/colonel-byte/cargoship/issues/41)) ([ae53fdf](https://github.com/colonel-byte/cargoship/commit/ae53fdf31401b6062552f2373f42e24bc678c118))
* add proper code attribution ([#55](https://github.com/colonel-byte/cargoship/issues/55)) ([e971e89](https://github.com/colonel-byte/cargoship/commit/e971e89a38a7422a64f803d042baec488ef8a366))
* address panic when no config is found ([#51](https://github.com/colonel-byte/cargoship/issues/51)) ([ff86d1a](https://github.com/colonel-byte/cargoship/commit/ff86d1a3cd333fdcedf3332bcfd61063ec57da0d))
* update rig fork ([#49](https://github.com/colonel-byte/cargoship/issues/49)) ([71b9124](https://github.com/colonel-byte/cargoship/commit/71b9124e516bb77ec727800f331b6ab8a4dc20f0))


### CI/CD

* **e2e:** add image files for testing cargoship ([#52](https://github.com/colonel-byte/cargoship/issues/52)) ([9d02b45](https://github.com/colonel-byte/cargoship/commit/9d02b4529c77ffe91b0fd3d546d123885f814ed0))


### Build

* **deps:** Bump github.com/zarf-dev/zarf from 0.75.0 to 0.75.1 ([#46](https://github.com/colonel-byte/cargoship/issues/46)) ([57327f8](https://github.com/colonel-byte/cargoship/commit/57327f88337bfa69ad758dc5e6dd08df1c876d7e))
* **deps:** Bump https://github.com/golangci/golangci-lint from v2.11.4 to 2.12.1 ([#45](https://github.com/colonel-byte/cargoship/issues/45)) ([d791dd0](https://github.com/colonel-byte/cargoship/commit/d791dd0686a6188e6614dfc3096364f35f187680))
* **deps:** Bump https://github.com/golangci/golangci-lint from v2.12.1 to 2.12.2 ([#56](https://github.com/colonel-byte/cargoship/issues/56)) ([8d00775](https://github.com/colonel-byte/cargoship/commit/8d007757e47c38a91f1d63d442f8aba90aecd7ec))

## [0.2.5](https://github.com/colonel-byte/cargoship/compare/v0.2.4...v0.2.5) (2026-05-01)


### CI/CD

* **release:** expand release logic ([10eb37f](https://github.com/colonel-byte/cargoship/commit/10eb37f3c65514159d09cec7b37c18e46f20f33e))


### Build

* **deps:** Bump github.com/Masterminds/semver/v3 from 3.4.0 to 3.5.0 ([#42](https://github.com/colonel-byte/cargoship/issues/42)) ([945d93b](https://github.com/colonel-byte/cargoship/commit/945d93bfc33732157960fbc89571a0e72e81183e))

## [0.2.4](https://github.com/colonel-byte/cargoship/compare/v0.2.3...v0.2.4) (2026-04-29)


### CI/CD

* **release:** change cosign cert ([#35](https://github.com/colonel-byte/cargoship/issues/35)) ([ce4c5be](https://github.com/colonel-byte/cargoship/commit/ce4c5beaec3b56e09216581c9661d9b294f492cc))

## [0.2.3](https://github.com/colonel-byte/cargoship/compare/v0.2.2...v0.2.3) (2026-04-28)


### Features

* rework cosign logic ([#34](https://github.com/colonel-byte/cargoship/issues/34)) ([9c5687f](https://github.com/colonel-byte/cargoship/commit/9c5687f6e9b28676856c4cc1fc7cd6612dfd1635))


### Build

* **deps:** Bump sigstore/cosign-installer from 4.1.0 to 4.1.1 ([#32](https://github.com/colonel-byte/cargoship/issues/32)) ([25cbcdd](https://github.com/colonel-byte/cargoship/commit/25cbcdd7b35821bf2d588ec1679b4636bfd5a19e))

## [0.2.2](https://github.com/colonel-byte/cargoship/compare/v0.2.1...v0.2.2) (2026-04-28)


### CI/CD

* **release:** remove cosign key ([#30](https://github.com/colonel-byte/cargoship/issues/30)) ([2f0f9b0](https://github.com/colonel-byte/cargoship/commit/2f0f9b0045ec76672ac94543d64a5858751b11be))

## [0.2.1](https://github.com/colonel-byte/cargoship/compare/v0.2.0...v0.2.1) (2026-04-28)


### CI/CD

* **release:** add cosign binary ([#28](https://github.com/colonel-byte/cargoship/issues/28)) ([6ba9cee](https://github.com/colonel-byte/cargoship/commit/6ba9ceec196459650de74b8fc501cb545407d2e8))

## [0.2.0](https://github.com/colonel-byte/cargoship/compare/v0.1.0...v0.2.0) (2026-04-27)


### CI/CD

* **release:** add syft action ([#24](https://github.com/colonel-byte/cargoship/issues/24)) ([3b9293e](https://github.com/colonel-byte/cargoship/commit/3b9293ee2bfba660e100fe6bcc1b8df6eb39114b))

## 0.1.0 (2026-04-27)


### Features

* add logic for allowing distro to manage stopping service ([#11](https://github.com/colonel-byte/cargoship/issues/11)) ([73010f5](https://github.com/colonel-byte/cargoship/commit/73010f5d887405c7fb9636de1a402f374d70f08d))
* add reset action ([#19](https://github.com/colonel-byte/cargoship/issues/19)) ([5b3bc07](https://github.com/colonel-byte/cargoship/commit/5b3bc07bd0317788113285412453d40d9c9e52a8))
* **core:** basic logic for bootstrapping ([#1](https://github.com/colonel-byte/cargoship/issues/1)) ([03e1704](https://github.com/colonel-byte/cargoship/commit/03e17041a0d86e5b8ac3074dcfaa56749e36a325))
* **distro:** add kill-all script for k3s ([#12](https://github.com/colonel-byte/cargoship/issues/12)) ([d0bc761](https://github.com/colonel-byte/cargoship/commit/d0bc7612597eaeecd3da6a1d53f63abeff930e2e))
* **distro:** add rke2 1.35.4 ([#13](https://github.com/colonel-byte/cargoship/issues/13)) ([fcf4616](https://github.com/colonel-byte/cargoship/commit/fcf4616eeeadf73b0cf04b584b69641135c30c1f))
* init ([7918478](https://github.com/colonel-byte/cargoship/commit/7918478d83435d4158e5847bf13794a4924a8301))
* run golangci lint ([#16](https://github.com/colonel-byte/cargoship/issues/16)) ([f1be9fa](https://github.com/colonel-byte/cargoship/commit/f1be9fa5b004167c76955fc12e63cb875770ff30))
* **schema:** rework config schema ([#23](https://github.com/colonel-byte/cargoship/issues/23)) ([444214f](https://github.com/colonel-byte/cargoship/commit/444214f7d65a92937f083a6e6a0c7cbf662f58cb))


### CI/CD

* **action:** add check for go mod delta's ([#15](https://github.com/colonel-byte/cargoship/issues/15)) ([9b1a40d](https://github.com/colonel-byte/cargoship/commit/9b1a40d25a055d3efdba753b39354caa62e437c4))
* **commit:** add pr title check ([#14](https://github.com/colonel-byte/cargoship/issues/14)) ([3e071da](https://github.com/colonel-byte/cargoship/commit/3e071daaf965d785256ce756cab2c18d440e8a43))
* **release:** configure to bump minor ([7bbed97](https://github.com/colonel-byte/cargoship/commit/7bbed972b00b2819495523156082f184337d81c6))
* **release:** fix config settings ([88a8fd1](https://github.com/colonel-byte/cargoship/commit/88a8fd18e88acfcfcae54fcbbbee81087e264bc0))
* **release:** remove versioning ([30efbff](https://github.com/colonel-byte/cargoship/commit/30efbff506acffa34ccaab13d9fae9ddd9875490))


### Build

* **deps:** Bump actions/setup-node from 6.3.0 to 6.4.0 ([#21](https://github.com/colonel-byte/cargoship/issues/21)) ([846530b](https://github.com/colonel-byte/cargoship/commit/846530bf1cfc67b9f755e819bc05ace871f860a8))
* **deps:** Bump github.com/invopop/jsonschema from 0.13.0 to 0.14.0 ([#3](https://github.com/colonel-byte/cargoship/issues/3)) ([51e8ace](https://github.com/colonel-byte/cargoship/commit/51e8ace6fde4be678e46b0eafb4bad879f978e6c))
* **deps:** Bump github.com/stoewer/go-strcase from 1.3.0 to 1.3.1 ([#4](https://github.com/colonel-byte/cargoship/issues/4)) ([9ea3635](https://github.com/colonel-byte/cargoship/commit/9ea363549e635a526c1e0be6b5d41b1ab470e164))
* **deps:** Bump googleapis/release-please-action from 4.4.0 to 5.0.0 ([#2](https://github.com/colonel-byte/cargoship/issues/2)) ([0e30fa2](https://github.com/colonel-byte/cargoship/commit/0e30fa282e404f0135edc105708e187abde343c1))
* **deps:** Bump goreleaser/goreleaser-action from 7.1.0 to 7.2.1 ([#22](https://github.com/colonel-byte/cargoship/issues/22)) ([5d094f0](https://github.com/colonel-byte/cargoship/commit/5d094f0285f1012e8357c581368e62fd057a45ca))
