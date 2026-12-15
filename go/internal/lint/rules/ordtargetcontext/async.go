package ordtargetcontext

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/actionhandler"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/asyncaudit"
)

// asyncHandlers maps the first body token of every do<Name> overload that handles an ASYNC action of a class whose post()
// overrides never queue new Invocation(this, action, arg, cx): the default post() drops the Context and the engine runs the
// queued action with a null one (EngineManager.java:310, BComponent.java:590-593; 4.15 :1259-1262), so cx.getUser()
// there is a null read.
// The value is the action's name.
func asyncHandlers(toks []javasrc.Token, decls []javasrc.Decl) map[int]string {
	out := map[int]string{}
	for _, c := range javasrc.Classes(toks) {
		keeps := false
		for _, d := range decls {
			if d.Class == c.Name && !d.Anonymous && d.Name == "post" && len(d.Params) > 0 &&
				d.Params[0][strings.LastIndex(d.Params[0], ".")+1:] == "Action" {
				keeps = keeps || asyncaudit.KeepsContext(toks, d)
			}
		}
		if keeps {
			continue
		}
		for _, a := range actionhandler.Actions(toks, c) {
			if a.Name == "" || !a.HasFlag("ASYNC") {
				continue
			}
			for _, d := range decls {
				if d.Class == c.Name && !d.Anonymous && d.Name == "do"+strings.ToUpper(a.Name[:1])+a.Name[1:] {
					out[d.Body[0]] = a.Name
				}
			}
		}
	}
	return out
}
