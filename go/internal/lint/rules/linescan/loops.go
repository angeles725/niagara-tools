package linescan

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// Loop is one loop of a body: the tokens of its head (the parentheses of for and while; none for do and forEach) and the token
// range [from, to) of its body.
type Loop struct {
	Head []javasrc.Token
	Body [2]int
}

// Loops lists, in source order, the for, while, do and forEach( loops of toks[body[0]:body[1]]. The body of a for or while is the
// statement after its parentheses (a block, or up to the first ;), that of a do the statement after it, that of a forEach( the
// arguments of the call (the lambda).
func Loops(toks []javasrc.Token, body [2]int) []Loop {
	var out []Loop
	for k := body[0]; k < body[1]; k++ {
		switch toks[k].Text {
		case "for", "while":
			if k+1 < len(toks) && toks[k+1].Text == "(" {
				end := javasrc.CloseOf(toks, k+1)
				if end+1 < len(toks) {
					out = append(out, Loop{toks[k+2 : end], [2]int{end + 1, StmtEnd(toks, end+1)}})
				}
			}
		case "do":
			out = append(out, Loop{nil, [2]int{k + 1, StmtEnd(toks, k+1)}})
		case "forEach":
			if k+1 < len(toks) && toks[k+1].Text == "(" {
				out = append(out, Loop{nil, [2]int{k + 2, javasrc.CloseOf(toks, k+1)}})
			}
		}
	}
	return out
}
