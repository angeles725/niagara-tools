// The token scans of lint-context-unused: the class header, the @NiagaraRpc methods, the Context parameter, the writes and the
// waiver comment (the rule itself is in contextunused.go).

package contextunused

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// rpcMethods is the 0-based line of the name of each method annotated @NiagaraRpc: after the annotation, the other
// annotations, modifiers and the return type are read past, and the first ( outside an annotation's arguments follows
// the method name.
func rpcMethods(toks []javasrc.Token) map[int]bool {
	out := map[int]bool{}
	for k := 0; k+1 < len(toks); k++ {
		if toks[k].Text != "@" || toks[k+1].Text != "NiagaraRpc" {
			continue
		}
		for j := k + 2; j < len(toks); j++ {
			switch toks[j].Text {
			case "(":
				if toks[j-1].Text == "NiagaraRpc" { // the annotation's own arguments
					j = javasrc.CloseOf(toks, j)
					continue
				}
				out[toks[j-1].Line] = true
			case "@": // another annotation: its (qualified) name, then its arguments
				for j+2 < len(toks) && toks[j+2].Text == "." {
					j += 2
				}
				if j+2 < len(toks) && toks[j+2].Text == "(" {
					j = javasrc.CloseOf(toks, j+2)
				} else {
					j++
				}
				continue
			case ";", "{", "}":
			default:
				continue
			}
			break
		}
	}
	return out
}

// contextParam is the name of d's first parameter whose type is Context ("" when it has none). The parameter list is the
// parentheses before the body's opening brace.
func contextParam(toks []javasrc.Token, d javasrc.Decl) string {
	k := d.Body[0] - 1 // the opening brace
	for k >= 0 && toks[k].Text != ")" {
		k--
	}
	end, depth := k, 0
	for ; k >= 0; k-- {
		if toks[k].Text == ")" {
			depth++
		} else if toks[k].Text == "(" {
			if depth--; depth == 0 {
				break
			}
		}
	}
	if k < 0 {
		return ""
	}
	var param []javasrc.Token
	for _, t := range append(toks[k+1:end:end], javasrc.Token{Text: ","}) {
		if t.Text != "," {
			param = append(param, t)
			continue
		}
		if n := len(param); n >= 2 && param[n-2].Text == "Context" && param[n-1].Kind == javasrc.TokIdent {
			return param[n-1].Text
		}
		param = param[:0]
	}
	return ""
}

// names reports whether body holds the identifier name.
func names(body []javasrc.Token, name string) bool {
	for _, t := range body {
		if t.Kind == javasrc.TokIdent && t.Text == name {
			return true
		}
	}
	return false
}

// firstWrite is the first call in body that writes a component other than this without a Context: a one-argument
// .setXxx(v) or a two-argument .set(prop, v), on a receiver not in skip. what is the call as the row writes it and
// line its 1-based line.
func firstWrite(body []javasrc.Token, skip map[string]bool) (what string, line int, ok bool) {
	for k := 1; k+2 < len(body); k++ {
		t := body[k]
		if t.Kind != javasrc.TokIdent || body[k-1].Text != "." || body[k+1].Text != "(" || k < 2 {
			continue
		}
		if recv := body[k-2].Text; recv == "this" || recv == "super" || skip[recv] {
			continue
		}
		n := linescan.Args(body, k+1)
		switch {
		case setter.MatchString(t.Text) && n == 1 && !notComponent[t.Text]:
			return t.Text + "(v)", t.Line + 1, true
		case t.Text == "set" && n == 2 && !strings.ContainsAny(body[k+2].Text[:1], "0123456789"):
			return "set(prop, v)", t.Line + 1, true
		}
	}
	return "", 0, false
}

// created are the names body gives a new object: a write on one, not mounted yet, has no permission or audit to lose.
func created(body []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for k := 0; k+2 < len(body); k++ {
		if body[k+1].Text == "=" && body[k+2].Text == "new" {
			out[body[k].Text] = true
		}
	}
	return out
}
