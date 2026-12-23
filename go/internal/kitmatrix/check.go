package kitmatrix

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// problems collects input violations; every one is reported before the run stops.
type problems []string

func (p *problems) add(format string, a ...any) { *p = append(*p, fmt.Sprintf(format, a...)) }

// file requires base/rel to exist and, when want is not empty, to contain it.
func (p *problems) file(who, base, rel, want string) {
	path := filepath.Join(base, rel)
	if _, err := os.Stat(path); err != nil {
		p.add("%s: %s: no such file", who, rel)
		return
	}
	if want == "" {
		return
	}
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), want) {
		p.add("%s: %s does not contain %q", who, rel, want)
	}
}

// checkModules compares the rows with the tree: kit is the kit root, its parent the repository.
func checkModules(d moduleData, kit string, types, templateDirs []string) problems {
	var p problems
	repo := filepath.Join(kit, "..")
	rowsOf := map[string]int{}
	used := map[string]bool{}
	for _, r := range d.Rows {
		if r.Scaffold != "" {
			rowsOf[r.Scaffold]++
			if !slices.Contains(types, r.Scaffold) {
				p.add("%s: %q is not a scaffold type", r.Type, r.Scaffold)
			}
		}
		for _, t := range r.Templates {
			p.file(r.Type, kit, t, "")
			used[t] = true
		}
		for _, g := range r.Guides {
			p.file(r.Type, kit, g, "")
		}
		for _, t := range r.Tests {
			p.file(r.Type, repo, t, "")
		}
		p.proof(r.Type, repo, r.Proof)
	}
	for _, t := range types {
		if n := rowsOf[t]; n != 1 {
			if n == 0 {
				p.add("scaffold type %q has no row", t)
			} else {
				p.add("scaffold type %q has %d rows", t, n)
			}
		}
	}
	for _, dir := range templateDirs {
		if !used["templates/"+dir] {
			p.add("templates/%s is in no row", dir)
		}
	}
	return p
}

func (p *problems) proof(who, repo string, pr proof) {
	switch {
	case pr.Level != "offline" && pr.Level != "live":
		p.add("%s: proof level %q is not offline or live", who, pr.Level)
	case pr.Level == "live" && (pr.File == "" || pr.Contains == ""):
		p.add("%s: a live proof needs file and contains", who)
	case pr.File != "":
		p.file(who, repo, pr.File, pr.Contains)
	}
}
