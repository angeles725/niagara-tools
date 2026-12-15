#!/usr/bin/env bash
# changelog-gate.sh — fails a range that changes kit behaviour without a CHANGELOG entry, or that adds a line inside
# CHANGELOG.md's `## [Unreleased]` outside a release (CONTRIBUTING.md § 6.2).
#
# Behaviour = a changed path under go/, build-n4-module-kit/, tools/ or scripts/, except the retro gate's own exclusions
# (go/bin/, build-n4-module-kit/BUILD-STATE(.src).md, ledger.d/, retros/). Tests and docs under those trees
# count. An entry is ONE of:
#   - a changelog.d/<YYYY-MM-DD>-<slug>.md fragment added (or edited) in the range: line 1 is a Keep a Changelog
#     heading (### Added|Changed|Deprecated|Removed|Fixed|Security [— <title>]), each heading has a '- ' bullet;
#   - in a release range only (it deletes a changelog.d/ fragment or changes VERSION), a non-blank line added strictly
#     inside CHANGELOG.md's `## [Unreleased]` section (an older release section does not count); outside a
#     release such a line fails the range whatever else it carries, since parallel PRs conflict on it;
#   - a `Changelog: none (<reason>)` trailer in any commit of the range (reason: non-empty, one printable line,
#     at most 120 characters).
# A malformed fragment or `Changelog:` line fails the range even when it changes no behaviour (fail closed).
# git IS used (by the Go binary): this is a scripts/ helper, not a toolbelt/ script (kit-links L2).
# Run by ci.yml over origin/main..HEAD; the Go pre-push gate (.githooks/pre-push) runs the same check in process
# over the whole branch (its merge base with origin/main to the pushed commit), not the remote→local delta of a
# force-push: a fixup that touches only a script, folded into a commit carrying a fragment, passes.
#
# Implementation: go/internal/changelog, built on demand by go/go-tool.sh `go_tool_bin`.
# Usage:  changelog-gate.sh --range <base>..<head>     (run inside the repository)
# Exits:  0 pass / not applicable · 1 no entry, an [Unreleased] line outside a release, or a malformed fragment or trailer · 2 usage (wrong arguments, a
#         malformed range) · 3 environment (git missing or failing, no Go toolchain or a failed build)
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/.." && pwd)/go"
# shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
. "$here/lib/cli.sh" || exit 3
cli_name changelog-gate
[ -f "$GO_DIR/go-tool.sh" ] || die "$EXIT_PREREQ" "no Go module at $GO_DIR (go-tool.sh missing)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" changelog-gate)" || exit "$EXIT_PREREQ"
exec "$BIN" "$@"
