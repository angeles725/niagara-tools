#!/usr/bin/env bash
# lint-web-static-state.sh — WARNs a static field of a web class that every request shares.
#
# A BWebServlet builds a new WebOp for each request (BWebServlet.java:190-198), but the servlet is one object that every thread of the web server
# pool calls, and a BServletView is a BSingleton: "there's only ever one instance of a View". A static field that is not final, or a static final
# SimpleDateFormat, java.util collection or StringBuilder, is then read and written by two users at once: a race, and the answer to one user can
# carry the data of another. Request state belongs in locals and in the WebOp. [ev: issue #1561] [ev: corpus B1316 §1316.1]
# [CERT-doc] niagara-help/versions/4.15.6.20/devguide-clean/servlets/servletViews.txt:32
#
# Scans *.java under <src-root>, dot-dirs, srcTest/, a part's own test/ and build/ and every -wb part (Workbench client code) not entered. Java is read
# as code: a commented or quoted field never matches. A web class extends BWebServlet, BServletView or HttpServlet, directly or through a class of the
# same root. Rows, at the field: a static field that is not final; a static final field whose declared type is a non-concurrent java.util collection
# (Map, List, Set, HashMap, ArrayList ...), SimpleDateFormat, DateFormat, NumberFormat, DecimalFormat, MessageFormat, Calendar or StringBuilder, unless
# its initializer is unmodifiable, empty, concurrent, copy-on-write, synchronized or an immutable factory (of, copyOf, asList, singleton). A logger,
# a Type, a constant of a plain type, an Atomic*, a ThreadLocal and a DateTimeFormatter are clean. Escape: a `// web-static-ok: <reason>` comment line
# directly above the field (annotation lines read past); a marker with no reason, one further up and one that trails code do not. Advisory: WARN.
# Limits: static fields only (an instance field of the servlet is shared too); the modifiers are read on the line of the field's name; a base class in
# another root is not followed.
#
# Implementation: rule package go/internal/lint/rules/webstaticstate on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-web-static-state <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-web-static-state.sh [--strict] <src-root>
#   Row:  WARN  lint-web-static-state  <file>:<line>  static <type> <name> of <Class> is not final: every request thread ... (types/servlet-write.md § Concurrency)
#         WARN  lint-web-static-state  <file>:<line>  static final <type> <name> of <Class> holds a mutable object that is not thread-safe: ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: WSS1 -- dropping the final test WARNs a static final String constant, or misses a static counter
# Mutation: WSS2 -- not following a class of the same root misses a static field in a subclass of a local servlet base
# Mutation: WSS3 -- judging every class WARNs a static field of a plain helper
# Mutation: WSS4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-web-static-state: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-web-static-state "$@"
