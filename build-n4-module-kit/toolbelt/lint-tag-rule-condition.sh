#!/usr/bin/env bash
# lint-tag-rule-condition.sh — WARNs a tag rule a module ships with no condition, a costly condition, or an Or of too many terms.
#
# A module that ships a smart tag dictionary can write a rule that implies nothing, or one that is expensive for every component of the station. The
# `condition` property of BTagRule defaults to BNever, so a rule saved without one implies nothing; BHasAncestor walks the entity and every ancestor with
# no visited set; BScopedTagRule tests its scope first; an or of tag tests evaluates every term for a component that matches none. No timing was taken
# (gap B1488-G1), so every row is advisory. No lint header mentioned BTagRule. [ev: issue #1325] [ev: corpus B1488 §1488.2] [ev: corpus B1488 §1488.3]
# [ev: code BTagRule.java:51] [ev: code BHasAncestor.java:30-52] [ev: code BScopedTagRule.java:49-51] [ev: code OrExpression.java:37-39]
# [ev: corpus B1488 §1488.8]
#
# Scans *.java, *.xml and *.palette under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered.
#   Java (read as code):  no-condition   a `new BTagRule(` in a file with no `setCondition` and no "condition" literal.
#                         unscoped-walk  a `new BHasAncestor(` or `new BHasRelation(` in a file that creates a BTagRule and no BScopedTagRule.
#   Palette / XML (a file that mentions TagRule is parsed; a malformed one is exit 3):
#                         no-condition   an element whose t type ends in TagRule (TagRule or ScopedTagRule) with no child p n="condition".
#                         unscoped-walk  a HasAncestor or HasRelation element under an element of type TagRule (a ScopedTagRule is clean).
#                         or-terms       an Or element with more than --max-or children that carry a type (default 6).
# One row per call or element, at its line. Escape: a `tag-rule-ok: <reason>` comment line directly above (`//` in Java, `<!-- -->` in XML); a bare marker,
# a trailing one and one further up do not. Advisory: WARN, never FAIL, until a lab figure exists for the cost.
# Limits (one file, no data flow): a rule built through a helper, a condition set in another class and an Or built in Java are not read; a template
# (.ntpl) is not opened. A timing tool and a service audit are out of scope. Tag reads in hot callbacks are lint-tags-hot-path.
#
# Implementation: rule package go/internal/lint/rules/tagrulecondition on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-tag-rule-condition <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-tag-rule-condition.sh [--strict] [--max-or <n>] <src-root>
#   Row:  WARN  lint-tag-rule-condition  <file>:<line>  no-condition: new BTagRule() with no setCondition( or "condition" in the file: the condition property defaults to BNever, ...
#   Row:  WARN  lint-tag-rule-condition  <file>:<line>  unscoped-walk: <condition> in a rule that is not scoped is tested for every component of the station ...
#   Row:  WARN  lint-tag-rule-condition  <file>:<line>  or-terms: <element> has <n> terms, more than the limit of <max> (--max-or <n>): ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with none of *.java, *.xml, *.palette, a malformed palette
# Mutation: TRC1 -- dropping the BNever default test passes a rule with no condition
# Mutation: TRC2 -- treating a ScopedTagRule like a TagRule WARNs its HasAncestor condition
# Mutation: TRC3 -- counting every child of an Or, typed or not, or ignoring --max-or, changes the or-terms rows
# Mutation: TRC4 -- accepting a marker with no reason, or one that is not directly above, silences the row
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-tag-rule-condition: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-tag-rule-condition "$@"
