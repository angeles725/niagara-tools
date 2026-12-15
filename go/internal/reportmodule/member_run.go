package reportmodule

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// How the member table (members.go) is run: one step per member, the common lint and advisory row shapes and
// the fail-closed rows.

// noIndexExit is the exit of a member that needs the type index and found none (typeindex.ExitNoIndex).
const noIndexExit = 4

// step runs one member on a, when a's name carries the member's suffix and, for a -doc part, the member reads
// help pages (onDoc).
func (r *report) step(a artifact, m member) {
	if !strings.HasSuffix(a.name, m.suffix) || isDocPart(a.name) && !m.onDoc {
		return
	}
	if m.target && r.o.targetVersion == "" { // no version to judge against: the member is not part of this report
		return
	}
	r.inFloor = m.floor
	if m.special != nil {
		m.special(r, a)
		return
	}
	dir := a.dir
	switch m.in {
	case inSrc:
		if !r.haveSrc(a, m.script) {
			return
		}
		dir += "/src"
	case inRc:
		if dir += "/src/rc"; !fsutil.IsDir(dir) {
			r.emit(a.name, skip, m.script, "no src/rc/")
			return
		}
	}
	args := []string{dir}
	if m.target {
		args = []string{"--version", r.o.targetVersion, dir}
	}
	if m.home && r.o.niagaraHome != "" {
		args = []string{"--niagara-home", r.o.niagaraHome, dir}
	}
	out, code, ok := r.x.member(m.script, args...)
	if r.truncated(a.name, m.script, m.script+".sh", ok) {
		return
	}
	switch {
	case m.advisory:
		r.advisoryMember(a.name, m.script, code, out, m.modeAware)
	case m.noIndex && code == noIndexExit:
		r.emit(a.name, skip, m.script, "type index not available, run type-index")
	case m.noSource != "" && code == 3 && strings.Contains(out, m.noSource):
		r.emit(a.name, skip, m.script, m.noSource)
	case m.unreadable != "" && code == 3 && strings.Contains(out, m.unreadable):
		r.emit(a.name, skip, m.script, unreadableNote(m.script, out))
	default:
		r.lintRows(a.name, m.script, code, out, m.f, m.v)
	}
}

// unreadableNote is the member's own "cannot scan <path>: <reason>" line, without its "<script>: " prefix, and
// says the input was not judged.
func unreadableNote(script, out string) string {
	for _, ln := range strings.Split(out, "\n") {
		if ln = strings.TrimPrefix(strings.TrimSpace(ln), script+": "); ln != "" {
			return ln + " (not judged)"
		}
	}
	return "unreadable input (not judged)"
}

// lintRows is the common lint shape: exit 3 is an ERROR env row; any other exit relays the selected rows and
// then the verdict row, or a FAIL row when the exit was non-zero and no FAIL row was relayed.
func (r *report) lintRows(label, check string, code int, out string, f filter, v verdict) {
	if code == 3 {
		r.envFault(label, check, envDetail(code, out, "WARN  |FAIL  |ADVISORY  |ERROR  "))
		return
	}
	rl := r.memberRows(label, out, f)
	switch {
	case code != 0 && !rl.fail:
		r.exitedNoFail(label, check, code)
	case v == rows && rl.rows == 0 || v == failRows && !rl.fail:
		r.emit(label, pass, check, "clean")
	}
}

// exitedNoFail is the fail-closed row of a member that exited non-zero (not 3) with no FAIL row: 127 (the lint
// missing), a crash or an unexpected row format is never PASS "clean" and never silent.
func (r *report) exitedNoFail(label, check string, code int) {
	r.emit(label, failed, check, fmt.Sprintf("exited %d with no FAIL row (crash or unexpected output) -- run %s.sh manually", code, check))
}

// advisoryMember is a lint run without --strict whose rows do not fail the report by themselves: exit 0 relays its
// rows and then the verdictAfterRelay row (PASS, as its rows are WARN/ADVISORY). A mode-aware member (lint-size,
// whose rows FAIL in a `modularity: strict` module) exiting 1 with a FAIL row relays its rows, the FAIL ones
// counted, and adds no PASS row. Any other exit is an ERROR row carrying the member's first output line that is
// neither blank nor one of its own WARN/FAIL/ADVISORY rows, never a silent PASS.
func (r *report) advisoryMember(label, check string, code int, out string, modeAware bool) {
	if code == 0 || modeAware && code == 1 && hasFailRow(out) {
		r.verdictAfterRelay(label, check, r.relayRows(label, out))
		return
	}
	r.envFault(label, check, envDetail(code, out, "WARN  |FAIL  |ADVISORY  "))
}

// envDetail is "env fault (exit N)" followed by the member's first output line that is neither blank nor a row
// with one of the skip prefixes (`|`-separated): the reason it could not run (a missing tool), so the punch-list
// names what to fix (retro 2026-11-02-client-e-dashboard-live-check Δ31). The report still ends INCOMPLETE
// (exit 3), never CLEAN, and the other members' rows stay a usable result. A member's own ERROR row (lintRows)
// is not taken for the reason: the recorded bash goldens print the bare "env fault (exit 3)" for it.
func envDetail(code int, out, skip string) string {
	detail := fmt.Sprintf("env fault (exit %d)", code)
	for _, ln := range strings.Split(out, "\n") {
		if len(awkFields(ln)) > 0 && !hasPrefixIn(ln, skip) {
			return detail + ": " + ln
		}
	}
	return detail
}

// hasFailRow reports whether out holds a `FAIL  <check>  ...` row (the status exactly FAIL).
func hasFailRow(out string) bool {
	for _, w := range parseRows(out, failOnly) {
		if w.st == failed {
			return true
		}
	}
	return false
}

// truncated reports a run whose output passed the bound (ok false) as an ERROR row: the rows past the bound, a
// FAIL among them, are lost, so the member is never judged on the rest.
func (r *report) truncated(label, check, what string, ok bool) bool {
	if !ok {
		r.envFault(label, check, fmt.Sprintf("env fault (output over %d bytes, truncated) -- run %s manually", r.x.bound(), what))
	}
	return !ok
}

// haveSrc is true when <artifact>/src is a directory; otherwise it emits the `SKIP <check> no src/` row.
func (r *report) haveSrc(a artifact, check string) bool {
	if fsutil.IsDir(a.dir + "/src") {
		return true
	}
	r.emit(a.name, skip, check, "no src/")
	return false
}

// isDocPart says whether an artifact is a help part: its name ends with -doc.
func isDocPart(name string) bool { return strings.HasSuffix(name, "-doc") && len(name) > len("-doc") }

// docPartNote is the one row of a -doc artifact for the members it does not run (retro wymx-planta3-module Δ1):
// a part of help pages has no Java, rc or types, so each source lint would exit 3 `no files to scan (K20)` and the
// report would end INCOMPLETE (environment) on a clean module, and schema-risk has no schema to compare.
func (r *report) docPartNote(a artifact) {
	if isDocPart(a.name) {
		r.emit(a.name, skip, "source-lints", "doc part (help pages only): the Java, rc and schema lints do not apply")
	}
}
