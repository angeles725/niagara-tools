#!/usr/bin/env bash
# launcher.sh — a launcher: its logic moved to Go, so a line cite into it points at nothing.
set -u
here="$(cd "$(dirname "$0")" && pwd)"
. "$here/go-tool.sh"
bin="$(go_tool_bin "$here/go" build-module)" || exit 3
exec "$bin" "$@"
