// Package asyncargqueue is lint-async-arg-queue (issue #1251, module-best-practices §7 rule A2): an ASYNC action that
// carries its value in the argument, on the default engine queue. The engine's action queue keeps the first pending
// invocation of a (component, action) pair and drops later ones, whatever their argument (com/tridium/sys/engine/
// ActionQueue.java:26-43, :76-87): three calls with 21, 22 and 23 before the next engine pass run once, with 21. The async
// branch posts and returns null (ComponentSlotMap.java:1328-1335) and a failure is only logged (EngineUtil.java:33-41), so
// the module applies an old value under load, with no error (corpus B1316 §1316.1, B1238 §1238.4). EngineManager is identical
// in 4.15.6.20 (B1468 §1468.6); ActionQueue was not compared there. The doctrine is in types/actions.md § 2: post a no-argument
// recalculate and read the current slots inside it. toolbelt/lint-async-arg-queue.sh is the wrapper and its header is the
// user-facing contract.
//
// A per-file rule over *.java read as javasrc tokens (comments blanked, a literal one token). WARN only, on the action's name
// line, for an action declared through the NiagaraAction annotation with Flags.ASYNC (named flags only, a static import
// included; a numeric flags value is not read) and a parameterType (a plain class name, or one that is not: a constant, a
// baja:Type spec), hidden or not, in a class with no post(Action, ...) override: a class that overrides post() has its own
// queue, which decides which call wins (a bounded queue is lint-unbounded-queue's matter). An action declared without the
// annotation is not read.
package asyncargqueue

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/actionhandler"
)

// ID is the lint name printed in every row.
const ID = "lint-async-arg-queue"

// Spec registers the rule with the argument contract of toolbelt/lint-async-arg-queue.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:      rule{},
		ManyRoots: true,
		Usage:     "usage: lint-async-arg-queue.sh [--strict] <src-root>...",
		Select:    lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const msg = "ASYNC action \"%s\" carries its value in the argument%s on the default engine queue: of several pending calls only the " +
	"first runs (21, 22 and 23 before the next engine pass run once, with 21), so an old value is applied under load with no error; " +
	"read the value from a slot in a no-argument action, or override post() and queue Invocations (types/actions.md § 2)"

// Check reports each ASYNC action with a parameterType in a class that does not override post(Action, ...).
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for _, c := range javasrc.Classes(toks) {
		if overridesPost(decls, c.Name) {
			continue
		}
		for _, a := range actionhandler.Actions(toks, c) {
			if a.Name == "" || !a.HasFlag("ASYNC") || a.Param == "" && !a.ParamUnknown {
				continue
			}
			typ := ""
			if a.Param != "" {
				typ = " (" + a.Param + ")"
			}
			out = append(out, lint.Finding{Severity: lint.Warn, Line: a.Line + 1, Msg: fmt.Sprintf(msg, a.Name, typ)})
		}
	}
	return out, nil
}

// overridesPost: the class declares a post method whose first parameter is an Action.
func overridesPost(decls []javasrc.Decl, class string) bool {
	for _, d := range decls {
		if d.Class == class && !d.Anonymous && d.Name == "post" && len(d.Params) > 0 && simple(d.Params[0]) == "Action" {
			return true
		}
	}
	return false
}

// simple is a type's last dotted name.
func simple(t string) string {
	for i := len(t) - 1; i >= 0; i-- {
		if t[i] == '.' {
			return t[i+1:]
		}
	}
	return t
}
