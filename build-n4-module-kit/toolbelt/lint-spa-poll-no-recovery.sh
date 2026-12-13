#!/usr/bin/env bash
# lint-spa-poll-no-recovery.sh — flags an rc/ SPA poll loop (setInterval/setTimeout) whose catch
# path has no recovery keyed on time since the last SUCCESS: either nothing ever reloads after the
# underlying session dies (a station restart kills the web session; the kiosk polls the dead one
# forever), or the reload is driven by a failure COUNT / a bare reload-on-error, which is blind to a
# hung request that neither fails nor succeeds.
#
# Shape 1 (no recovery, 2.4.2): `catch` only marks data stale and repaints "error"; a fixed HMI
# panel stays on dead values until power-cycled. [ev: retro panccadia-defrost-sequencing-hmi-reload-deltas Δ1]
# [ev: Cliente/panccadia-leon/Dashboard/DashboardPan/DashboardPan-ux/src/rc/index.html:2855-2880]
# (client source, not a corpus block: today's lastOkAt-watchdog poll(); the 2.4.2 catch-only shape survives only in
# the retro's evidence, 2.4.2 L2427)
# Shape 2 (failure-count watchdog, 2.4.3..2.8.0): reload after N consecutive failures; recovered ten
# restarts and froze on the eleventh because a fetch without timeout hung and the counter never
# advanced. Doctrine: types/dashboard.md § Poll loop reliability (watchdog on `lastOkAt`, set only by
# a validated success; probe via fetchT; reload on the app marker; hard ceiling).
# [ev: retro dashboard-frontend-reliability-rules Δ3]
#
# Usage:  lint-spa-poll-no-recovery.sh [--strict] <ux-src-root>
#   Scans *.html and *.js under <ux-src-root> (dot-dirs pruned). `//` comments line-stripped. Per file:
#     1. the FIRST `setInterval(<name>, ...)` / `setTimeout(<name>, ...)` call names the poll fn;
#     2. its declaration body -- `function <name>(`, or `const|let|var <name> = [async] function(`
#        / an arrow function -- is brace-extracted; it must contain `catch (`/
#        `.catch(` — no catch, no shape to flag;
#     3. recovery = `location.reload(` or `location.href =` ANYWHERE in the file, or a call to a probe-then-reload
#        helper (a name holding `probe` and `reload`, e.g. `probeThenReload(`; a `function` declaration is no call);
#     4. success-time key = a `lastOk*` identifier assigned from a clock (`Date.now()`,
#        `performance.now()`, `new Date`) INSIDE the poll fn body (the success path; a timestamp
#        set only at load is not a success time) AND read in a subtraction/comparison
#        (`- lastOkAt`, `lastOkAt <`/`>`) ANYWHERE in the file.
#     5. swallowed failure (FAIL, issue #895; why: types/dashboard.md Poll loop reliability): inside the poll fn
#        body a catch -- a `catch (e) {..}` block or a `.catch(handler)` -- that neither throws nor returns,
#        followed in the same block by an unconditional `lastOk* = <clock>` stamp (not behind an if / ?: / && / ||
#        / return / throw, and at the catch's brace depth). The catch exits when its OWN handler throws, returns or
#        (a concise arrow) hands back `Promise.reject(..)`: `.catch(e => Promise.reject(e))` and
#        `.catch(e => { return Promise.reject(e) })` rethrow, while a throw/return inside a callback the handler
#        passes on (`list.forEach(i => { return; })`) does not exit it. A conditional exit (`if (x) { return; }`)
#        counts as an exit. Rethrow in the catch (or return from it), or stamp lastOk* inside the try / the
#        then-handler, so only a validated success stamps it.
#   Rows (at the setInterval/setTimeout call line):
#     WARN  no 3        -> "... no location.reload(/location.href recovery anywhere in the file ..."
#     WARN  3 but no 4  -> "... recovery is not keyed on time since the last success ..."
#     FAIL  5           -> "... swallows a failure: its catch path neither rethrows nor returns and falls through
#                          to a lastOk* clock stamp ..." (after the WARN row of the same file, if any)
#     WARN  session loss (issue #1362; any file, not only a poll file) -> "fetch( parses a response with .json() and the file
#                          tests neither response.redirected nor a content type ..." at the file's first fetch( call
#   Session-loss row: a file that calls fetch( (or window.fetch() and .json( and has no `redirected`, `getResponseHeader` or a
#   string naming a Content-Type header or text/html (comments dropped, strings read). A lost session answers the login HTML
#   page with status 200: every poller fails on `Unexpected token '<'` and retries; the shared fetch helper must tell an
#   ended session from a parse error, throw once and stop the pollers (types/dashboard.md Poll loop reliability).
#   [ev: issue #1362] The check is per file: a helper that tests the response in another file is judged in that file, and
#   a content-type test anywhere in the file counts, so a helper that tests the type of another request passes.
#   Exit: 0  no WARN/FAIL (or WARN without --strict) · 1  any FAIL (with or without --strict), or any WARN under --strict · 3  usage/env, an unscannable source file or a sub-directory find cannot enter
#
# Known limitations (advisory heuristic): file-wide co-occurrence (a reload button elsewhere plus a
# lastOk* timestamp suppresses the WARN — false-NEGATIVE bias); only the FIRST interval/timeout call
# per file is checked; the swallowed-failure FAIL reads the poll fn body alone: a tick that swallows a failure in
# ANOTHER file or function the poll calls (`await tick()`, where tick catches and returns false) is not seen --
# make the tick throw on failure (the poll's own catch then marks it); a success timestamp not named lastOk* (e.g. `lastSuccessAt`) is a false
# positive — rename it or accept the WARN; a success timestamp set in a helper the poll calls
# (`.then(onOk)`) is not seen either — set it in the poll body; naive `//` stripping can cut a `//`
# inside a string/URL.
# Empty root: a root with no *.html/*.js is `ERROR  lint-spa-poll-no-recovery  <root>  no files to scan (K20: wrong
# path or empty scaffold)` on stdout, exit 3 (under `n4lint --all` such a root is clean for this -ux rule).
#
# Truth fix T1 (2026-10-24): code is read with comments and string/template/regex contents blanked (go/internal/
# jssrc Code; an .html file through jssrc HTMLScripts, its <script> contents only): the bash/awk cut each line at
# its first "//" (inside a string too) and read block comments, strings and templates as code, so a commented or
# quoted location.reload() counted as recovery and a quoted setInterval(...) as the poll call.
# Truth fix T2 (2026-10-24): a line longer than 1000 bytes is minified code (a bundled library such as three.js,
# inlined in a page or shipped as *.min.js) and is not searched for the poll call, so a library's internal
# setTimeout(n, 0) is neither reported nor taken for the page's own poll loop.
# Truth fix T3 (2026-10-24): a recovery is a `location.reload(` call (blanks allowed before "(") or an assignment
# to `location.href` (not `==`/`===`); the bash took `location.href ==` for a recovery and missed `reload (`.
# Implementation: rule package go/internal/lint/rules/spapoll on the shared engine go/internal/lint (walker,
# parser, row formatter; go/README.md). This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds
# go/bin/n4lint when it is missing or older than a Go source, then this script execs `n4lint lint-spa-poll-no-recovery <args>`.
# Needs `go` on PATH to build (exit 3 otherwise).
# VCS-free by design (kit-links L2). LC_ALL=C.
# Mutation: SPR20 -- dropping the session-loss row passes a helper that reads the login HTML page as a JSON parse error
# Mutation: SPR19 -- reading a throw/return/Promise.reject inside a nested callback of the handler as the catch exiting
#   (missed swallow), or `.catch(e => Promise.reject(e))` as no exit (false FAIL)
# Mutation: SPR18 -- dropping the `conditional` regex or the brace-depth filter FAILs a stamp behind if/?:/&&/|| or in
#   another block
# Mutation: SPR17 -- not reading a catch that falls through to a lastOk* stamp takes a swallowed failure for a success (passes clean)
# Mutation: SPR16 -- reading a `function probeThenReload(` declaration as a call takes it for the recovery
# Mutation: SPR15 -- matching location.href = also inside location.href == takes a comparison for the recovery
# Mutation: SPR14 -- searching minified lines takes a bundled library's setTimeout(n,0) for the poll call
# Mutation: SPR13 -- reading block comments as code takes /* location.reload(); */ for the recovery
# Mutation: SPR2 -- drop the lastOk success-time requirement so a failure-count-only watchdog passes clean
# Mutation: SPR8 -- drop the location.reload(/location.href recovery check so a lastOk timestamp that never reloads passes clean
# Mutation: SPR9 -- count a clock assignment anywhere in the file so a lastOk set only at load passes clean
# Mutation: SPR10 -- matching only `function <name>(` loses an arrow-function poll (silent pass)
# Mutation: SPR11 -- brace-extracting a concise-body arrow poll runs past its statement and reads a later lastOk* as its own
# Mutation: SPR-awkfail -- ignoring the awk exit status reports an unreadable source file as clean
# Mutation: SPR-finderr -- ignoring the find exit status skips an unreadable sub-directory and reports clean
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-spa-poll-no-recovery: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-spa-poll-no-recovery "$@"
