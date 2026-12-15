package asyncaudit

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// keepsContext reports whether the post(Action, ...) override d builds a `new Invocation(...)` whose last argument is
// the name of its own Context parameter.
func keepsContext(toks []javasrc.Token, d javasrc.Decl) bool {
	cx := contextParam(toks, d)
	if cx == "" {
		return false
	}
	for i := d.Body[0]; i+2 < d.Body[1]; i++ {
		if toks[i].Text != "new" || toks[i+1].Text != "Invocation" || toks[i+2].Text != "(" {
			continue
		}
		depth, last := 0, i+2
		for k := i + 2; k < d.Body[1]; k++ {
			switch toks[k].Text {
			case "(", "[", "{":
				depth++
			case ")", "]", "}":
				if depth--; depth == 0 {
					return k-last == 2 && toks[last+1].Text == cx // the last argument is the Context parameter alone
				}
			case ",":
				if depth == 1 {
					last = k
				}
			}
		}
	}
	return false
}

// contextParam is the name of the Context parameter of the declaration d: the identifier after "Context" in the
// parameter list that stands before its body.
func contextParam(toks []javasrc.Token, d javasrc.Decl) string {
	for k := d.Body[0] - 1; k > 0; k-- {
		if toks[k].Text == "post" && toks[k+1].Text == "(" && toks[k].Line == d.Line {
			for j := k + 2; j+1 < d.Body[0]; j++ {
				if toks[j].Text == "Context" && toks[j+1].Kind == javasrc.TokIdent {
					return toks[j+1].Text
				}
			}
			return ""
		}
	}
	return ""
}

// KeepsContext reports whether the post(Action, ...) override d queues `new Invocation(...)` with its own Context as
// the last argument: the run that follows has the caller's Context (lint-ord-target-context reads it too).
func KeepsContext(toks []javasrc.Token, d javasrc.Decl) bool { return keepsContext(toks, d) }
