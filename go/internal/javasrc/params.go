package javasrc

import (
	"strings"
)

// params is the type of each parameter in a parameter list's tokens.
func params(list []Token) []string {
	var out []string
	depth, from := 0, 0
	for j := 0; j <= len(list); j++ {
		if j < len(list) {
			switch list[j].Text {
			case "<", "(":
				depth++
			case ">", ")":
				depth--
			}
			if list[j].Text != "," || depth != 0 {
				continue
			}
		}
		if j > from {
			out = append(out, paramType(list[from:j]))
		}
		from = j + 1
	}
	return out
}

// paramType drops a parameter's annotations, final and name; a C-style "int a[]" is "int[]".
func paramType(p []Token) string {
	var kept []Token
	for j := 0; j < len(p); j++ {
		switch {
		case p[j].Text == "@" && j+1 < len(p):
			j++ // the annotation name, then its arguments
			if j+1 < len(p) && p[j+1].Text == "(" {
				j = CloseOf(p, j+1)
			}
		case p[j].Text == "final":
		default:
			kept = append(kept, p[j])
		}
	}
	suffix := ""
	for len(kept) >= 2 && kept[len(kept)-1].Text == "]" && kept[len(kept)-2].Text == "[" {
		kept, suffix = kept[:len(kept)-2], suffix+"[]"
	}
	if len(kept) > 1 {
		kept = kept[:len(kept)-1] // the name
	}
	var b strings.Builder
	for _, t := range kept {
		b.WriteString(t.Text)
	}
	return b.String() + suffix
}

// ParamList is the "(" and ")" of the parameter list of the method whose body opens before or at toks[brace]: the
// last ")" before it (past any throws clause) matched back; 0, 0 when there is none.
func ParamList(toks []Token, brace int) (int, int) {
	for k := brace - 1; k > 0; k-- {
		if toks[k].Text == ")" {
			if open := OpenOf(toks, k); open > 0 {
				return open, k
			}
			break
		}
	}
	return 0, 0
}
