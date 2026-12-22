#!/usr/bin/env bash
# lint-nonexistent-api.sh — FAILs a use of the BJobs class and a postAsync call on a BWorker: two APIs the kit guides once taught that Tridium's code does not have.
#
# javax.baja.job has no BJobs class: a job submits itself, `new BRunnableJob(() -> ...).submit(cx)` or `job.submit(cx)` on a BSimpleJob. BWorker declares
# neither post nor postAsync, only the abstract getWorker(): work goes through the Worker's todo queue. Code written from the old guides does not compile.
# postAsync(Runnable) is real on the NDriver network and device (BNNetwork, BNDevice) and on other driver networks, so the bare name is no finding: a row is
# a call on a BWorker. The same two names in the guides (types/*.md) are pinned by tests/kit-doc-api-names.bats. [ev: issue #1558] [ev: corpus B1304 §1304.3]
# [ev: code BWorker.java:81] [ev: code BRunnableJob.java:41] [ev: code BNNetwork.java:154] [CERT-doc] niagara-help/versions/4.15.6.20/bajadoc/javax/baja/util/BWorker.html
#
# Rows are data (issue #1576): go/internal/lint/rules/nonexistentapi/rules/common.tsv, plus rules/<version>.tsv when
# N4LINT_TARGET_VERSION (e.g. 4.15.6.20) starts with <version>. They also FAIL the removed BICollection and BIList
# (cast a BQL result to BITable<BObject>) [ev: corpus B1515]. A new wrong API is one row plus one golden case.
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is read as code: a comment, a
# Javadoc or a string that names them never matches. Rows, one per use, at its line: `BJobs.`; `BWorker.postAsync(`; `<name>.postAsync(` where name is declared
# in the file with the type BWorker or a same-file subclass; `getWorker().postAsync(`; a bare or this. `postAsync(` in a same-file subclass of BWorker when the
# file declares no postAsync method itself. There is NO waiver. Limits: one file, no data flow; a BWorker held in another class's field is not read.
#
# Implementation: rule package go/internal/lint/rules/nonexistentapi on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-nonexistent-api <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-nonexistent-api.sh [--strict] <src-root>
#   Row:  FAIL  lint-nonexistent-api  <file>:<line>  BJobs. | postAsync( on a BWorker <what to use instead> (types/logic-authoring.md, types/logic.md)
#   Row:  WARN  the same for getWorker().postAsync( when getWorker() has another type, or may be inherited from another file
#   Exit: 0  clean or only WARN · 1  any FAIL, or any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: NEA1 -- dropping the BJobs. branch passes a module that submits through a class that does not exist
# Mutation: NEA2 -- flagging every postAsync( FAILs a driver network's own postAsync and its callers
# Mutation: NEA3 -- reading comments and strings as code FAILs a Javadoc that names BJobs.
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-nonexistent-api: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-nonexistent-api "$@"
