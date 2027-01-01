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

# Installed by cargoship, from types/distrocfg/etcd-snapshot in its source. Do not edit it on a
# host: the next apply rewrites it. It is the same on every host.
#
# Saves a snapshot of this controller's etcd member, then deletes the oldest scheduled snapshots
# past the retention count. It changes the host: it writes one file under snapshot_dir and may
# delete older ones there. Nothing else is touched, and etcd keeps serving throughout.
#
# Run by cargoship-etcd-snapshot.service. To take one by hand, with a name of your own, which the
# retention below never deletes:
#
#   cargoship-etcd-snapshot pre-upgrade
#
# To list the snapshots this controller holds, which changes nothing on the host:
#
#   cargoship-etcd-snapshot --list
set -eu

# snapshot_dir and retention, as the cluster's cargoship.etcd.snapshot values set them.
. /etc/cargoship/etcd-snapshot.conf

scheduled_name=etcd-snapshot
snapshot_name="${1:-$scheduled_name}"
etcd_manifest=/etc/kubernetes/manifests/etcd.yaml
etcd_pki=/etc/kubernetes/pki/etcd

# List mode reads the directory and stops, before anything below can write to the host. It comes
# ahead of the etcd check so the snapshots can still be found on a controller whose etcd is gone.
# "ls -t" lists newest first, with each file's size and modification time.
if [ "$snapshot_name" = "--list" ]; then
  if [ ! -d "$snapshot_dir" ]; then
    echo "no snapshots: $snapshot_dir does not exist yet"
    exit 0
  fi
  echo "snapshots in $snapshot_dir:"
  ls -lht "$snapshot_dir"
  exit 0
fi

# A controller with no etcd static pod has nothing to save: kubeadm has not initialised it yet,
# or the cluster runs an external etcd. Not a failure, or the timer would report one every run.
if [ ! -e "$etcd_manifest" ]; then
  echo "no etcd static pod on this host, nothing to snapshot"
  exit 0
fi

# 0700 because a snapshot holds every Secret in the cluster.
mkdir -p "$snapshot_dir"
chmod 0700 "$snapshot_dir"

# The host and the time make the name unique, so a snapshot never overwrites another.
snapshot_file="$snapshot_dir/$snapshot_name-$(hostname -s)-$(date +%s).db"

# The healthcheck client certificate is the one kubeadm issues for exactly this: it may read
# from etcd and nothing else. etcdctl writes to a .part file and renames it once the snapshot
# is complete, so an interrupted run leaves nothing that looks like a snapshot.
/usr/local/bin/etcdctl \
  --endpoints=https://127.0.0.1:2379 \
  --cacert="$etcd_pki/ca.crt" \
  --cert="$etcd_pki/healthcheck-client.crt" \
  --key="$etcd_pki/healthcheck-client.key" \
  snapshot save "$snapshot_file"
echo "saved $snapshot_file"

# Delete the scheduled snapshots older than the newest $retention. This runs only after a save
# succeeded (set -e), so a controller whose etcd is failing keeps the snapshots it has.
# "ls -t" lists newest first, and "tail" skips the ones to keep.
for old_snapshot in $(ls -1t "$snapshot_dir/$scheduled_name"-*.db 2>/dev/null | tail -n "+$((retention + 1))"); do
  rm -f "$old_snapshot"
  echo "deleted $old_snapshot"
done
