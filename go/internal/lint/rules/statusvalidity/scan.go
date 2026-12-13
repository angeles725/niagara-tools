// The token scans of lint-status-validity: statements, status receivers and the two rows (the rule itself is in
// statusvalidity.go).

package statusvalidity

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

type hit struct {
	line int
	recv string
	how  string
}

// statements splits the tokens at ; { and }, keeping the non-empty runs.
func statements(toks []javasrc.Token) [][2]int {
	var out [][2]int
	from := 0
	for k, t := range toks {
		if t.Text == ";" || t.Text == "{" || t.Text == "}" {
			if k > from {
				out = append(out, [2]int{from, k})
			}
			from = k + 1
		}
	}
	return out
}

// condition is the parenthesis of the first if or while of the statement, else the statement.
func condition(toks []javasrc.Token, sp [2]int) [2]int {
	for k := sp[0]; k+1 < sp[1]; k++ {
		if (toks[k].Text == "if" || toks[k].Text == "while") && toks[k+1].Text == "(" {
			return [2]int{k + 2, linescan.CloseParen(toks, k+1)}
		}
	}
	return sp
}

// statusLocals are the names declared with the type BStatus (locals, fields and parameters).
func statusLocals(toks []javasrc.Token) map[string]bool {
	out := map[string]bool{}
	for k := 0; k+1 < len(toks); k++ {
		if toks[k].Text == "BStatus" && toks[k+1].Kind == javasrc.TokIdent && (k == 0 || toks[k-1].Text != ".") {
			out[toks[k+1].Text] = true
		}
	}
	return out
}

// receiver is the text of the call chain before the "." that precedes the method name at k, "" when it has none.
func receiver(toks []javasrc.Token, k int) string {
	if k < 2 || toks[k-1].Text != "." {
		return ""
	}
	j := k - 2
	for {
		if toks[j].Text == ")" {
			depth := 0
			for ; j >= 0; j-- {
				if toks[j].Text == ")" {
					depth++
				} else if toks[j].Text == "(" {
					if depth--; depth == 0 {
						break
					}
				}
			}
			j--
		}
		if j < 0 || toks[j].Kind != javasrc.TokIdent {
			return ""
		}
		if j >= 2 && toks[j-1].Text == "." {
			j -= 2
			continue
		}
		break
	}
	var b strings.Builder
	for _, t := range toks[j : k-1] {
		b.WriteString(t.Text)
	}
	return b.String()
}

// call: the token at k is the name of a no-argument call.
func call(toks []javasrc.Token, k int) bool {
	return k+2 < len(toks) && toks[k+1].Text == "(" && toks[k+2].Text == ")"
}

// faultNull lists, for each receiver in the condition range with isFault() and isNull() and no isDown(), isStale() or
// isDisabled() anywhere in it, the line of the first of the two.
func faultNull(toks []javasrc.Token, c [2]int) []hit {
	first := map[string]int{}
	seen := map[string]int{}
	var order []string
	for k := c[0]; k < c[1]; k++ {
		if !call(toks, k) {
			continue
		}
		switch toks[k].Text {
		case "isDown", "isStale", "isDisabled":
			return nil
		case "isFault", "isNull":
			r := receiver(toks, k)
			if r == "" {
				continue
			}
			bit := 1
			if toks[k].Text == "isNull" {
				bit = 2
			}
			if _, ok := first[r]; !ok {
				first[r] = toks[k].Line
				order = append(order, r)
			}
			seen[r] |= bit
		}
	}
	var out []hit
	for _, r := range order {
		if seen[r] == 3 {
			out = append(out, hit{line: first[r], recv: r})
		}
	}
	return out
}

var gateNames = map[string]bool{"ok": true, "valid": true, "good": true}

// isOk lists the isOk() calls of a statement on a status whose result gates a value.
func isOk(toks []javasrc.Token, sp [2]int, locals map[string]bool) []hit {
	var out []hit
	for k := sp[0]; k < sp[1]; k++ {
		if toks[k].Text != "isOk" || !call(toks, k) {
			continue
		}
		r := receiver(toks, k)
		if !strings.HasSuffix(r, "getStatus()") && !locals[r] {
			continue
		}
		if name := assignedTo(toks, sp[0], k); gateNames[name] {
			out = append(out, hit{toks[k].Line, r, "assigned to " + name})
		} else if skips(toks, sp, k) {
			out = append(out, hit{toks[k].Line, r, "an if that skips"})
		}
	}
	return out
}

// assignedTo is the name that the statement start..k assigns to (`name =` before k, not ==), "" when none.
func assignedTo(toks []javasrc.Token, from, k int) string {
	for j := from; j+1 < k; j++ {
		if toks[j].Kind == javasrc.TokIdent && toks[j+1].Text == "=" && (j+2 >= len(toks) || toks[j+2].Text != "=") {
			return toks[j].Text
		}
	}
	return ""
}

// skips: the isOk() at k is in the condition of an if whose branch holds continue, break or return.
func skips(toks []javasrc.Token, sp [2]int, k int) bool {
	for j := sp[0]; j+1 < sp[1]; j++ {
		if toks[j].Text != "if" || toks[j+1].Text != "(" {
			continue
		}
		end := linescan.CloseParen(toks, j+1)
		if k < j+2 || k >= end {
			continue
		}
		for _, t := range toks[end+1 : min(linescan.StmtEnd(toks, end+1), len(toks))] {
			if t.Text == "continue" || t.Text == "break" || t.Text == "return" {
				return true
			}
		}
	}
	return false
}
