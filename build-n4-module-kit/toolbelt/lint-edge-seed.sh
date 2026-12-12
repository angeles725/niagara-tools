#!/usr/bin/env bash
# lint-edge-seed.sh — WARNs a boolean field that remembers an edge test (x && !lastX) and that no start callback seeds.
#
# A component that detects an edge with `x && !lastX` keeps lastX in a plain field, which starts false on every run: if
# the input is already true when the station starts, the first execution sees an edge that never happened, and a counter
# counts, a one-shot fires, a command is sent. Tridium's own counter, one-shot and latch keep their edge memory in fields
# and start with an empty started() (kitControl BCounter.java:294-297, :352-359, :409-412; BOneShot.java:266-285, :354;
# BLatch.java:191-192). Links propagate once at activation, before started(), and a control point first executes at
# descendantsStarted (baja EngineManager.java:74-90, BLink.java:448-452, control BControlPoint.java:523). That the edge objects
# fire again after a restart with the input true is inferred from this code, not run (gap B1478-G1). LC10 and LC11 give the
# rule for persisted and derived state (types/logic.md § LC11); this lint covers the edge memory. [ev: issue #1243]
# [ev: corpus B1478 §1478.3] [ev: code kitControl-rt com/tridium/kitControl/util/BCounter.java:294-297; com/tridium/kitControl/util/BCounter.java:352-359]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered. Java is read as code.
# Per named class: its boolean (and Boolean) instance fields, plain fields only (a memory kept in a slot is not one);
# the methods changed(), onExecute() and execute() of the class and the methods of the same class they call by simple
# name. A field is a row when one of those bodies tests it as an edge memory (`x && !F` or `!F && x` rising, `!x && F` or
# `F && !x` falling, `x != F` or `F != x`), assigns it somewhere in them, and no started(), descendantsStarted() or
# atSteadyState() of the class assigns it. One row per field, at its first edge test, naming the field. A falling-edge
# row says the first falling edge is missed; the others say the edge fires once. Advisory: the edge is sometimes wanted,
# so a `// edge-ok: <reason>` comment line directly above the field or the edge test turns the row into an ADVISORY row that
# prints the reason; a marker with no reason waives nothing.
# Not seen: an edge kept in a helper object, a callee one hop further than a direct callee, a numeric "last value", an
# edge test in a method other than the three entries and their direct callees, and a seed done in a helper that started()
# calls. Stock kitControl objects on a station are not read (issue #1222).
#
# Implementation: rule package go/internal/lint/rules/edgeseed on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-edge-seed <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-edge-seed.sh [--strict] <src-root>
#   Row:  WARN      lint-edge-seed  <file>:<line>  <field> is the memory of <a rising-edge|a falling-edge|an edge> test in <method>() and no started(), descendantsStarted() or atSteadyState() assigns it: ... (types/logic.md § LC11)
#         ADVISORY  lint-edge-seed  <file>:<line>  waived (<reason>): <field> is the memory of ... test in <method>() (types/logic.md § LC11)
#   Exit: 0  clean or WARN-only (an ADVISORY row never counts) · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: ES1 -- dropping the rising-edge alternative (x && !F) leaves the counter shape clean
# Mutation: ES2 -- reading only the entry methods (not their callees) misses Helper.step(); reading every method WARNs unused()
# Mutation: ES3 -- ignoring the seed methods WARNs Seeded, Steady and Desc; matching comments WARNs Quoted
# Mutation: ES4 -- accepting a marker with no reason waives Bare; counting the ADVISORY row toward --strict fails the run
# Mutation: ES5 -- dropping the srcTest/test/build prune WARNs the component in test source
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-edge-seed: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-edge-seed "$@"
