// The pulse-property scan of lint-setter-action: the branches of changed() for one property and the set-to-false in them.

package setteraction

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// pulse is one write-back: the token index of its set call and how a row writes it.
type pulse struct {
	at   int
	call string
}

// pulses lists the set-to-false of the property a branch tests, in the branches `if (p == X)` of a changed() body.
func pulses(toks []javasrc.Token, body [2]int, p string) []pulse {
	var out []pulse
	for k := body[0]; k+1 < body[1]; k++ {
		if toks[k].Text != "if" || toks[k+1].Text != "(" {
			continue
		}
		end := linescan.CloseParen(toks, k+1)
		for _, x := range tested(toks[k+2:min(end, len(toks))], p) {
			rng := [2]int{end + 1, min(linescan.StmtEnd(toks, end+1), len(toks))}
			for j := rng[0]; j+2 < rng[1]; j++ {
				if call := falseSet(toks, j, x); call != "" {
					out = append(out, pulse{j, call})
				}
			}
		}
	}
	return out
}

// tested lists the names X a condition compares with p: p == X, X == p, p.equals(X), X.equals(p).
func tested(c []javasrc.Token, p string) []string {
	at := func(k int) string {
		if k < 0 || k >= len(c) {
			return ""
		}
		return c[k].Text
	}
	var out []string
	for j, t := range c {
		if t.Text != p || at(j-1) == "." {
			continue
		}
		switch {
		case at(j+1) == "=" && at(j+2) == "=":
			out = append(out, at(j+3))
		case at(j+1) == "." && at(j+2) == "equals" && at(j+3) == "(":
			out = append(out, at(j+4))
		case at(j-1) == "=" && at(j-2) == "=":
			out = append(out, at(j-3))
		case at(j-1) == "(" && at(j-2) == "equals" && at(j-3) == ".":
			out = append(out, at(j-4))
		}
	}
	return out
}

// falseSet: the call at j, with no receiver (or this), sets property x to false; it returns how a row writes it.
func falseSet(toks []javasrc.Token, j int, x string) string {
	t := toks[j]
	if t.Kind != javasrc.TokIdent || j+1 >= len(toks) || toks[j+1].Text != "(" || !strings.HasPrefix(t.Text, "set") ||
		j > 0 && toks[j-1].Text == "." && (j < 2 || toks[j-2].Text != "this") {
		return ""
	}
	arg := func(i int) string {
		var b strings.Builder
		for ; j+i < len(toks) && toks[j+i].Text != "," && toks[j+i].Text != ")"; i++ {
			b.WriteString(toks[j+i].Text)
		}
		return b.String()
	}
	switch {
	case (t.Text == "set" || t.Text == "setBoolean") && j+3 < len(toks) && toks[j+2].Text == x && toks[j+3].Text == ",":
		if v := arg(4); v == "false" || v == "BBoolean.FALSE" || v == "BBoolean.make(false" || v == "BBoolean.getBoolean(false" {
			return x + " back to false with " + t.Text + "(" + x + ", " + v + ")"
		}
	case strings.EqualFold(t.Text, "set"+x) && arg(2) == "false":
		return x + " back to false with " + t.Text + "(false)"
	}
	return ""
}
