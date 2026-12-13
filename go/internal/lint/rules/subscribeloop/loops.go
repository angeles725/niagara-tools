package subscribeloop

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// loop is one loop: the token of its keyword (or of forEach), its header and its body, as token ranges [from, to).
type loop struct {
	at           int
	header, body [2]int
}

var capName = regexp.MustCompile(`^[A-Z][A-Z0-9_]+$|(?i)max|limit|cap|bound`)

// capOperand: a token that fixes a size: a number other than 0, an UPPER_CASE constant, or a name with max, limit, cap or bound.
func capOperand(t javasrc.Token) bool {
	return (t.Kind == javasrc.TokNumber && t.Text != "0") || (t.Kind == javasrc.TokIdent && capName.MatchString(t.Text))
}

// capped reports whether the loop's header or body caps its iterations.
func (l loop) capped(toks []javasrc.Token) bool {
	for k := l.header[0]; k < l.header[1]; k++ {
		switch t := toks[k]; {
		case t.Text == "limit" || t.Text == "subList" || t.Text == "min":
			return true
		case (t.Text == "<" || t.Text == ">") && k+1 < l.header[1]:
			next := k + 1
			if toks[next].Text == "=" && next+1 < l.header[1] {
				next++
			}
			if capOperand(toks[next]) {
				return true
			}
		}
	}
	for k := l.body[0]; k+1 < l.body[1]; k++ {
		if toks[k].Text != "if" || toks[k+1].Text != "(" {
			continue
		}
		end := closing(toks, k+1, l.body[1])
		cond, compares := false, false
		for _, t := range toks[k+2 : end] {
			cond = cond || capOperand(t)
			compares = compares || t.Text == "<" || t.Text == ">" || t.Text == "="
		}
		if !cond || !compares {
			continue
		}
		for _, t := range toks[end+1 : statementEnd(toks, end+1, l.body[1])] {
			if t.Text == "break" || t.Text == "return" || t.Text == "continue" {
				return true
			}
		}
	}
	return false
}

// findLoops lists every for, while, do and forEach( loop of the file.
func findLoops(toks []javasrc.Token) []loop {
	var out []loop
	for i, t := range toks {
		open := i + 1
		switch {
		case (t.Text == "for" || t.Text == "while") && open < len(toks) && toks[open].Text == "(":
			end := closing(toks, open, len(toks))
			if t.Text == "while" && end+1 < len(toks) && toks[end+1].Text == ";" {
				continue // the tail of a do loop: its own `do` keyword holds the loop
			}
			out = append(out, loop{i, [2]int{open, end}, [2]int{end + 1, statementEnd(toks, end+1, len(toks))}})
		case t.Text == "do" && open < len(toks):
			end := statementEnd(toks, open, len(toks))
			l := loop{at: i, body: [2]int{open, end}}
			if end+1 < len(toks) && toks[end].Text == "while" && toks[end+1].Text == "(" {
				l.header = [2]int{end + 1, closing(toks, end+1, len(toks))}
			}
			out = append(out, l)
		case t.Text == "forEach" && i > 0 && toks[i-1].Text == "." && open < len(toks) && toks[open].Text == "(":
			from := i - 1
			for from > 0 && toks[from-1].Text != ";" && toks[from-1].Text != "{" && toks[from-1].Text != "}" {
				from--
			}
			out = append(out, loop{i, [2]int{from, i}, [2]int{open, closing(toks, open, len(toks))}})
		}
	}
	return out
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
