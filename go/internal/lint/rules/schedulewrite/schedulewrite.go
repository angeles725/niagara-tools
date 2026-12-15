// Package schedulewrite is lint-schedule-write (issue #1554): two ways module code writes a schedule that leave the
// write lost. `new BTimeSchedule(start, finish)` makes a time range with no effectiveValue slot, and a control
// schedule takes its output from the first effective child that has one (devguide schedule.txt:22), so the station
// ignores the range; BDaySchedule.add(start, finish, value) and the three-argument constructor set it. A special event
// added with addSpecialEvent( changes the live component only: the station save runs from the auto-save loop, every
// hour on a Windows host and every 24 hours on a controller by default, so the event can wait that long in memory
// (types/schedule-editing.md § 2, § 3 rule 8).
// WARN, never a verdict. toolbelt/lint-schedule-write.sh is the wrapper and its header is the user-facing contract; the
// guide is types/schedules.md.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. Row 1
// is each `new BTimeSchedule(` with no argument or two, in a file that names no effectiveValue (an identifier such as
// setEffectiveValue, or a string) and no BTriggerSchedule or addTrigger (a trigger time has no value). Row 2 is each
// `addSpecialEvent(` call and each `getSpecialEvents().add|remove|set(`, in a file that has no save call; a -ux part is
// left to lint-dashboard-write-save and a -wb part is Workbench client code. `// schedule-write-ok: <reason>` on the
// line above, or at the end of the line, waives a row.
package schedulewrite

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-schedule-write"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-schedule-write.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const (
	rangeMsg = "new BTimeSchedule(start, finish) has no effectiveValue, and a control schedule takes its output from " +
		"the first effective child that has one, so the station ignores this range; use BDaySchedule.add(start, finish, " +
		"value) or the three-argument constructor, or set effectiveValue, or put \"// schedule-write-ok: <reason>\" on " +
		"the line above (types/schedules.md § 1)"
	eventMsg = "%s changes the live schedule and nothing in this file saves the station: the auto-save loop runs every " +
		"hour on a Windows host and every 24 hours on a controller by default, so the event can wait that long in memory " +
		"and a power cut loses it; call the station save after the batch, or put \"// schedule-write-ok: <reason>\" on " +
		"the line above (types/schedules.md § 2)"
)

var (
	marker  = regexp.MustCompile(`schedule-write-ok:[ \t]+\S`)
	uxWbDir = regexp.MustCompile(`(^|/)[^/]+-(ux|wb)/`)
	saves   = map[string]bool{"save": true, "saveAsync": true, "doSave": true, "saveStation": true}
	edits   = map[string]bool{"add": true, "remove": true, "set": true, "removeAll": true}
)

// Check reports each time range with no value and each special event written in a file that never saves.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	valued, trigger, saved := false, false, false
	for _, t := range toks {
		switch {
		case t.Kind == javasrc.TokLiteral && strings.Contains(t.Text, "effectiveValue"),
			t.Kind == javasrc.TokIdent && strings.Contains(t.Text, "ffectiveValue"):
			valued = true
		case t.Text == "BTriggerSchedule" || t.Text == "addTrigger":
			trigger = true
		case t.Kind == javasrc.TokIdent && saves[t.Text]:
			saved = true
		}
	}
	judgeEvents := !saved && !uxWbDir.MatchString(f.Path)
	var out []lint.Finding
	for k, t := range toks {
		msg := ""
		switch {
		case t.Kind != javasrc.TokIdent:
		case t.Text == "new" && !valued && !trigger && newsRange(toks, k):
			msg = rangeMsg
		case judgeEvents && t.Text == "addSpecialEvent" && isCall(toks, k):
			msg = fmt.Sprintf(eventMsg, "addSpecialEvent()")
		case judgeEvents && t.Text == "getSpecialEvents" && editsList(toks, k):
			msg = fmt.Sprintf(eventMsg, "getSpecialEvents()."+toks[k+4].Text+"()")
		}
		if msg != "" && !waived(f, t.Line) {
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: msg})
		}
	}
	return out, nil
}

// newsRange: toks[k] is `new`; `new [pkg.]BTimeSchedule(` with no argument or two is a range with no value.
func newsRange(toks []javasrc.Token, k int) bool {
	j := k + 1
	for j+2 < len(toks) && toks[j].Kind == javasrc.TokIdent && toks[j+1].Text == "." {
		j += 2
	}
	if j+1 >= len(toks) || toks[j].Text != "BTimeSchedule" || toks[j+1].Text != "(" {
		return false
	}
	n := linescan.Args(toks, j+1)
	return n == 0 || n == 2
}

// isCall: toks[k] is a call of a method of that name, not its declaration (a type or `void` before it).
func isCall(toks []javasrc.Token, k int) bool {
	if k+1 >= len(toks) || toks[k+1].Text != "(" {
		return false
	}
	return k == 0 || toks[k-1].Kind != javasrc.TokIdent || toks[k-1].Text == "return"
}

// editsList: toks[k] is getSpecialEvents( ) . add|remove|set|removeAll (.
func editsList(toks []javasrc.Token, k int) bool {
	return k+5 < len(toks) && toks[k+1].Text == "(" && toks[k+2].Text == ")" && toks[k+3].Text == "." &&
		edits[toks[k+4].Text] && toks[k+5].Text == "("
}

// waived: a marker with a reason on the comment line above (0-based line), or in a comment at the end of the line.
func waived(f *javasrc.File, line int) bool {
	if linescan.WaivedAbove(f, line, marker, false) {
		return true
	}
	return line < len(f.Raw) && marker.MatchString(f.Raw[line]) && !marker.MatchString(f.Stripped()[line])
}
