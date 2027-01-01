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

# Run by cargoship over SSH, as root, on the one controller an etcd snapshot is restored on, after
# stop-datastore.sh has run on every controller. It is not installed on the host. Experimental.
#
# cargoship sets snapshot_file on a line above this script, to a path it has already checked.
#
# It changes the host, and replaces the cluster's whole state:
#   - the etcd data directory is renamed to <dir>.before-restore-<unix time>, and kept
#   - a new data directory is written from the snapshot, holding this controller as the only member
#   - the etcd and kube-apiserver manifests are moved back, so the kubelet starts both again
# To undo it: run stop-datastore.sh's steps, move the renamed directory back, and return the manifests.
set -eu

manifest_dir=/etc/kubernetes/manifests
stopped_dir=/etc/kubernetes/cargoship-restore
etcd_manifest="$stopped_dir/etcd.yaml"

# Refuse to write under a running etcd, which stop-datastore.sh is there to prevent.
if [ ! -e "$etcd_manifest" ] || pgrep -x etcd >/dev/null; then
  echo "etcd has not been stopped on this host: $etcd_manifest is missing or etcd is running" >&2
  exit 1
fi

# kubeadm writes each etcd flag as a line of its own, "    - --name=kc0", so the member's name,
# peer URL and data directory are read from the manifest and not worked out again.
member_name=$(sed -n 's/^ *- --name=//p' "$etcd_manifest")
peer_url=$(sed -n 's/^ *- --initial-advertise-peer-urls=//p' "$etcd_manifest")
data_dir=$(sed -n 's/^ *- --data-dir=//p' "$etcd_manifest")
if [ -z "$member_name" ] || [ -z "$peer_url" ] || [ -z "$data_dir" ]; then
  echo "could not read --name, --initial-advertise-peer-urls and --data-dir from $etcd_manifest" >&2
  exit 1
fi

# Restored data starts at the snapshot's revision, which is older than what the cluster's
# controllers have already seen, and a watch cache that is ahead of etcd serves stale objects.
# Bumping the revision far past anything seen, and marking the rest compacted, makes every
# client list again. An etcdutl too old to know the flags restores without them.
revision_flags=""
if /usr/local/bin/etcdutl snapshot restore --help 2>&1 | grep -q -- --bump-revision; then
  revision_flags="--bump-revision 1000000000 --mark-compacted"
fi

# The old data is renamed and never deleted, so a wrong restore can be undone by hand.
old_data_dir="$data_dir.before-restore-$(date +%s)"
data_owner=$(stat -c %u:%g "$data_dir")
mv "$data_dir" "$old_data_dir"
echo "kept the old etcd data as $old_data_dir"

# A one-member cluster: the other controllers' etcd members are not in it, and rejoin later.
# revision_flags is unquoted on purpose, so that it splits into its words or into nothing.
/usr/local/bin/etcdutl snapshot restore "$snapshot_file" \
  --name "$member_name" \
  --initial-cluster "$member_name=$peer_url" \
  --initial-advertise-peer-urls "$peer_url" \
  --data-dir "$data_dir" \
  $revision_flags

# etcdutl ran as root; give the new directory the owner the old one had.
chown -R "$data_owner" "$data_dir"

for manifest in etcd.yaml kube-apiserver.yaml; do
  if [ -e "$stopped_dir/$manifest" ]; then
    mv "$stopped_dir/$manifest" "$manifest_dir/$manifest"
  fi
done
echo "restored $snapshot_file as member $member_name, and returned the manifests to $manifest_dir"
