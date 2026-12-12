// Package recoverablerecipient is lint-recoverable-recipient (issue #1238): a BRecoverableRecipient whose sendAlarm
// returns false from a catch block. The javadoc of sendAlarm says it returns "true if alarm was sent successfully,
// false if alarm failed and no retry is needed" and that a thrown exception "causes alarm to be added to retry queue"
// (docSource alarm-rt javax/baja/alarm/BRecoverableRecipient.java:583-587); handleAlarm returns at once on false, with no
// queue and no status change (:434-436). A recipient that catches a delivery failure and returns false therefore drops
// the alarm (corpus B1476 §1476.4, tool proposals K1 and K2). toolbelt/lint-recoverable-recipient.sh is the wrapper and
// its header is the user-facing contract; the guide is types/driver-authoring.md § 7.5.1.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered, read as javasrc tokens. A class
// is a recoverable recipient when it extends BRecoverableRecipient or a class of the same file that does. Row 1: each
// `return false;` inside a catch block of its sendAlarm, at the line of the return. Row 2, only with --target-version
// below 4.15.6: a class that extends BRecoverableRecipient directly and neither says in a comment that an alarm gets one
// retry nor keeps a Queue of its own; at the class name.
package recoverablerecipient

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-recoverable-recipient"

const usage = "usage: lint-recoverable-recipient.sh [--strict] [--target-version <x.y[.z]>] <src-root>"

// Spec registers the rule: [--strict] [--target-version <v>] <src-root> in any order (Mode Valued), WARN rows (exit 1
// under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule: &rule{}, Mode: lint.Valued, Option: "--target-version", ValuedStrict: true,
		Usage:      usage,
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

// rule holds the declared target Configure read; the registered rule, run in a rule list, has none.
type rule struct{ target string }

func (*rule) ID() string              { return ID }
func (*rule) Severity() lint.Severity { return lint.Warn }

// floor is the version whose retry thread deletes before the call and recounts (block 1476 self-verify row 31).
var floor = []int{4, 15, 6}

// Configure reads --target-version (the last one given): numeric dot parts, "4.14", "4.15.6.20".
func (*rule) Configure(a lint.Args) (lint.Configured, error) {
	if a.Option != "" {
		if _, ok := parts(a.Option); !ok {
			return nil, fmt.Errorf("%s: --target-version %s: want numeric parts like 4.14 or 4.15.6\n", ID, a.Option)
		}
	}
	return &rule{target: a.Option}, nil
}

// parts reads "4.15.6" as [4 15 6]; ok is false for an empty part or a part that is not digits.
func parts(v string) ([]int, bool) {
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || p != strconv.Itoa(n) {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

// below: v is lower than 4.15.6, compared over the parts v gives (4.15 is not below: the kit's x.y target cannot say).
func below(v string) bool {
	p, ok := parts(v)
	if !ok {
		return false
	}
	for i := 0; i < len(p) && i < len(floor); i++ {
		if p[i] != floor[i] {
			return p[i] < floor[i]
		}
	}
	return false
}

const guide = "(types/driver-authoring.md § 7.5.1)"

// oneRetry is a comment that states the one-retry limit.
var oneRetry = regexp.MustCompile(`(?i)\b(one|single|1)[- ]retry|\bretr(y|ies) (only )?once|\bonly one retry`)

// Check reports row 1 for each return false in a catch of sendAlarm and row 2 for each undocumented direct subclass.
func (r *rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	classes := javasrc.Classes(toks)
	recoverable := javasrc.Descendants(classes, "BRecoverableRecipient")
	var out []lint.Finding
	for _, d := range javasrc.Decls(toks) {
		if d.Name != "sendAlarm" || !recoverable[d.Class] {
			continue
		}
		for _, line := range falseInCatch(toks[d.Body[0]:d.Body[1]]) {
			out = append(out, lint.Finding{Line: line + 1, Msg: "return false in a catch of " + d.Class + ".sendAlarm(): a recoverable recipient drops the alarm at once on false" +
				" and queues a retry only when sendAlarm throws; rethrow the exception, or log it and set a failure slot first " + guide})
		}
	}
	if r.target != "" && below(r.target) {
		for _, c := range classes {
			if c.Extends == "BRecoverableRecipient" && !documented(f, toks, c) && !ownQueue(toks, c) {
				out = append(out, lint.Finding{Line: c.Line + 1, Msg: c.Name + " extends BRecoverableRecipient and the module targets " + r.target +
					": the 4.14.0.162 source deletes the alarm file after each disk retry whatever handleAlarm did, so a failed persistent alarm gets one retry" +
					" (read from the source, not run); keep a queue of your own, or say in a comment on the class that an alarm gets one retry " + guide})
			}
		}
		sortByLine(out)
	}
	return out, nil
}

func sortByLine(fs []lint.Finding) {
	for i := 1; i < len(fs); i++ {
		for j := i; j > 0 && fs[j].Line < fs[j-1].Line; j-- {
			fs[j], fs[j-1] = fs[j-1], fs[j]
		}
	}
}

// falseInCatch is the 0-based line of each `return false ;` that sits inside a catch block of body.
func falseInCatch(body []javasrc.Token) []int {
	var out []int
	for k, t := range body {
		if t.Kind != javasrc.TokIdent || t.Text != "catch" || k+1 >= len(body) || body[k+1].Text != "(" {
			continue
		}
		j := skipParens(body, k+1)
		if j >= len(body) || body[j].Text != "{" {
			continue
		}
		depth := 0
		for m := j; m < len(body); m++ {
			switch body[m].Text {
			case "{":
				depth++
			case "}":
				depth--
			case "return":
				if m+2 < len(body) && body[m+1].Text == "false" && body[m+2].Text == ";" {
					out = append(out, body[m].Line)
				}
			}
			if depth == 0 {
				break
			}
		}
	}
	return out
}

// skipParens is the index after the ) that closes the ( at open.
func skipParens(toks []javasrc.Token, open int) int {
	depth := 0
	for k := open; k < len(toks); k++ {
		if toks[k].Text == "(" {
			depth++
		} else if toks[k].Text == ")" {
			if depth--; depth == 0 {
				return k + 1
			}
		}
	}
	return len(toks)
}

// documented: a comment that states the one-retry limit sits within the ten lines above the class name or inside it.
func documented(f *javasrc.File, toks []javasrc.Token, c javasrc.Class) bool {
	lo, hi := max(c.Line-10, 0), len(f.Raw)-1
	if c.Body[1] < len(toks) {
		hi = toks[c.Body[1]].Line
	}
	for i := lo; i <= hi && i < len(f.Raw); i++ {
		if oneRetry.MatchString(f.Raw[i]) {
			return true
		}
	}
	return false
}

// ownQueue: the class declares a field whose type names a Queue or a Deque.
func ownQueue(toks []javasrc.Token, c javasrc.Class) bool {
	for _, fld := range javasrc.Fields(toks, c.Body) {
		if strings.Contains(fld.Type, "Queue") || strings.Contains(fld.Type, "Deque") {
			return true
		}
	}
	return false
}
