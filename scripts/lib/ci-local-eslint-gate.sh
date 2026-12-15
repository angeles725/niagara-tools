#!/usr/bin/env bash
# shellcheck shell=bash
# lib/ci-local-eslint-gate.sh — the eslint gate of `scripts/ci-local.sh --changed` (go/internal/cisteps/gates.go runs it as
# `bash scripts/lib/ci-local-eslint-gate.sh`). Two template stores over the function-length limit passed the pre-push and
# failed CI (#1586, #1606, #1626) because the worktree had no eslint install. The gate takes the shared install
# (lib/ci-local-js.sh: installs it, or fails naming the command) and lints every template and fixture artifact that has a
# src/rc through report-module's own eslint row, with the pinned kit config. Without node it prints `unchecked skip:
# eslint: ...` (shown by ci-local even on a pass) and exits 0; a FAIL eslint row, or an install that failed, exits 1.
set -u

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck disable=SC1091  # sibling libs, resolved at runtime via ROOT
. "$ROOT/scripts/lib/sha256.sh" && . "$ROOT/scripts/lib/ci-local-js.sh" || exit 3
eslint_provision || exit 1
if [ "$ESLINT_ROW" = skip ]; then echo "unchecked skip: eslint: no eslint verdict: the template and fixture js was not linted"; exit 0; fi

rc=0 n=0
while IFS= read -r art; do
  n=$((n + 1))
  out="$("$ROOT/build-n4-module-kit/toolbelt/report-module.sh" --lint-only "$(dirname "$art")" 2>&1 < /dev/null)" || true
  if grep -E '^[^ ]+  (FAIL|SKIP)  eslint  ' <<< "$out" | grep -v 'eslint  no rc js'; then rc=1; fi
done < <(find "$ROOT/build-n4-module-kit/templates" "$ROOT/build-n4-module-kit/fixtures" -type d -path '*/src/rc' \
  -not -path '*/node_modules/*' | sed 's|/src/rc$||' | LC_ALL=C sort)
echo "eslint gate: $n artifact(s) with src/rc linted, exit $rc"
exit "$rc"
