#!/usr/bin/env bash
# run-pure-test.sh — run a ZERO-Baja pure-logic JUnit test standalone in WSL.
#
# WHY: niagaraTest does not run in WSL (needs native bin/test + a dev license), and
# plugin 7.6.17 discovers 0 tests anyway (build-verify.md §Unit tests). The only
# runnable coverage of control/safety logic is a Baja-free `final class` decision core
# tested with JUnit 4 via JUnitCore. The recipe was documented but the jar paths were
# re-hunted every session (retro 2026-09-04-junit-standalone-cached-jar-locations...).
# This removes the hunt and the per-session copy-paste.
#
# USAGE: run-pure-test.sh [--scratch <dir>] <module-rt-dir> <pkg.TestClass>
#        run-pure-test.sh [--scratch <dir>] --all <module-rt-dir>
#   --scratch <dir>  the existing directory the run makes its temporary compile directory in (default $TMPDIR);
#                    the run removes only that subdirectory and leaves nothing else there. A caller's test runner
#                    passes its own dir through, never a literal /tmp, which a WSL restart wipes (#1493).
#                    A dir that does not exist is exit 3.
#   <module-rt-dir>  e.g. .../CompPan/CompPan-rt   (holds src/ and srcTest/)
#   <pkg.TestClass>  e.g. com.angeles.CompPan.CompressorControlTest (a class in the default package is
#                    srcTest[/test]/<Class>.java). The name is the file's own `package` line plus the class, never
#                    one built from its path (test.com.x.FooTest for srcTest/test/com/x/FooTest.java): that compiles
#                    but JUnit cannot load it, so the run stops first with exit 3:
#                    "class <name> not found; the package line of <file> says <pkg>".
#   <module-rt-dir>  may be relative: it is made absolute before javac and the JVM run in different directories.
#   --all            every *Test.java under srcTest/ in one javac and one JUnitCore (each class named from its
#                    package line), then one line on stderr "run-pure-test: N classes, M tests, F failures";
#                    exit 3 when there is no test. The exit code is JUnit's.
#                    A TestNG station test (it imports org.testng or com.tridium.testng) is not run: one
#                    "run-pure-test: SKIP <file> — …" line on stderr each. When a declared jar (below) is missing, a
#                    test that does not compile for want of it is skipped the same way, naming the jar, and the
#                    run ends in exit 3 when the rest passes; any other compile error is exit 3 too. Nothing left to run is exit 3, never a pass.
#
# DEPENDENCIES: the part's <part>.gradle.kts, and that of each sibling part it names with project(":x"), adds that
# sibling's src/ and the jars it declares ("group:artifact:version" looked up in the gradle cache, files("x.jar") under the
# part) to the class path. Nothing is downloaded. The gradle cache is $GRADLE_USER_HOME when it is set, then ~/.gradle.
#
# A -ux or -wb part (<Mod>-ux, <Mod>-wb) also gets the sibling <Mod>-rt/src on the source path, after its own src/
# and test root, so a ux test that uses a pure rt class (a model both parts read) compiles through the wrapper
# without a hand-extended class path; no sibling src/, or any other part dir, changes nothing.
# [ev: retro wymx-planta3-module Δ2]
#
# NIAGARA_HOME=<mirror|install> also compiles every src/ source (the Baja adapters) with -proc:none into the temp
# dir, class path: <home>/modules/*, then the sibling parts' build/libs jars, then <home>/bin/ext/nre.jar and
# <home>/bin/ext/javax.servlet-api-3.1.0.jar, each only when it is a regular file (no other bin/ext jar, no
# symlink). A home without modules/*.jar is exit 3; without NIAGARA_HOME a NOTICE says the adapters were skipped.
# javac takes minutes to open those jars on a Windows drive (WSL), so they are copied once to
# ${XDG_CACHE_HOME:-~/.cache}/niagara-tools/pure-test (a NOTICE says so; about 500 MB for a 4.15 home) and copied
# again only when their names, sizes or times change; nothing is written under the home. [ev: n4-platform/docs/REAL-JAVA.md]
# Reads Java sources as UTF-8 for both test and adapter compilation, independent of the host locale.
# Compiles the test + any pure sources it references (via -sourcepath) into a TEMP dir
# — never writes into the module tree (a parallel session's working tree is off-limits) — then runs JUnitCore.
#
# EXIT: 0 tests passed · 1 a test FAILED (the bite) · 2 usage · 3 environment
#   (no JDK / junit not in the gradle cache — run one gradle build to fetch it — or the test does not
#   compile: a compile error is never reported as the exit-1 bite). [ev: audit-2026-10-03 A1]
#   A JDK without `java` on PATH is exit 127, as a shell reports a missing command.
#
# ~/.gradle may be a symlink (a shared or relocated cache): it is followed. With several copies of a jar
# under it the first in name order is used and a NOTICE on stderr names the jar, the count and the copy
# used (find's directory order chose it before, so the pick depended on the filesystem).
# [ev: retro go-toolbelt-small-port Δ3]
#
# Implementation: the Go module at <repo>/go (go/cmd/run-pure-test, go/internal/puretest). This script is only
# the launcher: go/go-tool.sh `go_tool_bin` builds go/bin/run-pure-test when the binary is missing or older
# than a Go source, then this script execs it. No Go toolchain or a failed build is also exit 3.
set -u

# readlink -f: resolve a symlinked copy of this file to the real kit, so ../../go exists.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'run-pure-test: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" run-pure-test)" || exit 3
# The kit's Java helpers (java/n4kit/…, e.g. the logic-series runner) join the javac source path.
export RUN_PURE_TEST_KIT_JAVA="$here/java"
exec "$BIN" "$@"
