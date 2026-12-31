#!/bin/sh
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

# Run by cargoship over SSH, as root, after it has written the snapshot script and its units to a
# controller. It is not installed on the host.
#
# It changes the host: it reloads systemd, then enables and restarts the one timer. The restart
# is what makes a changed schedule take effect on a timer that was already waiting.
set -eu

systemctl daemon-reload
systemctl enable cargoship-etcd-snapshot.timer
systemctl restart cargoship-etcd-snapshot.timer
