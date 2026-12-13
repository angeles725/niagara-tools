// Package statusvalidity is lint-status-validity (issue #1259): two tests on a point's status that look like validity checks
// and are not. isFault() || isNull() accepts a value that is down, stale or disabled, so a dead sensor keeps feeding its last
// number into control math; BStatus.isValid() is true only when disabled, fault, down, stale and null are all clear
// (BStatus.java:287-294). getStatus().isOk() used to decide whether a value counts is bits == 0 (:299), false for any bit, alarm
// and overridden included, so good values are dropped (blocks 736 §736.3, 1107, 1141 §1141.3; module-api-conformance
// §11c, §6 K6; module-best-practices §7 rule F12). toolbelt/lint-status-validity.sh is the wrapper and its header is the
// user-facing contract; the guide is types/logic.md § status validity.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered; a -wb, -se or -doc part is not read: the
// rule is for -rt and -ux code), read as javasrc tokens, one statement at a time (the text between ; { and }). Row 1: a
// condition (the parenthesis of the first if or while of the statement, else the statement) with isFault() and isNull() on one
// status expression (the same receiver text) and none of isDown(), isStale() or isDisabled() on any. Row 2: an isOk() call on a
// getStatus() chain or on a local or parameter declared BStatus whose result gates a value: assigned to a variable named ok,
// valid or good in the statement, or tested in an if whose branch holds continue, break or return. A statement holding an
// assert call is not judged. A `// status-ok: <reason>` comment line directly above the line of the row waives it; a marker with
// no reason, one further up and one that trails code do not.
//
// Limits: names only, no types are resolved (an isOk() on a receiver that is neither a getStatus() chain nor a BStatus local is
// not read), and the use of the variable after `boolean ok = ...` is not followed.
package statusvalidity

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-status-validity"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-status-validity.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	marker = regexp.MustCompile(`status-ok:[ \t]+\S`)
	// otherPart is a part the rule does not read.
	otherPart = regexp.MustCompile(`-(wb|se|doc)/`)
)

const waiver = ` or put "// status-ok: <reason>" on the line above (types/logic.md § status validity)`

// Check reports each fault-and-null condition and each isOk() that gates a value.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if otherPart.MatchString(f.Path) {
		return nil, nil
	}
	toks := javasrc.Tokens(f.Stripped())
	locals := statusLocals(toks)
	var out []lint.Finding
	add := func(line int, msg string) {
		if !linescan.WaivedAbove(f, line, marker, false) {
			out = append(out, lint.Finding{Line: line + 1, Msg: msg})
		}
	}
	for _, sp := range statements(toks) {
		if asserts(toks, sp) {
			continue
		}
		for _, h := range faultNull(toks, condition(toks, sp)) {
			add(h.line, "condition tests isFault() and isNull() of "+h.recv+" but none of isDown(), isStale() or isDisabled(): "+
				"a down, stale or disabled value passes as live; use !getStatus().isValid(),"+waiver)
		}
		for _, h := range isOk(toks, sp, locals) {
			add(h.line, "isOk() of "+h.recv+" decides whether a value counts ("+h.how+"): isOk() is bits == 0, so an alarm or an "+
				"overridden value makes it false and a good value is dropped; gate on isValid(),"+waiver)
		}
	}
	return out, nil
}

// asserts: the statement calls an assert* method.
func asserts(toks []javasrc.Token, sp [2]int) bool {
	for k := sp[0]; k < sp[1]; k++ {
		if toks[k].Kind == javasrc.TokIdent && strings.HasPrefix(toks[k].Text, "assert") {
			return true
		}
	}
	return false
}
