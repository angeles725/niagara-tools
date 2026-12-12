// The token scans of lint-context-unused: the class header, the @NiagaraRpc methods, the Context parameter, the writes and the
// waiver comment (the rule itself is in contextunused.go).

package contextunused

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// implemented is the simple names after `implements` in c's header.
func implemented(toks []javasrc.Token, c javasrc.Class) []string {
	var out []string
	in := false
	for k := c.At; k < c.Body[0]-1 && k < len(toks); k++ {
		switch {
		case toks[k].Text == "implements":
			in = true
		case in && toks[k].Kind == javasrc.TokIdent && (k+1 >= len(toks) || toks[k+1].Text != "."):
			out = append(out, toks[k].Text)
		}
	}
	return out
}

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
					j = closeParen(toks, j)
					continue
				}
				out[toks[j-1].Line] = true
			case "@": // another annotation: its (qualified) name, then its arguments
				for j+2 < len(toks) && toks[j+2].Text == "." {
					j += 2
				}
				if j+2 < len(toks) && toks[j+2].Text == "(" {
					j = closeParen(toks, j+2)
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

// closeParen is the index of the ) that closes the ( at open, or len(toks) when it never closes.
func closeParen(toks []javasrc.Token, open int) int {
	depth := 0
	for k := open; k < len(toks); k++ {
		switch toks[k].Text {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return len(toks)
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
// .setXxx(v) or a two-argument .set(prop, v). what is the call as the row writes it and line its 1-based line.
func firstWrite(body []javasrc.Token) (what string, line int, ok bool) {
	for k := 1; k+2 < len(body); k++ {
		t := body[k]
		if t.Kind != javasrc.TokIdent || body[k-1].Text != "." || body[k+1].Text != "(" || k < 2 {
			continue
		}
		if recv := body[k-2].Text; recv == "this" || recv == "super" {
			continue
		}
		n := args(body, k+1)
		switch {
		case setter.MatchString(t.Text) && n == 1 && !notComponent[t.Text]:
			return t.Text + "(v)", t.Line + 1, true
		case t.Text == "set" && n == 2 && !strings.ContainsAny(body[k+2].Text[:1], "0123456789"):
			return "set(prop, v)", t.Line + 1, true
		}
	}
	return "", 0, false
}

// args is the number of top-level arguments of the call whose ( is at open.
func args(body []javasrc.Token, open int) int {
	end := closeParen(body, open)
	if end == open+1 || end > len(body) {
		return 0
	}
	n, depth := 1, 0
	for k := open + 1; k < end; k++ {
		switch body[k].Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case ",":
			if depth == 0 {
				n++
			}
		}
	}
	return n
}

// waiver: above the method name's 0-based line, past any annotation lines, sits a // comment line carrying a marker with
// a reason. The comment-only test reads the stripped line, so a line inside a text block never counts.
func waiver(f *javasrc.File, nameLine int) (string, bool) {
	i := nameLine - 1
	for i >= 0 && strings.HasPrefix(strings.TrimSpace(f.Raw[i]), "@") {
		i--
	}
	if i < 0 {
		return "", false
	}
	above := strings.TrimSpace(f.Raw[i])
	if !strings.HasPrefix(above, "//") || strings.TrimSpace(f.Stripped()[i]) != "" {
		return "", false
	}
	m := marker.FindStringSubmatch(above)
	if m == nil {
		return "", false
	}
	return strings.TrimSpace(m[1]), true
}
