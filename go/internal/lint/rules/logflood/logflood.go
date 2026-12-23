// Package logflood is lint-log-flood (issue #1205, corpus B1474 §1474.7 K4, B1295 §1295.1): a log call at INFO or
// above that runs on every call of a hot callback, with no guard that compares against a remembered state. The
// station's log history keeps INFO and above by default (BLogHistoryService.java:78) and a controller writes it to
// flash; one repeated message was 214 of 456 system-log lines in the field. toolbelt/lint-log-flood.sh is the
// wrapper and its header is the user-facing contract.
//
// A per-file rule over *.java read as javasrc tokens (comments blanked, a literal one token). WARN only. A hot
// callback is changed(), the do<Name> of an action a Clock.schedule* call in the class names (a periodic tick) and
// a per-message handler (onMessage, handleMessage, messageReceived, onReceive, processMessage). A log call is
// <logger>.info|warning|severe( or <logger>.log(Level.INFO|WARNING|SEVERE, where <logger> is a name holding "log"
// or getLogger(). guard.go reads the state-change guards. The scan stays inside the class, as the sibling rules do.
package logflood

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/callbacks"
)

// ID is the lint name printed in every row.
const ID = "lint-log-flood"

// Spec registers the rule with the argument contract of toolbelt/lint-log-flood.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:      rule{},
		ManyRoots: true,
		Usage:     "usage: lint-log-flood.sh [--strict] <src-root>...",
		Select:    lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// perMessage are the per-message handler names of a driver or a protocol client.
var perMessage = map[string]bool{"onMessage": true, "handleMessage": true, "messageReceived": true, "onReceive": true, "processMessage": true}

const msg = "%s logs at INFO or above on every call (%s) with no state-change guard: log a state change, not every call, " +
	"e.g. if (state != lastState) { ... } (types/observability.md § 1)"

// Check reports each unguarded INFO-or-above log call in a hot callback, on the call's line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for _, c := range javasrc.Classes(toks) {
		scheduled := callbacks.Scheduled(toks, c)
		for _, d := range decls {
			label := d.Name + "()"
			switch {
			case d.Class != c.Name || d.Anonymous:
				continue
			case d.Name == "changed":
			case scheduled[d.Name]:
				label += " (a periodic tick)"
			case perMessage[d.Name]:
				label += " (a per-message handler)"
			default:
				continue
			}
			guards := guarded(toks, d.Body)
			for i := d.Body[0]; i < d.Body[1]; i++ {
				if call, ok := logCall(toks, i, d.Body[1]); ok && !callbacks.In(guards, i) {
					out = append(out, lint.Finding{Severity: lint.Warn, Line: toks[i].Line + 1, Msg: fmt.Sprintf(msg, label, call)})
				}
			}
		}
	}
	return out, nil
}

// logCall reports whether toks[i] is the method name of a log call at INFO or above, and its label.
func logCall(toks []javasrc.Token, i, end int) (string, bool) {
	t := toks[i]
	if t.Kind != javasrc.TokIdent || i < 2 || i+1 >= end || toks[i-1].Text != "." || toks[i+1].Text != "(" {
		return "", false
	}
	recv := receiver(toks, i-2)
	if recv == "" {
		return "", false
	}
	switch t.Text {
	case "info", "warning", "severe":
		return recv + "." + t.Text, true
	case "log":
		k := i + 2
		if k+2 < end && toks[k].Text == "Level" && toks[k+1].Text == "." {
			k += 2
		}
		switch toks[k].Text {
		case "INFO", "WARNING", "SEVERE":
			return recv + ".log(Level." + toks[k].Text + ")", true
		}
	}
	return "", false
}

// receiver is the label of the logger before the dot at toks[j+1]: a name that holds "log" (LOG, log, logger,
// deviceLogger), or getLogger(); "" for anything else.
func receiver(toks []javasrc.Token, j int) string {
	switch {
	case toks[j].Kind == javasrc.TokIdent && strings.Contains(strings.ToLower(toks[j].Text), "log"):
		return toks[j].Text
	case toks[j].Text == ")" && j >= 2 && toks[j-1].Text == "(" && toks[j-2].Text == "getLogger":
		return "getLogger()"
	}
	return ""
}
