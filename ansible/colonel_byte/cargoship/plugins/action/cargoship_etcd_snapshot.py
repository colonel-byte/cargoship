# Copyright 2026 colonel-byte
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

"""Action plugin for the cargoship_etcd_snapshot module.

It exists to put Ansible's resolved inventory into the module's arguments. Everything it does is
in CargoshipActionBase; see plugins/plugin_utils/projection.py.
"""

from __future__ import absolute_import, division, print_function

__metaclass__ = type

# The cli_flag key on each option is a cargoship extension, not a standard Ansible doc key. It is
# read by generateModuleDocs in magefiles/gen-docs.go to build the parameter-to-flag table on
# docs/ansible/cargoship/module_*.md, and is None for a parameter that renders no flag: one that is the
# command's positional argument, or one consumed before the command line is built. Stock
# ansible-doc and validate-modules are not run against this collection; see
# docs/agent/choice-ansible-module.md.
DOCUMENTATION = r"""
module: cargoship_etcd_snapshot
short_description: Save, list or restore etcd snapshots on the controllers
description:
  - "Runs C(cargoship etcd-snapshot save), C(cargoship etcd-snapshot ls) or C(cargoship etcd-snapshot restore) against the fleet described by an Ansible inventory."
  - "C(save) takes a snapshot on the first controller whose engine is running. C(ls) asks every controller, because a snapshot stays on the controller that took it."
  - "What each controller's engine printed is returned as C(cargoship.snapshots), a list of C(host) and C(output). The text is the engine's own and is not parsed."
  - "K3s, RKE2 and upstream clusters are supported. An upstream cluster needs C(cargoship.etcd.snapshot.enabled) set in its values, and k0s is refused."
  - "C(restore) is experimental. For a production cluster, follow your engine's own restore documentation (K3s, RKE2 or Kubernetes) and not this module. It stops etcd on every controller, restores C(snapshot) on C(host) as the only etcd member, and leaves every other controller stopped, to be reset and joined again. It runs only with C(confirm: true)."
  - "C(save) and C(restore) have no dry run, so under C(--check) the module reports C(skipped: true) and runs nothing. C(ls) changes no host and runs as usual."
version_added: "0.51.0"
author:
  - Allen Conlon (@colonel-byte)
notes:
  - "Set C(run_once: true) and C(delegate_to) on the task. Cargoship converges the whole fleet in a single run, so a play over the fleet's own inventory would otherwise converge it once per host."
  - "Set C(no_log: true) on the task. A binary module has no per-parameter C(no_log), so the task-level setting is what suppresses the arguments and the result."
  - "A parameter left unset renders no flag, so whatever the cargoship configuration file sets still applies. That is why omitting C(distro) leaves the configured one in place."
options:
  inventory:
    description:
      - "The resolved Ansible inventory the module translates into a Cluster document: C(groups), C(hostvars), and a C(cluster) block."
      - "The action plugin fills C(groups) and C(hostvars) in from the play, so a task normally sets only C(cluster)."
      - "Renders no flag of its own. The translated document is passed to the command as C(--config)."
    type: dict
    required: true
    cli_flag: None
  parameters:
    description:
      - "Further module parameters, merged into the ones given directly. It is how the C(cluster) role passes a caller-supplied set without templating a whole task's arguments."
      - "A parameter given both directly and inside C(parameters) is an error naming it."
      - "The action plugin consumes this key; the module never sees it."
    type: dict
    required: false
    cli_flag: None
  command:
    description:
      - "Which subcommand to run. C(save) takes a snapshot, C(ls) lists them, and C(restore) puts one back, which is experimental."
      - "It is the command's positional argument, so it renders no flag."
    type: str
    required: true
    choices:
      - save
      - ls
      - restore
    cli_flag: None
  distro:
    description:
      - "The distro the cluster runs."
    type: str
    required: false
    choices:
      - k3s
      - rke2
      - upstream
    cli_flag: "--distro"
  name:
    description:
      - "What to call the snapshot: lowercase letters, digits and hyphens, starting with a letter or a digit. Cargoship's default is C(on-demand)."
      - "Only C(save) takes it. Given with C(ls) or C(restore) it is an error."
    type: str
    required: false
    cli_flag: "--name"
  host:
    description:
      - "The controller that holds the snapshot and is restored, by hostname or by its address in the inventory."
      - "Required by C(restore), and an error with any other command."
    type: str
    required: false
    cli_flag: "--host"
  snapshot:
    description:
      - "The path of the snapshot file on that controller, as C(ls) shows it."
      - "Required by C(restore), and an error with any other command."
    type: str
    required: false
    cli_flag: "--snapshot"
  confirm:
    description:
      - "Must be C(true) for a C(restore) to run. Unlike the other modules, the task alone is not the confirmation, because a restore replaces the cluster's whole state."
      - "An error with any other command."
    type: bool
    required: false
    cli_flag: "--confirm"
  inventory_path:
    description:
      - "Where to write the generated Cluster document. A private temporary file when unset, removed after a run that succeeded."
      - "A run that fails leaves the document on disk either way, because it is the first thing to look at when a failure reads like the wrong cluster."
    type: str
    required: false
    cli_flag: "--config"
  age_recipient:
    description:
      - "Age public keys used to encrypt registry credentials written into the generated inventory document."
      - "Consumed while that document is written, so it renders no flag."
    type: list
    elements: str
    required: false
    cli_flag: None
  age_recipients_file:
    description:
      - "Files holding age public keys, read for the same purpose as C(age_recipient)."
    type: list
    elements: str
    required: false
    cli_flag: None
  log_level:
    description:
      - "Cargoship's log level. Defaults to C(debug) when the play runs with C(-v)."
    type: str
    required: false
    cli_flag: "--log-level"
  log_format:
    description:
      - "Cargoship's log format."
    type: str
    required: false
    cli_flag: "--log-format"
  log_file:
    description:
      - "Whether to always write a full-verbosity debug log to a file on the management node, regardless of log level."
    type: bool
    required: false
    cli_flag: "--log-file"
"""

EXAMPLES = r"""
- name: Save an etcd snapshot before an upgrade
  colonel_byte.cargoship.cargoship_etcd_snapshot:
    command: save
    distro: rke2
    name: pre-upgrade
    inventory:
      cluster:
        name: bubbles
        loadbalancer: bubbles-kc.test.com
  delegate_to: localhost
  run_once: true
  no_log: true

- name: List the snapshots every controller holds
  colonel_byte.cargoship.cargoship_etcd_snapshot:
    command: ls
    distro: rke2
    inventory:
      cluster:
        name: bubbles
        loadbalancer: bubbles-kc.test.com
  delegate_to: localhost
  run_once: true
  no_log: true
  register: snapshots

- name: Restore a snapshot on the controller that holds it (experimental)
  colonel_byte.cargoship.cargoship_etcd_snapshot:
    command: restore
    distro: rke2
    host: kc0
    snapshot: /var/lib/rancher/rke2/server/db/snapshots/pre-upgrade-kc0-1767225600
    confirm: true
    inventory:
      cluster:
        name: bubbles
        loadbalancer: bubbles-kc.test.com
  delegate_to: localhost
  run_once: true
  no_log: true
"""

from ansible_collections.colonel_byte.cargoship.plugins.plugin_utils.projection import (
    CargoshipActionBase,
)


class ActionModule(CargoshipActionBase):
    pass
