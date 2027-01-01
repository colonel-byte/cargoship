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

# Run by cargoship over SSH, as root, on a controller of a cluster that has turned scheduled
# snapshots off, and on every controller during a reset. It is not installed on the host.
#
# It changes the host: it stops and disables the timer, deletes the four files cargoship wrote,
# and reloads systemd. The snapshot directory is not touched, on purpose: the snapshots are the
# one thing worth having once the timer, or the cluster, is gone.
set -eu

# Fails harmlessly on a host whose timer was never enabled. It comes before the delete because
# systemd needs the unit file to find the link "systemctl enable" made.
systemctl disable --now cargoship-etcd-snapshot.timer || true

rm -f /etc/systemd/system/cargoship-etcd-snapshot.timer
rm -f /etc/systemd/system/cargoship-etcd-snapshot.service
rm -f /usr/local/bin/cargoship-etcd-snapshot
rm -f /etc/cargoship/etcd-snapshot.conf

systemctl daemon-reload
