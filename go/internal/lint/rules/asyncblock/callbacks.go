package asyncblock

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/actionhandler"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/callbacks"
)

// callback is the row for a blocking call in a callback that is not an ASYNC action handler (corpus B1474
// §1474.7 K2): the label names the callback, the hits the calls.
const callback = "callback %s blocks the thread that runs it (%s): one engine thread serves every timer of the " +
	"station, so hand the work to your own worker, or to an ASYNC action whose post() override queues " +
	"new Invocation(this, action, arg, cx) (" + fix + ")"

// callbackRows judges the lifecycle callbacks of class c (changed, started, stopped, atSteadyState, onExecute) and
// the do<Name> of an action a Clock.schedule* call names. The blocking calls are the ASYNC rule's list. A lambda or
// anonymous-class body is not read (the work was handed over). A scheduled do<Name> is skipped when the class
// overrides post() (the sanctioned hand-off) or when an ASYNC row already judges it.
func callbackRows(toks []javasrc.Token, c javasrc.Class, decls []javasrc.Decl, hasPost bool) []lint.Finding {
	scheduled := callbacks.Scheduled(toks, c)
	async := map[string]bool{}
	if !hasPost {
		for _, a := range actionhandler.Actions(toks, c) {
			if a.Name != "" && a.HasFlag("ASYNC") {
				async["do"+strings.ToUpper(a.Name[:1])+a.Name[1:]] = true
			}
		}
	}
	var out []lint.Finding
	for _, d := range decls {
		label := d.Name + "()"
		switch {
		case d.Class != c.Name || d.Anonymous:
			continue
		case callbacks.Lifecycle[d.Name]:
		case scheduled[d.Name] && !hasPost && !async[d.Name]:
			label += " (the action Clock.schedule names)"
		default:
			continue
		}
		if hits := blockingOutside(toks, d.Body, callbacks.Detached(toks, d.Body)); len(hits) > 0 {
			out = append(out, lint.Finding{Severity: lint.Warn, Line: d.Line + 1,
				Msg: fmt.Sprintf(callback, label, strings.Join(hits, ", "))})
		}
	}
	return out
}
