// The token scans of lint-job-result-cap: the cap of a class, the loops, the adds inside them (the rule is in
// jobresultcap.go).

package jobresultcap

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// capName: an identifier named like a cap (maxResults, MAX_RESULTS, resultLimit, RESULT_CAP, limit).
var capName = regexp.MustCompile(`^(max|limit|cap)([A-Z_0-9]|$)|[a-z0-9_](Max|Limit|Cap)([A-Z_0-9]|$)|(^|_)(MAX|LIMIT|CAP)(_|$)`)

func number(t javasrc.Token) bool { return t.Text != "" && t.Text[0] >= '0' && t.Text[0] <= '9' }

// constant: an upper-case name (a constant of the code: MAX, Names.ALL is read by its last name).
func constant(t javasrc.Token) bool {
	return t.Kind == javasrc.TokIdent && !number(t) && t.Text == strings.ToUpper(t.Text) && strings.ToLower(t.Text) != t.Text
}

// capped: the class body names a cap, or breaks out of a count: a break or return under an if whose condition compares with
// a number.
func capped(toks []javasrc.Token, body [2]int) bool {
	for k := body[0]; k < body[1]; k++ {
		if toks[k].Kind == javasrc.TokIdent && capName.MatchString(toks[k].Text) {
			return true
		}
		if toks[k].Text != "if" || k+1 >= body[1] || toks[k+1].Text != "(" {
			continue
		}
		end := linescan.CloseParen(toks, k+1)
		counted := false
		for _, t := range toks[k+2 : min(end, len(toks))] {
			counted = counted || number(t)
		}
		if !counted || end >= body[1] {
			continue
		}
		for _, t := range toks[end+1 : min(linescan.StmtEnd(toks, end+1), len(toks))] {
			if t.Text == "break" || t.Text == "return" {
				return true
			}
		}
	}
	return false
}

// bounded: the loop condition is a number or constant bound: a classic for's middle part, a while's condition, or the
// iterable of an enhanced for.
func bounded(head []javasrc.Token) bool {
	cond := head
	semi, colon := -1, -1
	for i, t := range head {
		if t.Text == ";" && semi < 0 {
			cond, semi = head[i+1:], i
		} else if t.Text == ";" {
			cond = head[semi+1 : i]
			break
		}
		if t.Text == ":" && colon < 0 && semi < 0 {
			colon = i
		}
	}
	if colon >= 0 && semi < 0 {
		cond = head[colon+1:]
		for _, t := range cond {
			if constant(t) {
				return true
			}
		}
		return false
	}
	for _, t := range cond {
		if number(t) || constant(t) {
			return true
		}
	}
	return false
}

// loopBodies are the token ranges [from, to) of the bodies of the unbounded loops of body.
func loopBodies(toks []javasrc.Token, body [2]int) [][2]int {
	var out [][2]int
	for k := body[0]; k < body[1]; k++ {
		switch toks[k].Text {
		case "for", "while":
			if k+1 < len(toks) && toks[k+1].Text == "(" {
				end := linescan.CloseParen(toks, k+1)
				if end+1 < len(toks) && !bounded(toks[k+2:end]) {
					out = append(out, [2]int{end + 1, linescan.StmtEnd(toks, end+1)})
				}
			}
		case "do":
			out = append(out, [2]int{k + 1, linescan.StmtEnd(toks, k+1)})
		case "forEach":
			if k+1 < len(toks) && toks[k+1].Text == "(" {
				out = append(out, [2]int{k + 2, linescan.CloseParen(toks, k+1)})
			}
		}
	}
	return out
}

// jobAdd is one add( on the job itself: the token index of add and how a row writes the call.
type jobAdd struct {
	at   int
	call string
}

// addsInLoops lists, in token order, the add( calls on this (or bare) with two, three or five arguments that sit inside an
// unbounded loop of body.
func addsInLoops(toks []javasrc.Token, body [2]int) []jobAdd {
	var out []jobAdd
	for _, r := range loopBodies(toks, body) {
		for k := max(r[0], 1); k+1 < min(r[1], len(toks)); k++ {
			if toks[k].Text != "add" || toks[k+1].Text != "(" {
				continue
			}
			recv := ""
			if toks[k-1].Text == "." {
				if k < 2 || toks[k-2].Text != "this" || k >= 3 && toks[k-3].Text == "." {
					continue
				}
				recv = "this."
			} else if toks[k-1].Kind == javasrc.TokIdent || toks[k-1].Text == ">" && (k < 2 || toks[k-2].Text != "-") || toks[k-1].Text == "new" {
				continue // a declaration: void add(...)
			}
			args := linescan.ArgRanges(toks, k+1)
			if n := len(args); n != 2 && n != 3 && n != 5 {
				continue
			}
			name := linescan.Render(toks[args[0][0]:args[0][1]])
			out = append(out, jobAdd{at: k, call: recv + "add(" + name + ", ...)"})
		}
	}
	return out
}
