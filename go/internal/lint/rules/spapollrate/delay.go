package spapollrate

import (
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/jssrc"
)

// bindings maps each name bound once by `const|let|var NAME = <product of numbers>` to its value in ms; a name bound
// twice, or to anything else, is not in the map.
func bindings(toks []jssrc.Token) map[string]float64 {
	out, seen := map[string]float64{}, map[string]bool{}
	for i := 0; i+3 < len(toks); i++ {
		if k := toks[i].Text; (k != "const" && k != "let" && k != "var") || toks[i+1].Kind != jssrc.Ident || toks[i+2].Text != "=" {
			continue
		}
		name := toks[i+1].Text
		if seen[name] {
			delete(out, name)
			continue
		}
		seen[name] = true
		if v, ok := interval(toks[i+3:jssrc.Expr(toks, i+3)], nil); ok {
			out[name] = v
		}
	}
	return out
}

// interval reads a delay: numbers and names of consts joined by `*`.
func interval(ts []jssrc.Token, consts map[string]float64) (float64, bool) {
	if len(ts) == 0 || len(ts)%2 == 0 {
		return 0, false
	}
	prod := 1.0
	for k, t := range ts {
		if k%2 == 1 {
			if t.Text != "*" {
				return 0, false
			}
			continue
		}
		switch {
		case t.Kind == jssrc.Number:
			v, err := strconv.ParseFloat(strings.ReplaceAll(t.Text, "_", ""), 64)
			if err != nil {
				return 0, false
			}
			prod *= v
		case t.Kind == jssrc.Ident:
			v, ok := consts[t.Text]
			if !ok {
				return 0, false
			}
			prod *= v
		default:
			return 0, false
		}
	}
	return prod, true
}
