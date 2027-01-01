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

# Run by cargoship over SSH, as root, on every controller before an etcd snapshot is restored on
# one of them. It is not installed on the host. Experimental.
#
# It changes the host: it moves the etcd and kube-apiserver static pod manifests out of the
# kubelet's manifest directory, which makes the kubelet stop both, and waits for them to exit.
# Nothing is deleted, and the kubelet and every other pod keep running. Moving the two files back
# to /etc/kubernetes/manifests starts etcd and the API server again.
set -eu

manifest_dir=/etc/kubernetes/manifests
stopped_dir=/etc/kubernetes/cargoship-restore

# 0700 because the manifests name the paths of the cluster's keys.
mkdir -p "$stopped_dir"
chmod 0700 "$stopped_dir"

# A manifest that is already in stopped_dir was moved by an earlier run, and is left there.
for manifest in etcd.yaml kube-apiserver.yaml; do
  if [ -e "$manifest_dir/$manifest" ]; then
    mv "$manifest_dir/$manifest" "$stopped_dir/$manifest"
    echo "moved $manifest_dir/$manifest to $stopped_dir"
  fi
done

# The kubelet notices a removed manifest within about twenty seconds and then stops the pod.
# Restoring under a running etcd would corrupt it, so wait until both processes are gone.
seconds_waited=0
while pgrep -x etcd >/dev/null || pgrep -x kube-apiserver >/dev/null; do
  if [ "$seconds_waited" -ge 120 ]; then
    echo "etcd or kube-apiserver is still running after 120 seconds" >&2
    exit 1
  fi
  sleep 2
  seconds_waited=$((seconds_waited + 2))
done
echo "etcd and kube-apiserver have stopped"
