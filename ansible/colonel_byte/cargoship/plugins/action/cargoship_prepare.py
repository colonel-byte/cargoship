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

"""Action plugin for the cargoship_prepare module.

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
module: cargoship_prepare
short_description: Deprecated, use cargoship_apply. Ready the hosts for an install
description:
  - "Runs C(cargoship prepare) against the fleet described by an Ansible inventory."
  - "Deprecated, and will be removed: use C(cargoship_apply), which runs the same preparation itself. The only files it uploads are the SELinux modules the package carries, and it reboots any host that gains a kernel module without draining it. On a running cluster use C(cargoship_apply), which drains a node first."
  - "It takes no key material: it neither reads an encrypted value nor writes a kubeconfig, so there is no vault password and no age identity to name."
version_added: "0.26.0"
author:
  - Allen Conlon (@colonel-byte)
notes:
  - "Set C(run_once: true) and C(delegate_to) on the task. Cargoship converges the whole fleet in a single run, so a play over the fleet's own inventory would otherwise converge it once per host."
  - "Set C(no_log: true) on the task. A binary module has no per-parameter C(no_log), so the task-level setting is what suppresses the arguments and the result."
  - "A parameter left unset renders no flag, so whatever the cargoship configuration file sets still applies."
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
  package:
    description:
      - "The distro package that says what the hosts need. It is read on the management node and not uploaded."
      - "The positional argument of the command, so it renders no flag."
    type: str
    required: true
    cli_flag: None
  concurrency:
    description:
      - "How many hosts to work on at once."
    type: int
    required: false
    cli_flag: "--concurrency"
  upload_limit:
    description:
      - "The most to upload per second, across all hosts together, as a size such as C(512KiB) or C(4MiB)."
      - "Unset, the C(distro.upload_limit) key of the cargoship configuration file applies, and with neither there is no limit."
    type: str
    required: false
    cli_flag: "--upload-limit"
  strict_values:
    description:
      - "Whether to refuse a package whose values hold a key under C(cargoship) that this version of cargoship does not know. Refused before any phase has written to a host. Unset or false, such a key is warned about and skipped."
    type: bool
    required: false
    cli_flag: "--strict-values"
  values:
    description:
      - "Package values files to apply, one flag per entry."
    type: list
    elements: str
    required: false
    cli_flag: "--values"
  timeout:
    description:
      - "How long one batch of hosts may spend on a step before the run fails, as a Go duration such as C(45m)."
      - "Uploading files and images to the hosts is not limited by it."
    type: str
    required: false
    cli_flag: "--timeout"
  receipt_path:
    description:
      - "Where to write a JSON record of the run. Takes the C({command}) and C({timestamp}) placeholders."
      - "The record names every host."
    type: str
    required: false
    cli_flag: "--receipt-path"
  architecture:
    description:
      - "The architecture of the package and its images, when it is not the management node's own."
    type: str
    required: false
    cli_flag: "--architecture"
  tmpdir:
    description:
      - "The directory to use for intermediate files."
    type: str
    required: false
    cli_flag: "--tmpdir"
  cache_dir:
    description:
      - "The location of the package cache directory."
    type: str
    required: false
    cli_flag: "--cache-dir"
  public_key:
    description:
      - "The public key the package signature is verified against."
    type: str
    required: false
    cli_flag: "--key"
  verify:
    description:
      - "When to verify the package signature."
      - "Verification is key-based. A Cosign key pair is cargoship's only signing method; keyless (Fulcio/OIDC) verification was removed because it needs network an air-gapped management node does not have."
    type: str
    required: false
    choices:
      - never
      - if-possible
      - always
    cli_flag: "--verify"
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
- name: Ready the hosts for an install
  colonel_byte.cargoship.cargoship_prepare:
    package: /srv/staging/rke2-1.31.tar.zst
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
