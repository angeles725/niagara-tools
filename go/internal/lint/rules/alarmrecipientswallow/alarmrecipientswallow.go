// Package alarmrecipientswallow is lint-alarm-recipient-swallow (issue #1238): an empty or comment-only catch block
// inside handleAlarm, sendAlarm or doRouteAlarm of a custom alarm recipient. The stock Station recipient shows the
// pattern: its handleAlarm ends in an empty catch (Exception) and hides four causes behind it (alarm-rt
// com/tridium/alarm/BStationRecipient.java:68-78); a module recipient that copies it loses an alarm with no log line
// and no failure slot (corpus B1476 §1476.4, tool proposal K1). toolbelt/lint-alarm-recipient-swallow.sh is the wrapper
// and its header is the user-facing contract; the guide is types/driver-authoring.md § 7.5.1.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered. Java is read as javasrc tokens,
// so a comment holds no token and a catch that holds only a comment is empty. A class is a recipient when it extends
// BAlarmRecipient, BAlarmDeviceExt or BRecoverableRecipient, or extends a class of the same file that does; a recipient
// that inherits through a base class in another file is not seen. The row line is the line of the `catch` keyword.
package alarmrecipientswallow

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-alarm-recipient-swallow"

// Spec registers the rule: [--strict] [--] <src-root>, FAIL rows (exit 1).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-alarm-recipient-swallow.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

// bases are the recipient classes a module extends; watched are the methods that deliver an alarm.
var (
	bases   = []string{"BAlarmRecipient", "BAlarmDeviceExt", "BRecoverableRecipient"}
	watched = map[string]bool{"handleAlarm": true, "sendAlarm": true, "doRouteAlarm": true}
)

const msg = ": a delivery failure is swallowed with no log line and no failure slot; log it and record it in a slot such as lastFailureCause" +
	" (types/driver-authoring.md § 7.5.1)"

// Check reports each empty catch block inside a watched method of a recipient class.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	recipient := javasrc.Descendants(javasrc.Classes(toks), bases...)
	var out []lint.Finding
	for _, d := range javasrc.Decls(toks) {
		if !watched[d.Name] || !(recipient[d.Class] || d.Anonymous && isBase(d.Class)) {
			continue
		}
		for _, line := range emptyCatches(toks[d.Body[0]:d.Body[1]]) {
			out = append(out, lint.Finding{Line: line + 1, Msg: "empty catch block in " + d.Class + "." + d.Name + "()" + msg})
		}
	}
	return out, nil
}

func isBase(name string) bool {
	for _, b := range bases {
		if b == name {
			return true
		}
	}
	return false
}

// emptyCatches is the 0-based line of each `catch (...) { }` in body whose block holds no token (comments are not
// tokens), in source order.
func emptyCatches(body []javasrc.Token) []int {
	var out []int
	for k, t := range body {
		if t.Kind != javasrc.TokIdent || t.Text != "catch" || k+1 >= len(body) || body[k+1].Text != "(" {
			continue
		}
		depth, j := 0, k+1
		for ; j < len(body); j++ {
			if body[j].Text == "(" {
				depth++
			} else if body[j].Text == ")" {
				if depth--; depth == 0 {
					break
				}
			}
		}
		if j+2 < len(body) && body[j+1].Text == "{" && body[j+2].Text == "}" {
			out = append(out, t.Line)
		}
	}
	return out
}
