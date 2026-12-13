// Package setteraction is lint-setter-action (issue #1267, corpus B1477 §1477.2): setting a slot and invoking an action are two
// contracts. A command sent as a property is lost when the value is already there (a set of a value equal to the stored one returns
// before any callback, ComplexSlotMap.java:637), is saved in the bog and is audited as "Changed" (:814); a state sent as an action
// leaves nothing for a graphic, a link or a restart to read, and any number of links may invoke it; a boolean "command" property that
// code sets back to false is two writes, two change events and two audit rows, and it can be saved or linked as true. The
// kit guide is types/actions.md § Property, action or topic; toolbelt/lint-setter-action.sh is the wrapper and its header is the
// user-facing contract.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. Two rows:
//   - setter-action: a visible (no HIDDEN flag) @NiagaraAction whose name is `set` and an upper-case letter, with a do<Name> handler in
//     the same class that is one statement: a set call (set..., optionally on this) or a field assignment; the row is on the handler;
//   - pulse-property: in changed(Property p, ...), a branch `if (<test of p == X>)` that sets X to false (setX(false...),
//     set(X, BBoolean.FALSE), setBoolean(X, false...)); the row is on the call.
//
// A `// setter-action-ok: <reason>` comment line directly above the handler (above its annotations too) or the call waives a row; a
// marker with no reason, one that trails code and one further up do not. Limits: names only, no types are resolved; a handler that
// delegates to a helper, and a write-back through a helper of the branch, are not read (lint-changed-self-write reads those).
package setteraction

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/actionhandler"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-setter-action"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-setter-action.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`setter-action-ok:[ \t]+\S`)

const (
	tailA = " is one slot assignment: a set of a value already stored changes nothing (no changed(), no link, no audit row), and a state " +
		"sent as an action leaves nothing to save, link or show -- make it a property (OPERATOR, with facets), or put " +
		"\"// setter-action-ok: <reason>\" on the line above (types/actions.md § Property, action or topic)"
	tailB = ": a command property treated as a pulse is two writes, two change events and two audit rows, and it can be saved " +
		"or linked as true -- make it an action (CONFIRM_REQUIRED where it applies), or put \"// setter-action-ok: <reason>\" on the line " +
		"above (types/actions.md § Property, action or topic)"
)

// Check reports each setter action and each pulse property of a file.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	add := func(line int, msg string, skip bool) {
		if !linescan.WaivedAbove(f, line, marker, skip) {
			out = append(out, lint.Finding{Line: line + 1, Msg: msg})
		}
	}
	for _, c := range javasrc.Classes(toks) {
		for _, a := range actionhandler.Actions(toks, c) {
			if len(a.Name) < 4 || !strings.HasPrefix(a.Name, "set") || !unicode.IsUpper(rune(a.Name[3])) || a.HasFlag("HIDDEN") {
				continue
			}
			for _, d := range decls {
				if d.Class == c.Name && !d.Anonymous && d.Name == "do"+strings.ToUpper(a.Name[:1])+a.Name[1:] && oneSet(toks[d.Body[0]:d.Body[1]]) {
					add(d.Line, "setter-action: action \""+a.Name+"\", handler "+d.Name+"()"+tailA, true)
				}
			}
		}
	}
	for _, d := range decls {
		if p := propertyParam(toks, d); d.Name == "changed" && p != "" {
			for _, w := range pulses(toks, d.Body, p) {
				add(toks[w.at].Line, "pulse-property: changed() sets "+w.call+tailB, false)
			}
		}
	}
	return out, nil
}

// oneSet: a body that is exactly one statement, a set call (set, setX, ... on no receiver or this) or an assignment to a field.
func oneSet(b []javasrc.Token) bool {
	if javasrc.Statements(b) != 1 || len(b) < 3 || b[len(b)-1].Text != ";" {
		return false
	}
	if len(b) > 2 && b[0].Text == "this" && b[1].Text == "." {
		b = b[2:]
	}
	if len(b) > 3 && b[0].Kind == javasrc.TokIdent && strings.HasPrefix(b[0].Text, "set") && b[1].Text == "(" {
		return linescan.CloseParen(b, 1) == len(b)-2
	}
	return len(b) > 3 && b[0].Kind == javasrc.TokIdent && b[1].Text == "=" && b[2].Text != "="
}

// propertyParam is the name of the Property parameter of the declaration d ("" when it has none).
func propertyParam(toks []javasrc.Token, d javasrc.Decl) string {
	for k := d.Body[0] - 1; k >= 2 && d.Body[0]-k < 40; k-- {
		if toks[k].Text == "Property" && toks[k+1].Kind == javasrc.TokIdent && toks[k-1].Text != "." {
			return toks[k+1].Text
		}
		if toks[k].Text == ";" || toks[k].Text == "}" {
			break
		}
	}
	return ""
}
