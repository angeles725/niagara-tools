#!/usr/bin/env bash
# retro-issues.sh — retro deltas are GitHub issues (CONTRIBUTING.md § 6.3): file the mcp-n4 / build-n4-module deltas of
# retros as issues, scrubbed against the private client denylist, deduplicated by marker and by meaning.
#
# Usage: retro-issues.sh [--apply [--write-back]] [--area mcp-n4|build-n4-module] [--alias <stem>=<ALIAS>]...
#                        [--only <id>[,<id>...]]... [--new <id>[,<id>...]]... [--dup-threshold <0..1>] <retro.md>...
#        retro-issues.sh --auto [--if-filled] [--alias <stem>=<ALIAS>]... <retro.md>...
#        retro-issues.sh --check            list the retro-delta issues still open (exit 1 when any)
#        retro-issues.sh --check-unlinked [<retro.md>...|all]   the offline CI gate (below)
#   Default is a dry run: it prints the planned issues and calls only read-only gh commands.
#   With no denylist the dry run sends no search term to GitHub (dedup uses the markers only); --apply needs one.
#   A retro outside the kit needs --alias <stem>=<ALIAS> so its stem never reaches GitHub.
#   --auto is --apply --write-back for the moment a retro is filled in: it files only when gh is authenticated and the
#   denylist exists; otherwise it files nothing and prints ONE line naming what is missing and the exact command to run
#   later (exit 0, never silent). Any non-empty RETRO_ISSUES_NO_AUTO (1, but also 0 or no) opts out the same way. --if-filled keeps it silent when the retro
#   has no delta row without an issue (a fresh new-retro stub; its <placeholder> rows are never filed). new-retro.sh runs
#   `--auto --if-filled` on the stub it writes (skip it with new-retro.sh --no-issues).
#   --check-unlinked needs no gh and no denylist (CI runs it): it lists every kit delta row (the rows the filer would
#   file) with no trailing #N that is not APPLIED/DISMISSED, exit 1 when any. `all` (the default) checks the retros under
#   retros/ and the sibling mcp-n4-kit/retros whose review-status is pending, and the open-marked rows of the folded ones;
#   a retro named on the command line is checked whatever its status.
#   A folded retro is history: the filer and --check-unlinked skip all its rows (counted as "skipped (history)") except
#   the ones whose delta cell starts with OPEN, DEFERRED or PARTLY APPLIED (bold allowed): those are still open, so they
#   are filed (and checked) like the rows of a pending retro. This holds for a folded retro named on the command line too.
# exit:  0 planned / done · 1 an issue refused by the scrub, a gh failure under --apply, open issues under --check, or unlinked rows under --check-unlinked · 2 usage (a bad command line, a refused or doubled --alias) · 3 environment
#
# Implementation: the Go module at <repo>/go (go/internal/retroissues); go/go-tool.sh builds go/bin/retro-issues on demand.
# This script is VCS-free by design — version control is never invoked (kit-links L2).
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'retro-issues: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" retro-issues)" || exit 3
RETRO_ISSUES_KIT_ROOT="$(cd "$here/.." && pwd)" exec "$BIN" "$@"
