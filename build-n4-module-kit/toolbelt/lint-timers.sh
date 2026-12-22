#!/usr/bin/env bash
# lint-timers.sh — timer-ticket conformance lint for Niagara N4 Java modules (Campaign 6 PR8).
#
# Usage: lint-timers.sh <java-root>
#   Scans all *.java files recursively under <java-root> (dot-dirs and sibling *-worktrees checkouts pruned).
#   Prints FAIL|PASS rows per owning class, and advisory WARN rows (timer-ticket, job-cancel, thread-name,
#   atSteadyState-only-timer, orphan-flag, release-gate-parity, wall-clock-timer, tick-resolves-ord, wall-clock-age-purge,
#   wall-elapsed).
#   A class with no timers emits no timer-ticket row (silently skipped).
#
# Row format: FAIL|PASS|WARN  <check>  <file>:<line>  <detail>   (WARN never changes the exit status)
#   <line> is the line the row is about: discarded-ticket the call; timer-ticket the first Clock.Ticket /
#   Clock.schedule* line (a missed field: its declaration); companion-flag the `flag = true` line;
#   jdk-thread the modifying call; job-cancel the loop;
#   thread-name the site; changed-sched the changed()/started() line; atSteadyState-only-timer its declaration;
#   orphan-flag and release-gate-parity the opening brace of the method they name.
# Every check reads code: comments stripped and literal contents blanked by the shared javasrc helpers
# (Strip, BlankLine), so a call, a guard or a cancel inside a comment or a string is never code.
# Exit: 0 no FAIL · 1 any FAIL · 2 usage · 3 env (incl. a sub-directory find cannot enter)
# Empty root: a root with no *.java under it is an env error (exit 3), never a clean pass; stdout gets
# `ERROR  lint-timers  <root>  no *.java sources found (wrong path or empty source tree)` (go/internal/lint
# Spec.EmptyError; declared difference 2026-10-23: the bash lint exited 0 with no row).
# This script is VCS-free by design. version control is never invoked.
# kit-links.bats L2 enforces the no-version-control rule on all toolbelt scripts.
# Evidence of the checks below (also cited at each check): [ev: corpus B800 §800.3] [ev: corpus B806] [ev: corpus B816] [ev: retro continuous-fan-post-defrost-delay Δ2] [ev: retro panccadia-restart-seq-comp-lockout-hours Δ8] [ev: corpus B787] [ev: audit-2026-10-03 A1]
# Mutation: S21-neg -- removes method-scope exclusion, causing method-local boolean + schedule to false-FAIL
# Mutation: S21-misparse -- drops the javasrc.Methods depth>=2 guard, making @NiagaraProperty(defaultValue=new Foo()) false-parse as a method
# Mutation: TT-comment -- matching the raw line (comments kept) lets a commented 'cancel' pass
# Mutation: TT-partial -- one cancel call for any field passes the whole class
# Mutation: TT-string -- not blanking string literals lets log("a.cancel()") pass
# Mutation: TT-helper -- without the callee bodies the stopped() -> cancelAll() -> cancelX() shape false-WARNs
# Mutation: TT-overaccept -- accepting any call with the field as an argument lets log(a) + b.cancel() pass a
# Mutation: TT-boundary -- an unanchored Ticket match reads 'MyTicket note' as a ticket field
# Mutation: TT-query -- a name merely CONTAINING cancel accepts isCancelled(a) as a cancel
# Mutation: TT-safecancel -- requiring the name to START with cancel false-WARNs safeCancel(a)/doCancel(b)
# Mutation: TT-helper-body -- accepting a helper by its name again lets logCancelRequest(a) pass a
# Mutation: TT-helper-param -- any .cancel( in the helper body counts, so stopTimer(a) { other.cancel(); } passes a
# Mutation: TT-helper-this -- rejecting every qualified call false-WARNs this.cancelTicket(a)
# Mutation: TT-helper-sigline -- reading parameters only from the brace line false-WARNs an Allman-style helper
# Mutation: TT-helper-nested -- a separator class that admits ( binds the call to the enclosing if and misses it
# Mutation: TT-noname -- a schedule with no named ticket field rendered "does not cancel ticket (ticket)"
# Mutation: LC-orphan -- dropping the orphan-flag pass lets a cancelled ticket leave its companion flag stuck true
# Mutation: LC-orphan-ok -- ignoring the callee scope false-WARNs a disable path that clears the flag in a helper
# Mutation: LC-orphan-callers -- ignoring the callers reports a cancel helper whose callers own the flag
# Mutation: LC-gate -- dropping the parity pass lets an exit handler re-assert gated outputs ungated
# Mutation: LC-gate-ok -- not looking for the gate call in the release point false-WARNs the fixed shape
# Mutation: TT-finderr -- ignoring the walk error (internal/lint Walk) skips an unreadable sub-directory and reports clean
# Mutation: TC-B -- ignoring the modifying call lets a shutdownNow() with no MANAGE_EXECUTION pass as a WARN
# Mutation: JT-perm -- ignoring the permission lookup FAILs an executor whose module requests MANAGE_EXECUTION
# Mutation: JT-scope -- accepting any group type grants the station from a workbench-only request
# Mutation: JT-header -- a single-line class-header match misses `class BX` / `extends BComponent` on two lines
# Mutation: JT-self -- counting Thread.currentThread().interrupt() FAILs a thread restoring its own flag
# Mutation: JT-comment -- matching comment and string text FAILs a shutdownNow() that is only mentioned
# Mutation: JC-loop -- dropping the job-cancel pass lets a BSimpleJob loop run with no isAlive() check
# Mutation: JC-comment -- matching comment text lets a commented-out isAlive() silence the WARN
# Mutation: TR1-code -- scanning the raw lines (comments and strings kept) reports a schedule that is only mentioned
# Mutation: WC3 -- reading any clockChanged as realigning every ticket clears an override that only logs
# Mutation: WE1 -- reading every subtraction WARNs a query window (now - 86400000) and a Clock.ticks() difference
# Mutation: WE2 -- ignoring the clockChanged override or the waiver WARNs a class that handles a clock step
# Mutation: WC1 -- dropping the clockChanged test WARNs an absolute timer in a class that realigns itself
# Mutation: WC2 -- reading every Clock.schedule* time argument WARNs a relative periodic timer
# Mutation: TO1 -- reading every handler (not only the one a Clock.schedule* call names) WARNs an action no timer drives
# Mutation: TO2 -- reading started() as a tick handler WARNs the one-time resolve that the row recommends
# Mutation: TR1-shape -- leaving Line 0 prints the file-level "<file>: <msg>" row with no line
#
# Detects timer lifecycle defects in module Java source files:
#
#   timer-ticket      A class that owns a Clock.Ticket (field declaration or
#                     Clock.schedule*() call) but its stopped() override does not
#                     cancel EVERY ticket field. WARN: the platform drops a ticket whose component is not running
#                     [ev: code NClockTicket.java:87-88], so only a quick stop and start can leave two tickets.
#                     Checked per ticket field on comment- and string-blanked code:
#                     `f.cancel(` / `f[i].cancel(` / a call taking `f` (bare or this.)
#                     to a SAME-FILE method whose body cancels its own parameter —
#                     decided by the helper's body, not its name (log(f),
#                     isCancelled(f), a helper cancelling another ticket and an
#                     other-file helper do not count), in stopped() or in any same-file method it reaches
#                     through unqualified calls. A `cancel` token in a comment or string, or a cancel of
#                     another ticket, does not count. No named field (only
#                     Clock.schedule* calls) → any `.cancel(` in that scope counts.
#                     [ev: corpus B787] [ev: audit-2026-10-03 A1]
#
#   discarded-ticket  A Clock.schedule*() call whose return value is not captured
#                     — the Clock.Ticket is immediately lost, no way to cancel it.
#                     Captured means its own statement (from the last ; { or } before the call, across lines)
#                     assigns (=, not == != <= >=), returns or passes it on (`sub.setTicket(Clock.schedule(...))`):
#                     `t =\n Clock.schedule(...)` is kept, `y = 1; Clock.schedule(...)` is not.
#
#   companion-flag    A boolean/int flag assigned true beside a Clock.schedule* call that is not assigned false
#                     inside stopped() or started(); a clear only in the expiry handler does not count — a
#                     stop/restart cycle keeps the object alive and the flag stuck. Skipped: a flag that the arming
#                     method, or a method that is no timer's do<Act> handler, also sets false (a life of its own).
#                     Real shape: CompPan BCompressorControl :1760/:1764 startingUp.
#                     [ev: corpus B801] [ev: corpus B812]
#
#   jdk-thread        A B* class (its header may span lines up to the first `{`) that
#                     uses JDK concurrency (ExecutorService, Executors.*, ExecutorUtil.*,
#                     new Thread). Creating and starting a thread is ALLOWED (Tridium
#                     Lab 9) and gives no row (lint-unbounded-thread and thread-name read
#                     the thread itself). FAIL only when the class MODIFIES a thread — .shutdown( .shutdownNow( .interrupt(
#                     .setPriority( .setDaemon( (ExecutorUtil.shutdown included;
#                     Thread.currentThread().interrupt() excluded) on comment- and
#                     string-blanked code — and the nearest module-permissions.xml
#                     above the file requests no MANAGE_EXECUTION under
#                     type="station" or type="all": the modifyThread check denies the
#                     call at stop and the thread outlives the component.
#                     Real shape: my-module BChiDashboardService :305/:455.
#                     [ev: corpus B800 §800.3] [ev: corpus B806] [ev: retro n4-course-threading-jobs-doctrine Δ2]
#                     [ev: retro n4-course-handson-services-history-threading Δ3]
#
#   job-cancel        WARN (advisory). A class extending BSimpleJob whose run(...) body
#                     holds a for/while/do loop but no isAlive() call: cancel only
#                     interrupts the job thread, so the loop must check isAlive() and
#                     throw JobCancelException. [ev: retro n4-course-threading-jobs-doctrine Δ6]
#   thread-name       WARN: new Thread() / new Thread(r), or an Executors factory with no ThreadFactory (#1565 D3).
#
#   changed-sched     A Clock.schedule* call reachable from changed() or started()
#                     (directly or via one private callee, one level deep) without an
#                     isRunning() or Sys.atSteadyState() guard IN THE SCHEDULING BODY
#                     — a guard only in the caller does not protect the callee body.
#                     Real shape: ModuleA BEvaporatorUnit changed()->applyRunCmd()->
#                     Clock.schedule (pre-fix); fix adds if(!Sys.atSteadyState())return
#                     inside applyRunCmd(). NotRunningException x6 on client A logs.
#                     [ev: corpus B816]
#
#   orphan-flag       WARN (advisory). T's companion flag F is set true where
#                     `T = Clock.schedule*(recv, delay, act, …)` is armed and cleared in
#                     T's expiry handler do<Act>(). A method other than stopped()/
#                     started()/the handler whose own body cancels T, and that never
#                     assigns F (itself or in a same-file callee), leaves F stuck true —
#                     the handler no longer runs. Not reported: a method that re-arms T
#                     (a re-arm), a helper whose every same-file caller assigns F (or
#                     re-arms T, or is a lifecycle callback), and a class with a self-heal
#                     `T == null && F … F = false`. [ev: corpus B801] [ev: corpus B812] [ev: audit-2026-10-03 A8]
#
#   release-gate-parity WARN (advisory). started()/atSteadyState() calls a begin*()
#                     gate and re-applies outputs through apply*() methods; a release
#                     point (exit*/end*/finish*/leave*/on*Exit|Expired|End) that calls
#                     one of those apply*() methods without calling a begin*() gate
#                     re-asserts outputs ungated (types/logic.md § release-point gate,
#                     rule 2). [ev: retro continuous-fan-post-defrost-delay Δ2]
#                     [ev: retro panccadia-restart-seq-comp-lockout-hours Δ8]
#
#   wall-clock-timer  WARN (advisory, issue #1252). A Clock.schedule/schedulePeriodically call whose time
#                     argument is a BAbsTime from any source (built here: BAbsTime.make(...), Clock.time(),
#                     Clock.nextTopOfMinute(); or a name the file declares BAbsTime: a local, a field, a
#                     parameter; for schedulePeriodically the 5-argument absolute-start form) in a class with
#                     no clockChanged that TOUCHES THE SAME TICKET FIELD (reads, assigns or cancels it): an
#                     override that only logs does not clear the row; a call whose result is assigned to no
#                     field is cleared by any override. One row per ticket field, at its first call. "Next
#                     02:00" by hand is realigned after every clock change and a trigger missed across a restart
#                     is lost without trace: wall-clock work belongs to a TriggerSchedule (it keeps nextTrigger
#                     and fires triggerMissed); if the timer stays, override clockChanged. clockChanged is
#                     called only for a step of 1 s or more, never for a daylight-saving change, and a periodic
#                     absolute ticket adds its period to its stored target and is never recomputed from now.
#                     types/logic.md § Fixed wall-clock actions. [ev: code Clock.java:223,258]
#                     [ev: code BTriggerSchedule.java:274,524-527] [ev: code EngineManager.java:241-274,331-391]
#                     [ev: code NClockTicket.java:90-108] [ev: code BRaiseLower.java:947-951,972]
#                     [ev: doc module-best-practices §7 rule T6] [ev: corpus B1482 §1482.2, §1482.5] [ev: issue #1252]
#
#   tick-resolves-ord WARN (advisory, issue #1252; a JUDGEMENT CALL: the cost is certified, calling it a
#                     smell is ours). A BOrd.make( or .resolve( inside the do<Action> handler of an
#                     action that a Clock.schedule* call of the same class names (third argument): a
#                     poll inside the station, one period of latency and a resolve on the engine thread
#                     at every tick. Use a link or a Subscriber, or resolve once (started()) and keep
#                     the reference. A resolve in changed(), an action handler that no timer names and
#                     a resolve in started() are not read. [ev: doc devguide execution.txt:30,32,64-66]
#                     [ev: doc module-best-practices §7 rule F1]
#
#   wall-clock-age-purge  WARN (advisory, a JUDGEMENT CALL: the evidence is one purge in a production module).
#                     A subtraction of two wall-clock reads (System.currentTimeMillis(), Clock.millis(),
#                     BAbsTime.now().getMillis(), or a name assigned from one; the other side a non-constant
#                     name that holds a stored stamp) in the condition of an if whose branch removes
#                     (remove(, removeIf(, clear(). An age taken from the wall clock jumps with a clock step: a
#                     controller that boots with a wrong date and is then synchronized makes every stamp look old.
#                     Keep a monotone count, purge on an operator action, or override clockChanged. A query window
#                     (now - 86400000), a stamp that is only stored or formatted and a Clock.ticks() difference
#                     give no row. [ev: doc Clock.html:337 "ticks are independent of changes to system time"]
#                     [ev: corpus B1470 §1470.2] [ev: corpus B1482 §1482.5]
#
#   wall-elapsed      WARN (advisory, a JUDGEMENT CALL: only platform code backs it). The same subtraction when
#                     it is stored in a variable named period, elapsed, duration, interval or age, or it (or the
#                     variable that holds it) is compared with a number, in a class with no clockChanged override:
#                     a step forward of 1 h gives one 3600 s period, a step back a negative one. Use Clock.ticks().
#                     [ev: code BSlidingWindowDemandCalc.java:917-929] [ev: corpus B1482 §1482.5 row K5]
#
#   Waiver (all rows): a `// timer-ok: <reason>` comment line directly above the line of the call; a
#   marker with no reason, one further up, one that trails code and a block comment do not waive it.
#   The reason is the judgement: say why this timer stays absolute or why this tick must resolve.
#
# Implementation: rule package go/internal/lint/rules/timers (a lint.TreeRule: every check runs over every
# file in walk order, so rows come grouped by check as above) on the shared engine go/internal/lint
# (walker, parser, row formatter; go/README.md). It keeps the awk programs' gawk semantics: POSIX
# leftmost-longest matching, and gawk's `for (k in a)` hash order for the orphan-flag and
# release-gate-parity rows. This wrapper is the stable entry point: go/go-tool.sh `go_tool_bin` builds
# go/bin/n4lint when it is missing or older than a Go source, then this script execs
# `n4lint lint-timers <args>`. Needs `go` on PATH to build (exit 3 otherwise). An unreadable
# module-permissions.xml is an env error too: exit 3, the run stops at that file.
#
# Declared differences from the bash lint (truth fixes 2026-10-23, R8-D14 — a port keeps no known lie):
#   - discarded-ticket, timer-ticket, companion-flag, changed-sched, atSteadyState-only-timer, orphan-flag
#     and release-gate-parity read code, not raw or comment-stripped lines: a Clock.schedule, a guard or
#     a flag assignment in a comment or a string no longer FAILs or passes a class.
#   - discarded-ticket judges the call's own statement (an `=` of an earlier statement on the line no
#     longer counts; a multi-line `t =\n Clock.schedule(` is kept); a call on an unterminated last line
#     is reported (bash `read` skipped that line).
#   - every row carries its line (above); job-cancel and jdk-thread moved the "line N" out of the text.
#   - jdk-thread names the permissions file by its module directory (`m-rt/module-permissions.xml`), not
#     a second absolute path, and reads the grant directly: a path with a space no longer FAILs a module
#     that requests MANAGE_EXECUTION (bash `read -r` split the path).
set -u
# Resolve symlinks: a stubbed toolbelt (tests/helpers/stub-toolbelt.bash) links this script from another dir.
here="$(cd "$(dirname "$(readlink -f "${BASH_SOURCE[0]}")")" && pwd)"
GO_DIR="$(cd "$here/../.." && pwd)/go"
[ -f "$GO_DIR/go-tool.sh" ] || { printf 'lint-timers: no Go module at %s (go-tool.sh missing)\n' "$GO_DIR" >&2; exit 3; }
# shellcheck disable=SC1091  # go/ helper, resolved at runtime via GO_DIR
. "$GO_DIR/go-tool.sh"
BIN="$(go_tool_bin "$GO_DIR" n4lint)" || exit 3
exec "$BIN" lint-timers "$@"
