#!/usr/bin/env bash
# lint-job-submit-in-callback.sh — WARNs a BJob or BSimpleJob submitted from changed(), a ticket handler or a poll/ping callback.
#
# Submitting a BJob is itself an action invoke on the job service, and a BSimpleJob runs on its own thread named from its slot
# path, so a submit from `changed()`, from a timer action or from a poll callback starts one thread per event. The Context of
# the submit decides who is checked: a null one is unchecked, and a real operator may be refused because the submit action
# asks admin invoke (inferred). Jobs are for work a person wants to watch. [ev: issue #1268]
# [ev: code BJobService.java:164-167] [ev: code BSimpleJob.java:48-52] [ev: code BSimpleJob.java:87-102]
# [ev: corpus B1238 §1238.8] [ev: doc module-best-practices §7 rule A11]
#
# Scans *.java under <src-root>, dot-dirs, srcTest/ and a part's own test/ and build/ not entered (main source only). Java is
# read as code: a call in a comment, a Javadoc or a string never matches. Trigger: a one-argument `.submit(` whose receiver is
# a job (a `new <Job>(...)` expression, or a variable, field or parameter declared with a job type: BJob, BSimpleJob,
# BRunnableJob, a same-file subclass of those, or any type name ending in Job) inside a callback: `changed`, `added` or
# `removed` with a Property parameter; `do<Name>` when a `Clock.schedule*` call in the file names <name> as its action (third
# argument); `doPing`, `ping`, `pingOk`, `pingFail`, `poll`, `pollOk`, `pollFail`, `readOk` or `readFail`; or a method of the
# same class that one of these calls by its bare name (or `this.name`), to any depth. One row per submit call, at its line.
# Escape: a `// job-submit-ok: <reason>` comment line directly above the line of the submit; a marker with no reason, one
# further up, one that trails code and a block comment do not silence it. An operator action (`doRun`) is not a callback.
# `submit(null)` is read like any submit (lint-driver-scaffold also WARNs that one). Advisory: WARN, never FAIL.
#
# Implementation: rule package go/internal/lint/rules/jobsubmitcallback on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-job-submit-in-callback <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-job-submit-in-callback.sh [--strict] <src-root>
#   Row:  WARN  lint-job-submit-in-callback  <file>:<line>  <Class>.<method>() submits a job from <callback>: one job thread per event; ... (types/logic-authoring.md § BJob submission rule)
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.java
# Mutation: JSC1 -- dropping the Property-parameter test WARNs a changed() of another meaning
# Mutation: JSC2 -- dropping the same-class call walk leaves a submit in a helper that a callback calls clean
# Mutation: JSC3 -- reading every .submit( WARNs an executor's or the service's submit
# Mutation: JSC4 -- accepting a marker with no reason, or one that is not directly above, silences the submit
# VCS-free by design.
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-job-submit-in-callback: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-job-submit-in-callback "$@"
