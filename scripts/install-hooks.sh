#!/usr/bin/env bash
# install-hooks.sh — opt-in activation of the kit's git hooks.
# Points git at the kit's hooks: `git config --local core.hooksPath .githooks`, which activates every
# hook there: the retro-enforcement pre-push gate, the client-identifier guard at commit time (pre-commit
# and commit-msg: the staged changes and the message, before a local commit exists), and post-merge /
# post-checkout / post-rewrite / post-commit, which regenerate the kit's generated state (BUILD-STATE.md, retros/INDEX.md,
# toolbelt/INDEX.md — not committed, R10-D1) with toolbelt/kit-state.sh after every pull, checkout,
# rebase/amend and commit. The install runs post-merge once
# so the state is materialized right away. It also sets the git merge driver `merge.registry-json.driver`
# (scripts/registry-merge.sh) that .gitattributes names for go/internal/mcpn4/registry/registry.json, so two
# branches that each append a tool merge by tool name; --uninstall unsets it again when it is still the
# kit's value. The hooks ship INERT; this is what makes them live in a
# clone. Per-clone and reversible. [ev: retro ledger-generated-not-committed]
#
# Usage:
#   scripts/install-hooks.sh              # activate (set core.hooksPath = .githooks)
#   scripts/install-hooks.sh --force      # activate even over a pre-existing CUSTOM hooksPath; the old value is
#                                         # recorded in the local git config key n4kit.previous-hookspath (one line says so)
#   scripts/install-hooks.sh --uninstall  # deactivate (unset the core.hooksPath we set; when --force recorded a previous
#                                         # one, set that back instead and drop the record)
#   scripts/install-hooks.sh --check      # read-only: exit 0 when core.hooksPath and every git config key the installer
#                                         # writes (the merge driver) match; else exit 1, one line per missing or different
#                                         # item, each naming the fix. The keys are the table the installer writes (#1535)
#   scripts/install-hooks.sh --ensure     # repair: when core.hooksPath already is .githooks, write only the missing or
#                                         # different kit keys, one line each; silent when nothing is to do. An unset or
#                                         # custom core.hooksPath is left alone (exit 0): --ensure never opts a clone in and
#                                         # never overrides a custom hooksPath. It does not run post-merge: post-merge runs it
# --check and --ensure take no other option. .githooks/post-merge runs --ensure after every pull (not after a commit,
# rewrite or checkout: those set INSTALL_HOOKS_ENSURE=0), so a clone that ran the installer once keeps the kit's git config
# current; a failure there is one `install-hooks: WARN` line and never blocks git. scripts/ci-local.sh --changed prints a WARN
# when --check fails (a local run only; skipped when CI is set).
#
# git IS used here on purpose: this is NOT a toolbelt/ check script, so the kit-links L2 rule
# ("no toolbelt script invokes git") does not apply — the installer lives under scripts/.
#
# Exit: 0 done (--check: everything matches) · 1 only with --check: something is missing or different ·
#       2 unknown argument, --check/--ensure with another option, or not a git repository · 3 refused (a custom core.hooksPath without --force,
#       or one that cannot be read) or no Go toolchain · else the exit status of the git command or of the
#       .githooks/post-merge that failed
#
# WHICH CLONE (#1538): every mode acts on the clone this script lives in, whatever the working directory. Run from
# another repository (a SessionStart hook does: `bash <kit>/scripts/install-hooks.sh --check`) it never reads or writes
# that repository's config; it is exit 2 when the script's own directory is not inside a git clone. The clone is found
# from the path the script was started by (a `scripts` directory that is itself a symlink counts as part of the clone
# that holds it), not from the Go module it builds with.
#
# Implementation: the Go module at <repo>/go (go/internal/hookinstall). This wrapper is the stable entry point:
# go/go-tool.sh `go_tool_bin` builds go/bin/install-hooks when the binary is missing or older than a Go source,
# then this script execs it from the root of the clone it lives in (the repository being configured).
# Needs `go` on PATH to build; no Go toolchain or a failed build is exit 3.
set -u

# The clone to configure: the parent of the directory this script was started from. ${var%/*} (not `cd ..`) keeps a
# symlinked scripts/ inside the clone that tracks it; a script that is itself a symlink is followed to its target.
src="${BASH_SOURCE[0]}"; [ ! -L "$src" ] || src="$(readlink -f "$src")"
sdir="$(cd "$(dirname "$src")" && pwd)"
clone="$(git -C "${sdir%/*}" rev-parse --show-toplevel 2>/dev/null)" \
  || { printf 'install-hooks: %s is not inside a git clone\n' "$sdir" >&2; exit 2; }
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/.." && pwd)/go"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
. "$here/lib/cli.sh" || exit 3
cli_name install-hooks
[ -f "$GO_DIR/go-tool.sh" ] || die "$EXIT_PREREQ" "no Go module at $GO_DIR (go-tool.sh missing)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" install-hooks)" || exit "$EXIT_PREREQ"
cd "$clone" || exit 2
exec "$BIN" "$@"
