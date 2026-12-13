// The branch scans of lint-failed-read-default: which conditions say "the read failed", and the zero returns they guard.

package failedreaddefault

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

var spell = strings.NewReplacer("||", " || ", "&&", " && ", "==", " == ", "!=", " != ")

// text writes a condition's tokens as source.
func text(t []javasrc.Token) string { return spell.Replace(linescan.Render(t)) }

// hit is one zero return: the token index of its `return` and the condition it is a branch of.
type hit struct {
	at    int
	where string
}

var (
	failCalls = map[string]bool{"isFault": true, "isNull": true, "isDown": true, "isStale": true, "isDisabled": true}
	okCalls   = map[string]bool{"isValid": true, "isOk": true}
)

// polarity says what a condition's truth means: fail (a failed read), or ok (a good read; also a plain `!= null`). A condition
// with a comparison operator beside an ok test is neither: it may be a decision, not a read check.
func polarity(c []javasrc.Token) (fail, ok bool) {
	cmp := false
	for k, t := range c {
		next := func(i int) string {
			if k+i < len(c) {
				return c[k+i].Text
			}
			return ""
		}
		switch {
		case t.Text == "<" || t.Text == ">":
			cmp = true
		case t.Text == "null" && k >= 2 && c[k-1].Text == "=" && c[k-2].Text == "=":
			fail = true
		case t.Text == "null" && k >= 2 && c[k-1].Text == "=" && c[k-2].Text == "!":
			ok = true
		case t.Text == "null" && next(1) == "=" && next(2) == "=":
			fail = true
		case t.Text == "null" && next(1) == "!" && next(2) == "=":
			ok = true
		case t.Kind == javasrc.TokIdent && next(1) == "(" && (failCalls[t.Text] || okCalls[t.Text]):
			if negated(c, k) == failCalls[t.Text] { // !isFault() is ok, !isValid() is fail
				ok = true
			} else {
				fail = true
			}
		}
	}
	if cmp && !fail {
		return false, false
	}
	return fail, ok && !fail
}

// negated: the call at k is the operand of a `!` (its receiver chain a.b().c is read back to it).
func negated(c []javasrc.Token, k int) bool {
	j := k - 1
	for j >= 0 {
		switch {
		case c[j].Text == "." || c[j].Kind == javasrc.TokIdent:
			j--
		case c[j].Text == ")":
			for depth := 0; j >= 0; j-- {
				if c[j].Text == ")" {
					depth++
				} else if c[j].Text == "(" {
					if depth--; depth == 0 {
						j--
						break
					}
				}
			}
		default:
			return c[j].Text == "!" && (j+1 >= len(c) || c[j+1].Text != "=")
		}
	}
	return false
}

// hits lists the zero returns of a method body in a failure branch: the then-branch of a failing test, the else-branch of a
// passing one, and the zero arm of a ternary.
func hits(toks []javasrc.Token, body [2]int) []hit {
	var out []hit
	for k := body[0]; k < body[1]; k++ {
		switch {
		case toks[k].Text == "if" && k+1 < body[1] && toks[k+1].Text == "(":
			c := linescan.CloseParen(toks, k+1)
			fail, ok := polarity(toks[k+2 : min(c, len(toks))])
			end := linescan.StmtEnd(toks, c+1)
			where := "in a branch for " + text(toks[k+2:min(c, len(toks))])
			if fail {
				out = append(out, zeros(toks, c+1, end, where)...)
			} else if ok && end+1 < body[1] && toks[end].Text == "else" && toks[end+1].Text != "if" {
				out = append(out, zeros(toks, end+1, linescan.StmtEnd(toks, end+1), "in the else branch of "+text(toks[k+2:c]))...)
			}
		case toks[k].Text == "return":
			out = append(out, ternary(toks, k)...)
		}
	}
	return out
}

// zeros: the `return <zero>;` statements in toks[from:to].
func zeros(toks []javasrc.Token, from, to int, where string) []hit {
	var out []hit
	for j := from; j+2 < to && j+2 < len(toks); j++ {
		if toks[j].Text == "return" && zero(toks, j+1) && toks[j+2].Text == ";" {
			out = append(out, hit{j, where})
		}
	}
	return out
}

// ternary: `return <test> ? <zero> : x;` with a failing test, or `return <test> ? x : <zero>;` with a passing one.
func ternary(toks []javasrc.Token, r int) []hit {
	end := linescan.StmtEnd(toks, r)
	q, col, depth := -1, -1, 0
	for j := r + 1; j < end; j++ {
		switch toks[j].Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case "?":
			if depth == 0 && q < 0 {
				q = j
			}
		case ":":
			if depth == 0 && q >= 0 && col < 0 {
				col = j
			}
		}
	}
	if q < 0 || col < 0 {
		return nil
	}
	fail, ok := polarity(toks[r+1 : q])
	where := "in a ternary for " + text(toks[r+1:q])
	switch {
	case fail && col == q+2 && zero(toks, q+1):
		return []hit{{q, where}}
	case ok && col+3 == end && zero(toks, col+1) && toks[col+2].Text == ";":
		return []hit{{col, where}}
	}
	return nil
}
