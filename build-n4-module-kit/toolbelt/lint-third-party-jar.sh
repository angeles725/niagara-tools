#!/usr/bin/env bash
# lint-third-party-jar.sh — reads a built module jar for the libraries it embeds: Java 9+ bytecode, a package root with no licence, a common library left under its own name.
#
# A module that bundles a library (`uberjar(...)` or a shaded copy) ships that library's classes under the module's
# signature and class loader. Three things go wrong with it, none visible at compile time: a library compiled for Java 9+
# throws UnsupportedClassVersionError when the station loads the module (the station runs Java 8, class major 52); a
# library shipped without its licence breaks the licence's own terms; and a library kept under its own package name
# (org/apache/commons, com/fasterxml/jackson, com/google/gson, org/slf4j, okhttp3, com/github/jknack) is silently
# shadowed when a second module or the boot parent carries the same class: the first dependency wins and a duplicate
# class in a later module is never loaded (types/third-party-libraries.md § Relocation). The rule is read from the jar,
# not from the build script, so it holds for a shaded jar and an uberjar alike.
# [ev: issue #1581] [ev: corpus B1117] [ev: corpus B1125]
# [CERT-doc] niagara-help/versions/4.15.6.20/devguide-clean/build.txt (the `uberjar` configuration embeds an external jar in the module jar)
#
# Own code is the packages of the <type class="..."> entries of the jar's module.xml (their first three segments), <tld>.<vendor>.<Module> of a <Module>-<profile>.jar, any
# --own-package, and javax/baja and com/tridium; every other package is a third-party root (three segments under com,
# org, net, io, ...; else the first segment). META-INF/versions/ is not read. A root has licence evidence when the jar
# holds a LICENSE or NOTICE file (root, META-INF/ or META-INF/licenses/) or a META-INF/maven/<group>/<artifact>/pom.xml
# of its group with a <licenses> block. The root is a built jar, a part root (its build/libs/*.jar; -sources and
# -javadoc jars are not read) or a directory of jars.
#
# Usage:  lint-third-party-jar.sh [--strict] [--own-package <package>]... <built-jar | part-root | dir-of-jars>
#   Row:  FAIL  lint-third-party-jar  <jar>!/<class>: class major <N> (> 52 = Java 8), <n> classes under <root> ...
#         WARN  lint-third-party-jar  <jar>: licence: third-party package root <root> (<n> classes) has no licence ...
#         WARN  lint-third-party-jar  <jar>: unrelocated: <root> (<n> classes) is embedded under its own name ...
#   Exit: 0  no FAIL · 1  any FAIL, or any WARN under --strict · 3  usage/env, a root with no *.jar, a jar that cannot be read
# Mutation: TPJ-major -- dropping the > 52 comparison lets a Java 9+ library through
# Mutation: TPJ-versions -- reading META-INF/versions/ classes FAILs a multi-release jar whose base classes are Java 8
# Mutation: TPJ-own -- dropping the module.xml <type> packages counts the module's own code as a third-party root
#
# Implementation: rule package go/internal/lint/rules/thirdpartyjar on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-third-party-jar <args>`.
# Needs `go` on PATH to build (exit 3 otherwise). VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-third-party-jar: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-third-party-jar "$@"
