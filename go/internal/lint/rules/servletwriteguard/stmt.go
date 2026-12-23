package servletwriteguard

import "github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"

// Where statements, blocks and the operands of a condition start and end.

func (a *analysis) startsStatement(i int) bool {
	t := a.toks[i-1].Text
	return t == "{" || t == "}" || t == ";" || t == ":" // a case label
}

// stmtEnd is the end of a branch: a block or a simple statement. A compound statement without braces is not
// read, so the branch is empty.
func (a *analysis) stmtEnd(k int) int {
	switch a.toks[k].Text {
	case "if", "for", "while", "do", "try", "switch", "synchronized":
		return k
	}
	return linescan.StmtEnd(a.toks, k)
}

var exitWords = map[string]bool{"return": true, "throw": true, "continue": true, "break": true}

// exits reports whether the branch at k always leaves: it is an exit, or a block with one of its own.
func (a *analysis) exits(k int) bool {
	if a.toks[k].Text != "{" {
		return exitWords[a.toks[k].Text]
	}
	depth := 0
	for j := k; j < len(a.toks); j++ {
		switch t := a.toks[j].Text; {
		case t == "{":
			depth++
		case t == "}":
			if depth--; depth == 0 {
				return false
			}
		case depth == 1 && exitWords[t] && a.startsStatement(j):
			return true
		}
	}
	return false
}

// blockEnd is the "}" that closes the block holding token i, or the next case label of its switch.
func (a *analysis) blockEnd(i int) int {
	depth := 0
	for ; i < len(a.toks); i++ {
		switch a.toks[i].Text {
		case "{":
			depth++
		case "}":
			if depth--; depth < 0 {
				return i
			}
		case "case", "default":
			if depth == 0 {
				return i
			}
		}
	}
	return i
}

// exprEnd is the end of the expression at k, before its ";".
func (a *analysis) exprEnd(k int) int {
	end := linescan.StmtEnd(a.toks, k)
	if end > k && a.toks[end-1].Text == ";" {
		end--
	}
	return end
}

// split cuts [from, to) at the operator op outside every bracket.
func (a *analysis) split(from, to int, op string) [][2]int {
	var out [][2]int
	depth, start := 0, from
	for i := from; i < to; i++ {
		switch t := a.toks[i].Text; {
		case t == "(" || t == "[" || t == "{":
			depth++
		case t == ")" || t == "]" || t == "}":
			depth--
		case depth == 0 && i+len(op) <= to && linescan.Render(a.toks[i:i+len(op)]) == op:
			out = append(out, [2]int{start, i})
			i += len(op) - 1
			start = i + 1
		}
	}
	return append(out, [2]int{start, to})
}
