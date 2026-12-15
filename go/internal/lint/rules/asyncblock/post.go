package asyncblock

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/actionhandler"
)

// blockPost is the row for an ASYNC action that blocks in a class whose post() override does not hand it to an
// executor (D1, issue #1565): the override exists, but not for this action.
const blockPost = "blocks the shared engine thread (%s) and the class's post() override does not hand it to an " +
	"executor: name the action in post() and pass new Invocation(this, %s, arg, cx) to your own executor, or keep a " +
	"plain ASYNC handler to short bounded work only (" + fix + ")"

// handedOver is the set of ASYNC actions a post(Action...) override of the class hands to an executor: a post() whose
// body holds `Invocation` (the sanctioned hand-off) covers the actions it names (the action's constant, as in
// `action == flush`), or every action when it names none (a generic hand-off). A post() without `Invocation`, such
// as one that only calls super.post(), covers none.
func handedOver(toks []javasrc.Token, posts []javasrc.Decl, actions []actionhandler.Action) map[string]bool {
	covered := map[string]bool{}
	for _, p := range posts {
		invoked, named := false, map[string]bool{}
		for _, t := range toks[p.Body[0]:p.Body[1]] {
			invoked = invoked || t.Text == "Invocation"
			for _, a := range actions {
				if t.Kind == javasrc.TokIdent && t.Text == a.Name {
					named[a.Name] = true
				}
			}
		}
		if !invoked {
			continue
		}
		for _, a := range actions {
			if len(named) == 0 || named[a.Name] {
				covered[a.Name] = true
			}
		}
	}
	return covered
}
