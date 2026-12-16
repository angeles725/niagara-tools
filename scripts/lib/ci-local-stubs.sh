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
#     available, run stub-gen` and exits 0. gate_run shows that line and NOT AVAILABLE instead of PASS.
#     With KIT_REQUIRE_STUBS=1 it exits 1 instead (set it where the stubs are provided: a missing cache must then fail).
#   any other exit (0 pass, 1 a failure beyond build-n4-module-kit/stub-compile-baseline.txt, 2 usage, 4 no javac) is
#     passed through.
# The JDK 8 javac contract (lib/ci-local-javac8.sh, #1626) holds here by the flags, not by the javac: stub-compile compiles
# with --release 8 on a javac 9+ (-source 8 -target 8 on a JDK 8) into a directory it made, and its baseline holds javac
# 9+'s message text, which a JDK 8 parser words differently. So it runs the host's javac (KIT_JAVAC_HOST, what PATH gave
# before ci-local put a real JDK 8 first); run by hand, this script provisions and prints the same javac row.
# Output goes to stdout: gate_run shows it on a failure. Needs `go` on PATH to build the binary on demand.
set -u

here="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via here
. "$here/go/go-tool.sh" || exit 3
BIN="$(go_tool_bin "$here/go" stub-compile)" || exit 3
if [ -z "${KIT_JAVAC8_KIND:-}" ]; then
  # shellcheck disable=SC2034  # javac8_provision uses ROOT to locate ci-local-javac8-shim.sh
  ROOT="$here" WORK="$(mktemp -d)"
  trap 'rm -rf "$WORK"' EXIT
  # shellcheck disable=SC1091  # sibling lib, resolved at runtime via here
  . "$here/scripts/lib/ci-local-javac8.sh" || exit 3
  javac8_provision
fi
rc=0
"$BIN" --root "$here" ${KIT_JAVAC_HOST:+--javac "$KIT_JAVAC_HOST"} 2>&1 || rc=$?
if [ "$rc" -eq 3 ]; then
  # gate_run in ci-local-gates.sh matches this prefix and the gate name to distinguish NOT AVAILABLE from PASS.
  echo "unchecked skip: stub-compile: stubs not available, run stub-gen (no stub-compile verdict: nothing was compiled)"
  [ -z "${KIT_REQUIRE_STUBS:-}" ] || { echo "stub-compile: KIT_REQUIRE_STUBS is set: the missing stubs fail the gate"; exit 1; }
  exit 0
fi
exit "$rc"
