#!/usr/bin/env bash
# doctor.sh — the one doctor command of the developer environment (kit issue #1552): one PASS, WARN or FAIL row per
# check, with the fix, so a module developer setting up a machine runs one command, not preflight, host-budget,
# install-hooks --check, check-skill-drift and the signing checks one by one.
#
# Usage:
#   scripts/doctor.sh [--json] [--strict] [--jvm-dir <dir>] [--niagara-home <dir>]... [--niagara-root <dir>]...
#                     [--kit <dir>] [--timeout <duration>]
#     --json            one JSON document {rows, summary, exit} instead of the text rows
#     --strict          a WARN row fails too (exit 1)
#     --jvm-dir <dir>   where to look for a JDK 8 (default: preflight's /usr/lib/jvm, then JAVA_HOME)
#     --niagara-home    a Niagara installation to count (repeatable; $NIAGARA_HOME counts too)
#     --niagara-root    a directory whose subdirectories are searched for installations (default /mnt/c/Niagara)
#     --kit <dir>       the kit checkout whose check scripts run (default: the one this script lives in)
#     --timeout <d>     the limit of each check script (default 2m0s)
#
# Rows (id): java8 · niagara-installs · signing-config · disk-gocache · git-hooks · skills-drift · gh-auth
#   java8, disk-gocache, git-hooks and skills-drift run the kit's own checks (toolbelt/preflight.sh,
#   toolbelt/host-budget.sh, scripts/install-hooks.sh --check, scripts/check-skill-drift.sh --all) and map their
#   exit codes; niagara-installs reads each installation's modules/baja.jar the way check-target-version does.
#   PRIVATE MATERIAL: signing-config checks that the *.signing.xml profile files under ~/.tridium/security and
#   ~/.config/n4-signing EXIST and are readable, by path and stat; their content is never opened, read, hashed or
#   printed (toolbelt/signing-doctor.sh validates a certificate and key: run it by hand). gh-auth is the exit code
#   of `gh auth status` only; its output is discarded.
#
# Exit: 0 every row passes (WARN rows too, unless --strict) · 1 any FAIL row (or WARN under --strict) · 2 usage ·
#       3 environment (no Go module, no Go toolchain to build the command, a failed build)
#
# Implementation: the Go module at <repo>/go (go/internal/kitdoctor). This wrapper is the stable entry point:
# go/go-tool.sh `go_tool_bin` builds go/bin/kit-doctor when the binary is missing or older than a Go source,
# then this script execs it. Needs `go` on PATH to build.
set -u

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$SCRIPT_DIR/.." && pwd)"
GO_DIR="$REPO/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'doctor: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" kit-doctor)" || exit 3
# --kit comes first so a --kit in "$@" wins.
exec "$BIN" --kit "$REPO" "$@"
