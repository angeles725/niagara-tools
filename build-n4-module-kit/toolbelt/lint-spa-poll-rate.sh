#!/usr/bin/env bash
# lint-spa-poll-rate.sh — WARNs a browser poll under a floor interval in a file where no visibilitychange handler pauses it.
#
# A dashboard that polls every second from each open tab costs the station 60 requests per minute per tab, and all HTTP
# shares 30 Jetty workers; the frontend standard asks for the pause on a hidden tab in prose only
# (types/frontend-standard.md § LAN profile). A poll is `setInterval(fn, delay)`, or a `setTimeout(fn, delay)` that re-arms
# the function it stands in. The row names the requests per minute per open tab. A poll at or over the floor
# (--min-interval-ms, default 2000), or one in a file whose `visibilitychange` handler clears the timer or calls a
# stop/pause helper, does not WARN. A delay is read when it is a number, a product of numbers, a const of this file or a
# member such as `cfg.pollMs` whose property name has one numeric value under rc/ (the kit's one timing config object,
# `pollMs: 5000` in config.js; two different values is no value); any other delay is a row of its own, "interval not
# readable", never a pass. Scans *.js and the <script> text of *.html under <ux-src-root>
# (*.min.js, build/ and node_modules/ not entered); comments, strings and regex literals are never code (go/internal/jssrc).
# WARN only, never FAIL. No source states a minimum interval: the default floor is a proposal of the issue.
# [ev: issue #1207] [ev: corpus B1474 §1474.7 K8] [ev: corpus B806 §806.5] [ev: corpus B1271 §1271.4]
#
# Implementation: rule package go/internal/lint/rules/spapollrate on the shared engine go/internal/lint
# (go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds go/bin/n4lint when
# it is missing or older than a Go source, then this script execs `n4lint lint-spa-poll-rate <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
#
# Usage:  lint-spa-poll-rate.sh [--strict] [--min-interval-ms <n>] <ux-src-root>
#   Row:  WARN  lint-spa-poll-rate  <file>:<line>  setInterval(…, 1000) polls every 1000 ms (60 requests per minute per open tab, floor 2000 ms) ...
#   Exit: 0  clean or WARN-only · 1  any WARN under --strict · 3  usage/env, a root with no *.html or *.js
# Mutation: SPRT1 -- judging a poll at or over the floor WARNs a slow poll
# Mutation: SPRT2 -- ignoring the visibilitychange handler WARNs a poll the page pauses
# Mutation: SPRT3 -- passing a delay that cannot be read leaves a computed interval unjudged
# Mutation: SPRT4 -- reading comment or string text flags a quoted setInterval
# VCS-free by design.
set -u
# -h/--help prints this header (the comment lines above), never a code line.
case "${1:-}" in -h | --help) sed -n '2,/^set -u$/ { /^#/ s/^# \{0,1\}//p }' "${BASH_SOURCE[0]}"; exit 0 ;; esac
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-spa-poll-rate: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-spa-poll-rate "$@"
