package linescan

import "github.com/angeles725/niagara-tools/go/internal/javasrc"

// BareCalls lists the names called with no receiver (`name(`) or on this (`this.name(`) in a method body.
func BareCalls(body []javasrc.Token) []string {
	var out []string
	for k, t := range body {
		if bareCall(body, k) {
			out = append(out, t.Text)
		}
	}
	return out
}

// bareCall reports whether toks[k] is a name called with no receiver or on this.
func bareCall(toks []javasrc.Token, k int) bool {
	if toks[k].Kind != javasrc.TokIdent || k+1 >= len(toks) || toks[k+1].Text != "(" {
		return false
	}
	return k == 0 || toks[k-1].Text != "." && toks[k-1].Text != "new" || k >= 2 && toks[k-1].Text == "." && toks[k-2].Text == "this"
}

// Reach maps each declaration (an index into decls) that a seed reaches to the seed it is reached from: a seed to itself,
// then, to any depth, each declaration of the same class that a reached one calls by its bare name (or this.name). A
// declaration reachable from two seeds belongs to the first seed in the order given.
func Reach(toks []javasrc.Token, decls []javasrc.Decl, seeds []int) map[int]int {
	root := map[int]int{}
	for _, s := range seeds {
		if _, ok := root[s]; !ok {
			root[s] = s
		}
	}
	for _, s := range seeds {
		queue := []int{s}
		for len(queue) > 0 {
			i := queue[0]
			queue = queue[1:]
			for _, name := range BareCalls(toks[decls[i].Body[0]:decls[i].Body[1]]) {
				for j, c := range decls {
					if _, done := root[j]; !done && c.Class == decls[i].Class && c.Name == name {
						root[j] = s
						queue = append(queue, j)
					}
				}
			}
		}
	}
	return root
}

// Declared maps each name that tokens declare (a field, a local, a parameter: `Type name` before one of = ; , ) :) to its
// type: the type's last name, or "<>" for a generic or array type. A name declared twice keeps its last type.
func Declared(toks []javasrc.Token) map[string]string {
	out := map[string]string{}
	for k := 0; k+2 < len(toks); k++ {
		if toks[k+1].Kind != javasrc.TokIdent || notType[toks[k+1].Text] {
			continue
		}
		switch toks[k+2].Text {
		case "=", ";", ",", ")", ":":
		default:
			continue
		}
		switch t := toks[k]; {
		case t.Kind == javasrc.TokIdent && !notType[t.Text]:
			out[toks[k+1].Text] = t.Text
		case t.Text == ">" || t.Text == "]":
			out[toks[k+1].Text] = "<>"
		}
	}
	return out
}

var notType = map[string]bool{"return": true, "new": true, "throw": true, "else": true, "case": true, "assert": true,
	"yield": true, "instanceof": true, "package": true, "import": true}
