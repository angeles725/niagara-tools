package pkgoverlap

import (
	"fmt"
	"sort"
	"strings"
)

// report is the rows and the counts of one run.
type report struct {
	jars, packages, unrelated, same int
	rows                            []string
}

// build finds every package two or more of mods hold and words each as an OVERLAP row, in package order.
func build(mods []*module) report {
	rep := report{jars: len(mods)}
	g := newGraph(mods)
	holders := map[string][]*module{}
	for _, m := range mods {
		for pkg := range m.classes {
			holders[pkg] = append(holders[pkg], m)
		}
	}
	var pkgs []string
	for pkg, h := range holders {
		if len(h) > 1 {
			pkgs = append(pkgs, pkg)
		}
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		h := holders[pkg]
		var jars, rels []string
		unrelated := false
		for i, a := range h {
			jars = append(jars, a.jar)
			for _, b := range h[i+1:] {
				text, related := g.relation(a.name, b.name)
				unrelated = unrelated || !related
				rels = append(rels, text)
			}
		}
		same := sameClasses(h, pkg)
		rep.packages++
		if unrelated {
			rep.unrelated++
		}
		if same > 0 {
			rep.same++
		}
		rep.rows = append(rep.rows, fmt.Sprintf("OVERLAP  %s  %s  %d same class  %s", pkg, strings.Join(jars, ", "), same,
			strings.Join(rels, "; ")))
	}
	return rep
}

// sameClasses counts the class file names of package pkg that two or more of the holders carry.
func sameClasses(holders []*module, pkg string) int {
	seen := map[string]int{}
	for _, m := range holders {
		for c := range m.classes[pkg] {
			seen[c]++
		}
	}
	n := 0
	for _, k := range seen {
		if k > 1 {
			n++
		}
	}
	return n
}

func (r report) summary() string {
	return fmt.Sprintf("SUMMARY  %s  %d jars, %d overlapping packages, %d with an unrelated pair, %d with a same class",
		tool, r.jars, r.packages, r.unrelated, r.same)
}
