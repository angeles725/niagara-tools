package pkgoverlap

import "strings"

// graph is the dependency graph of the jars of one directory, by module part name.
type graph map[string]*module

func newGraph(mods []*module) graph {
	g := graph{}
	for _, m := range mods {
		g[m.name] = m
	}
	return g
}

// path is the shortest dependency chain from module from to module to, both ends included, or nil when from
// does not depend on to, directly or through other modules of the directory.
func (g graph) path(from, to string) []string {
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			var chain []string
			for n := to; n != ""; n = prev[n] {
				chain = append([]string{n}, chain...)
			}
			return chain
		}
		if m := g[cur]; m != nil {
			for _, d := range m.deps {
				if _, seen := prev[d]; !seen {
					prev[d] = cur
					queue = append(queue, d)
				}
			}
		}
	}
	return nil
}

// relation words how modules a and b are related: "b -> a (direct)", "b -> a (via c)" with the modules between
// them, or "a and b: unrelated" when neither depends on the other. related is false for the last.
func (g graph) relation(a, b string) (text string, related bool) {
	for _, p := range [][2]string{{b, a}, {a, b}} {
		chain := g.path(p[0], p[1])
		switch {
		case len(chain) == 2:
			return p[0] + " -> " + p[1] + " (direct)", true
		case len(chain) > 2:
			return p[0] + " -> " + p[1] + " (via " + strings.Join(chain[1:len(chain)-1], ", ") + ")", true
		}
	}
	return a + " and " + b + ": unrelated", false
}
