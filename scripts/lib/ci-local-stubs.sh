#!/usr/bin/env bash
# shellcheck shell=bash
# lib/ci-local-stubs.sh — the stub-compile gate of `scripts/ci-local.sh --changed` (go/internal/cisteps/stubgate.go runs
# it as `bash scripts/lib/ci-local-stubs.sh`). It compiles the Java of the templates and fixtures, and the java
# snippets of build-n4-module-kit/types/*.md, against signature-only stubs of a Niagara install (go/cmd/stub-compile;
# build-n4-module-kit/build-verify.md § Compile against stubs). (#1571)
#
# The stubs are generated from an install (`stub-gen --install <niagara-dir>`) into
# ${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/stubs/<version>/ and never committed. Without them nothing was compiled,
# so the gate says so and never reports a pass:
#   stub-compile exit 3 (stubs, or the JUnit jar, not available) -> prints `unchecked skip: stub-compile: stubs not
#     available, run stub-gen`, which ci-local shows even on a pass, and exits 0; with KIT_REQUIRE_STUBS=1 it exits 1
#     instead (set it where the stubs are provided: a missing cache must then fail).
#   any other exit (0 pass, 1 a failure beyond build-n4-module-kit/stub-compile-baseline.txt, 2 usage, 4 no javac) is
#     passed through.
# Output goes to stdout: gate_run shows it on a failure. Needs `go` on PATH to build the binary on demand.
set -u

here="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via here
. "$here/go/go-tool.sh" || exit 3
BIN="$(go_tool_bin "$here/go" stub-compile)" || exit 3
rc=0
"$BIN" --root "$here" 2>&1 || rc=$?
if [ "$rc" -eq 3 ]; then
  echo "unchecked skip: stub-compile: stubs not available, run stub-gen (no stub-compile verdict: nothing was compiled)"
  [ -z "${KIT_REQUIRE_STUBS:-}" ] || { echo "stub-compile: KIT_REQUIRE_STUBS is set: the missing stubs fail the gate"; exit 1; }
  exit 0
fi
exit "$rc"
