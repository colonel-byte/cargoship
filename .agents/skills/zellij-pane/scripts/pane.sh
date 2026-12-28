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

# Shows a command in one small zellij pane below the current one, without taking the focus.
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

rows_of() {
  panes | jq --arg id "${1#terminal_}" '.[] | select((.is_plugin | not) and (.id | tostring) == $id) | .pane_rows'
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

id=$(zellij run --no-focus --direction down --name "$name" --cwd "$PWD" -- "$@")

# zellij sets an exact size on floating panes only, so a tiled one is shrunk a step at a time.
now=$(rows_of "$id")
while [ "$now" -gt "$rows" ]; do
  zellij action resize decrease up --pane-id "$id"
  before=$now
  now=$(rows_of "$id")
  if [ "$now" -ge "$before" ]; then
    break
  fi
done

# The last step can go below the size asked for.
if [ "$now" -lt "$rows" ]; then
  zellij action resize increase up --pane-id "$id"
fi

echo "$id"
