#!/usr/bin/env bash
# lint-migration-readiness.sh — WARNs the code of a module that breaks when the Niagara release that leaves Java 8 arrives, and sizes the work.
#
# The N4 runtime is built for Java 8 SE compact3 VMs and its permission layer is the Java Security Manager; a newer Java deprecates, closes or
# removes what the module uses. Nothing else tells an author which module code will break, so this lint reads the module root and names each use.
# Advisory: WARN, never FAIL. [ev: issue #1574]
#
# Scans every *.java under <module-root> (dot-dirs, node_modules, srcTest/ and a part's own test/ and build/ not entered; read as code, so a name in a
# comment never matches) and every *.gradle, *.gradle.kts, pom.xml and build.xml. Each row starts with its category:
#   - security-manager: SecurityManager, System.getSecurityManager( / setSecurityManager(, AccessController.doPrivileged(, Policy.getPolicy( / setPolicy(,
#     java.security.Policy, java.security.acl.
#   - jvm-internals: sun.* and com.sun.* (not the supported com.sun.jna, mail, management, net.httpserver, source, ...) as an import, a qualified name
#     or a class-name string.
#   - reflection: setAccessible(true); getDeclaredField/Method/Constructor(s)( in a file that names a "javax.baja." or "com.tridium." class by a string.
#   - javaee-removed: javax.xml.bind, javax.activation, javax.xml.ws, javax.xml.soap, javax.jws, javax.transaction, org.omg, and the javax.annotation
#     classes Generated, PostConstruct, PreDestroy, Resource (left the JDK in Java 11).
#   - thread-stop: stop(), suspend() or resume() on a Thread the file declares, or on Thread.currentThread().
#   - finalizer: a void finalize() method.
#   - java8-flags: -source 8 / -target 8, sourceCompatibility / targetCompatibility 8, maven.compiler.source / target 8, <source> / <target> 8 or an Ant
#     source="8" in a build file that has no --release (Gradle options.release, Maven <release>, Ant release=).
# One more row closes a module with any finding: ADVISORY migration-summary, the count per category and a rough effort by the total
# (S up to 5 rows, M up to 25, L more). A clean module prints nothing. report-module runs it once per module.
# Limits (names only, no types resolved): a Thread is known by a declaration in the same file; a plugin or a version catalog that sets the language
# level is not seen; there is no waiver marker, a known row goes in the report-module baseline.
#
# Implementation: rule package go/internal/lint/rules/migrationreadiness on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-migration-readiness <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-migration-readiness.sh [--strict] <module-root>
#   Row:  WARN  lint-migration-readiness  <file>:<line>  <category>: <what> ... (types/java-migration.md § <n>)
#         ADVISORY  migration-summary  <module-root>: findings <n>: security-manager <n>, jvm-internals <n>, ...; effort <S|M|L> (...)
#   Exit: 0  clean, WARN-only or ADVISORY-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java and no build file
# Mutation: MR1 -- reading comments and strings as code WARNs a name that sits in a comment
# Mutation: MR2 -- dropping the supported com.sun allow-list WARNs com.sun.jna and com.sun.net.httpserver
# Mutation: MR3 -- ignoring --release WARNs a build file that checks the Java 8 API
# Mutation: MR4 -- reading srcTest/ and part build/ outputs WARNs test and generated code
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-migration-readiness: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-migration-readiness "$@"
