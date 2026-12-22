#!/usr/bin/env bash
# template-drift.sh — which kit fixes a module's own copy of a template lacks (issue #1572).
#
# A module built from templates/dashboard-login or templates/service-job carries the template's classes; a fix made to
# the template later (the login's first screen, the export's cells) never reaches it. For each module root below the
# paths given this reads the sources (read-only), fingerprints the known template classes and methods as token runs
# (comments and white space ignored, string literals folded, so a module's own names do not matter), and prints the
# template the code came from, the shape found (old: a kit fix is missing; current: every fix is in, as a copy) and
# `kit-common=yes` when the module already calls the shared cores of templates/kit-common instead of its own copy.
# The fingerprints are data in go/internal/templatedrift (taken from the template history); a run never reads git.
# A class whose code matches no known shape is `unknown` (edited by hand) and is not judged. [ev: issue #1572]
#
# Usage:  template-drift.sh [--summary] <path>...
#   <path>      a module root, or a directory with module roots below it (a root holds <Module>-rt|ux|wb|se parts
#               with src/); build, .gradle, .git, node_modules and _backups are not searched
#   --summary   print only the last line: no path is named (a sweep over client folders reports counts, not paths)
#   Rows:  <root>
#            <template>  old|current  kit-common=yes|no
#              missing  <fix-id>  <File>.java: <what the module lacks>
#              unknown  <fix-id>  <File>.java: matches no known shape of the template (edited by hand)
#          template-drift: roots=<n> drift=<n> dashboard-login-old=<n> service-job-old=<n>
# Exit:   0 every template copy found is current (or no module holds template code) · 1 an old shape was found ·
#         2 usage · 3 no module root below any path given · 4 INCOMPLETE: a folder or source that exists could not
#         be read (stderr names it and the cause, without the path under --summary; the last line ends
#         `unreadable=<n>  ->  INCOMPLETE`). An old shape found in what was read still exits 1.
# To fix a module: replace the copied code with the adapters of the current template (templates/dashboard-login,
# templates/service-job) and the kitCommon module (templates/kit-common, its UPGRADE.md); build-n4-module-kit/BUILD-LOOP.md.
#
# Implementation: go/cmd/template-drift + go/internal/templatedrift. This wrapper is the stable entry point:
# go/go-tool.sh `go_tool_bin` builds go/bin/template-drift when it is missing or older than a Go source, then this
# script execs it. Needs `go` on PATH to build (exit 3 otherwise). VCS-free by design.
set -u
# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'template-drift: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" template-drift)" || exit 3
exec "$BIN" "$@"
