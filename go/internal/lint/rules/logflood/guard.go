package logflood

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// guarded lists the token ranges of body where a log call runs only on a change: the then-branch of an
// `if (...)` whose condition compares against another value, and everything after an
// `if (...) return|continue|break;` of such a condition up to the end of its block. The condition compares when it
// holds `!=` or `==` with no null, number, string or boolean operand, or a call to equals( or compareTo(.
func guarded(toks []javasrc.Token, body [2]int) [][2]int {
	var out [][2]int
	for i := body[0]; i+1 < body[1]; i++ {
		if toks[i].Text != "if" || toks[i+1].Text != "(" {
			continue
		}
		condEnd := closing(toks, i+1, body[1])
		if !compares(toks, i+2, condEnd) {
			continue
		}
		from := condEnd + 1
		to := statementEnd(toks, from, body[1])
		out = append(out, [2]int{from, to})
		first := from
		if first < body[1] && toks[first].Text == "{" {
			first++
		}
		if first < body[1] && (toks[first].Text == "return" || toks[first].Text == "continue" || toks[first].Text == "break") {
			out = append(out, [2]int{to, blockEnd(toks, to, body[1])})
		}
	}
	return out
}

// compares reports whether toks[from:to) compares two values of the callback's own state.
func compares(toks []javasrc.Token, from, to int) bool {
	for k := from; k < to; k++ {
		switch t := toks[k]; {
		case t.Text == "equals" || t.Text == "compareTo":
			if k+1 < to && toks[k+1].Text == "(" {
				return true
			}
		case (t.Text == "!" || t.Text == "=") && k+2 < to && toks[k+1].Text == "=" && k > from:
			if !fixed(toks[k-1]) && !fixed(toks[k+2]) {
				return true
			}
		}
	}
	return false
}

// fixed is an operand that is no remembered state: null, a boolean or a number or string literal.
func fixed(t javasrc.Token) bool {
	return t.Kind == javasrc.TokLiteral || t.Kind == javasrc.TokNumber || t.Text == "null" || t.Text == "true" || t.Text == "false"
}

// statementEnd is the index just past the statement at toks[from]: a braced block, or the text to its `;`.
func statementEnd(toks []javasrc.Token, from, end int) int {
	if from < end && toks[from].Text == "{" {
		return closing(toks, from, end) + 1
	}
	for depth, k := 0, from; k < end; k++ {
		switch toks[k].Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case ";":
			if depth == 0 {
				return k + 1
			}
		}
	}
	return end
}

// blockEnd is the index of the "}" that closes the block holding toks[from], or end.
func blockEnd(toks []javasrc.Token, from, end int) int {
	for depth, k := 0, from; k < end; k++ {
		switch toks[k].Text {
		case "{":
			depth++
		case "}":
			if depth--; depth < 0 {
				return k
			}
		}
	}
	return end
}

// closing is the index of the bracket that closes the one at toks[open], or end.
func closing(toks []javasrc.Token, open, end int) int {
	for depth, k := 0, open; k < end; k++ {
		switch toks[k].Text {
		case "(", "{", "[":
			depth++
		case ")", "}", "]":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return end
}
