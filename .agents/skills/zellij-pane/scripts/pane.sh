#!/usr/bin/env bash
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

# Shows a command in one small zellij pane in the bottom right corner of the tab, without taking the
# focus. The pane floats, pinned, over the right half of whatever is tiled there.
# Usage: pane.sh <name> <rows> <command> [args...]
# Prints the pane's ID. A pane of this tab with the same name and command is reused while it runs, and
# replaced once it has finished.
set -euo pipefail

if [ $# -lt 3 ] || ! [[ $2 =~ ^[1-9][0-9]*$ ]]; then
  echo "usage: pane.sh <name> <rows> <command> [args...]" >&2
  exit 2
fi
if [ -z "${ZELLIJ_SESSION_NAME:-}" ] || [ -z "${ZELLIJ_PANE_ID:-}" ]; then
  echo "not inside zellij: run the command in a terminal instead" >&2
  exit 1
fi

name=$1
rows=$2
shift 2

# Two calls at once would both find no pane and open one each. macOS has no flock, and goes without.
if command -v flock >/dev/null; then
  exec 9<"$0"
  flock 9
fi

panes() {
  zellij action list-panes --json --all
}

# tab_edge prints how far the tiled panes of this tab reach along one axis: "x columns" for the
# right edge, "y rows" for the bottom one. Floating panes are left out, since they sit on top.
tab_edge() {
  panes | jq --arg self "$ZELLIJ_PANE_ID" --arg origin "pane_$1" --arg size "pane_$2" '
    map(select(.is_plugin | not))
    | (map(select((.id | tostring) == $self)) | first | .tab_id) as $tab
    | map(select(.tab_id == $tab and (.is_floating | not)) | .[$origin] + .[$size])
    | max'
}

# The title alone does not say whose a pane is, because the program in it can change it. zellij records
# the command itself. Only this tab is searched, so that another session's pane is left alone.
existing=$(panes | jq -r --arg name "$name" --arg command "$*" --arg self "$ZELLIJ_PANE_ID" '
  map(select(.is_plugin | not))
  | (map(select((.id | tostring) == $self)) | first | .tab_id) as $tab
  | .[]
  | select(.tab_id == $tab and .title == $name and .terminal_command == $command)
  | "terminal_\(.id) \(.exited)"')

while read -r id exited; do
  [ -n "$id" ] || continue
  if [ "$exited" = false ]; then
    echo "$id"
    exit 0
  fi
  zellij action close-pane --pane-id "$id"
done <<<"$existing"

# A floating pane takes an exact place and size, which a tiled one does not. It is half the tab
# wide, and two rows taller than asked for, which is its frame.
right=$(tab_edge x columns)
bottom=$(tab_edge y rows)
width=$((right / 2))
height=$((rows + 2))
if [ "$height" -gt "$bottom" ]; then
  height=$bottom
fi

id=$(zellij run --no-focus --floating --pinned true \
  --x "$((right - width))" --y "$((bottom - height))" --width "$width" --height "$height" \
  --name "$name" --cwd "$PWD" -- "$@")

echo "$id"
