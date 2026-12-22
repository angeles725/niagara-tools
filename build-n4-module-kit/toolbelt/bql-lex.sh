#!/usr/bin/env bash
# bql-lex.sh — lexes BQL strings with Niagara's own com.tridium.bql.compiler.BqlTokenizer on a bare JVM (issue #1556).
#
# BQL strings in module code, dashboards and guides were checked only by regex lints (lint-bql-unbounded,
# lint-bql-string-concat): a malformed query (an unterminated string, a stray symbol) surfaced on a live station.
# The install's bql-rt.jar holds the real lexer and it needs no station, only baja.jar and nre.jar beside it.
#
# Usage:  bql-lex.sh [--niagara-home <dir>] [--query <bql>]... [<file|dir>...]
#   --query <bql>   one query given as an argument (repeatable); row file is <arg>
#   <file|dir>      reads every BQL string: .java and .js literals (a literal added only to literals is joined;
#                   one built with a variable or a ${} is counted as skipped, never lexed; so is a guide's sketch:
#                   an ellipsis, a <placeholder> or a cut quote), `bql:` ORDs in .bog and .px attribute values (a
#                   .bog may be zipped), and .md guides (fenced java/js/bql blocks and inline `code`). build/,
#                   node_modules/, dot-directories and *.min.js are not entered.
#   --niagara-home  the install (else NIAGARA_HOME): modules/bql-rt.jar, modules/baja.jar and nre.jar (bin/ext)
#   java            JAVA_HOME/bin or PATH; a JDK (javac), because a tiny helper class is compiled once into
#                   ${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/bql-lex/<hash> (never into the repository),
#                   so the JVM starts once for the whole batch.
#   Rows:   OK    <file>:<line>  <query>
#           FAIL  <file>:<line>  <tokenizer or shape error>: <query>
#           SUMMARY  bql-lex  queries=N ok=N fail=N skipped=N
# Reach:  the install's LEXER (an unterminated string, a symbol BQL has no token for such as a `?` placeholder) and two
#         shape checks of this tool, one FAIL row per query (the lexer's error wins). Both are FAIL, never WARN: the tool
#         has only OK and FAIL, and both are silent when in doubt.
#         · `from <name>` with no module prefix, when the name is not openAlarms or ackPendingAlarms (write module:Type,
#           a history path /station/history, or one of those two)
#         · a query that ends right after select, from, where, and, or, not, like, in, a comparison, a comma or order by.
#           Judged only where the text is the whole query: --query, a .bog/.px attribute, a fenced bql block, the whole
#           literal argument of BOrd.make, Ord.make or BqlQuery.make. A literal kept in a variable may be added to.
#           Known miss (#1761): a query cut short and kept in a variable is OK even when nothing is ever added to it.
#           Telling it from `bql += type;` means following the variable (data flow), which this tool does not do.
#         Neither judges a <placeholder> or ellipsis, a concatenation, or (with no `bql:`) a variable's text whose
#         projection is neither * nor a comma list, or any such text in a file that imports java.sql.
#         It does not parse: a wrong slot, a bad expression or a missing operand elsewhere pass; those need
#         BqlParser/BOrd.parse, which die on a bare JVM (no booted Sys), so they need a station. An unknown module:Type
#         is lint-type-spec's. See types/queries.md § 10.
# Exit:   0 every query passes (or none found) · 1 any FAIL · 2 usage, or a path that is not there
#         · 3 no install or a jar missing (never a pass) · 4 no java/javac, or the JVM did not run the helper
# Not a report-module member: it needs an install and a JDK, which report-module does not assume; run it beside
# verify-module (BUILD-LOOP.md § bql-lex).
#
# Implementation: the Go module at <repo>/go (go/internal/bqllex); go/go-tool.sh builds go/bin/bql-lex on demand.
# VCS-free by design.
set -u

here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'bql-lex: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" bql-lex)" || exit 3
exec "$BIN" "$@"
