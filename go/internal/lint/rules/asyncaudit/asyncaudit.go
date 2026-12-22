// Package asyncaudit is lint-async-audit (issue #1208, corpus B1471 §1471.3.4 item 2a, B1477 §1477.2): a visible
// ASYNC action on the default post() leaves no audit record, even for a logged-in user. The default post() drops
// the Context (javax/baja/sys/BComponent.java:590-593; 4.15.6.20 :1259-1262), the engine runs the queued action with a
// null Context
// (com/tridium/sys/engine/EngineManager.java:310) and a record is written only when the Context has a user
// (com/tridium/sys/engine/EngineUtil.java:33-35). A post() override that queues new Invocation(this, action, arg,
// cx) keeps it: Invocation.run() invokes with the Context it was built with (javax/baja/util/Invocation.java:24-26),
// so the run is permission-checked and audited. toolbelt/lint-async-audit.sh is the wrapper and its header is the
// user-facing contract.
//
// A per-file rule over *.java read as javasrc tokens (comments blanked, a literal one token). WARN only, on the
// action's name line, for an action declared through the NiagaraAction annotation with Flags.ASYNC and without
// Flags.HIDDEN (named flags only, a static import included; a numeric flags value is not read), in a class with no
// post(Action, ...) override that builds an Invocation whose last argument is the Context parameter. A handler
// that calls getAuditor() or builds an AuditEvent writes its own record and clears the row; a do<Name> that the
// file does not hold (inherited) is not judged.
package asyncaudit

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/actionhandler"
)

// ID is the lint name printed in every row.
const ID = "lint-async-audit"

// Spec registers the rule with the argument contract of toolbelt/lint-async-audit.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:      rule{},
		ManyRoots: true,
		Usage:     "usage: lint-async-audit.sh [--strict] <src-root>...",
		Select:    lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const msg = "ASYNC action \"%s\" is visible and the class has no post() override that queues new Invocation(this, action, arg, cx): " +
	"on the default post() the queued run has a null Context, so no audit record is written, even for a logged-in user; " +
	"keep the Context in a post() override, make the action synchronous, or write your own record through " +
	"Sys.getAuditor() (types/actions.md § 2, types/security.md § 2.4)"

// Check reports each visible ASYNC action of a class that keeps no Context, on the action's name line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for _, c := range javasrc.Classes(toks) {
		keeps, handlers := false, map[string][]javasrc.Decl{}
		for _, d := range decls {
			switch {
			case d.Class != c.Name || d.Anonymous:
			case d.Name == "post" && len(d.Params) > 0 && simple(d.Params[0]) == "Action":
				keeps = keeps || keepsContext(toks, d)
			case len(d.Name) > 2 && d.Name[:2] == "do" && unicode.IsUpper(rune(d.Name[2])):
				handlers[d.Name] = append(handlers[d.Name], d)
			}
		}
		if keeps {
			continue
		}
		for _, a := range actionhandler.Actions(toks, c) {
			if a.Name == "" || !a.HasFlag("ASYNC") || a.HasFlag("HIDDEN") {
				continue
			}
			ds := handlers["do"+strings.ToUpper(a.Name[:1])+a.Name[1:]]
			if len(ds) > 0 && !audits(toks, ds) {
				out = append(out, lint.Finding{Severity: lint.Warn, Line: a.Line + 1, Msg: fmt.Sprintf(msg, a.Name)})
			}
		}
	}
	return out, nil
}

// simple is a type's last dotted name.
func simple(t string) string { return t[strings.LastIndex(t, ".")+1:] }

// audits reports whether one of the handler overloads writes its own record: it calls getAuditor() or names AuditEvent.
func audits(toks []javasrc.Token, ds []javasrc.Decl) bool {
	for _, d := range ds {
		for i := d.Body[0]; i < d.Body[1]; i++ {
			if toks[i].Text == "getAuditor" || toks[i].Text == "AuditEvent" {
				return true
			}
		}
	}
	return false
}
