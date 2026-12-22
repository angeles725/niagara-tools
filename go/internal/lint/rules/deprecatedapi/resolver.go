// How lint-deprecated-api names classes: the imports and declarations of one file, and which of its uses hit an entry (the scan itself
// is in scan.go).

package deprecatedapi

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// resolver knows how one file names classes: its explicit imports, its wildcard imports, its own classes and the type each
// name declares.
type resolver struct {
	l        *list
	explicit map[string]string // simple name -> fully qualified
	wild     []string          // packages imported with .*
	own      map[string]string // the file's classes -> their superclass (simple name, "" when none)
	declared map[string]string // a field, local or parameter -> its type's last name
	pkg      string
}

// classes lists the fully qualified classes that simple names in this file, restricted to ones the list has entries for.
func (r *resolver) classes(simple string) []string {
	if fq, ok := r.explicit[simple]; ok {
		return []string{fq}
	}
	var out []string
	for _, p := range append(r.wild, r.pkg) {
		if fq := p + "." + simple; p != "" && r.l.owners[fq] {
			out = append(out, fq)
		}
	}
	if len(out) > 1 {
		return nil // two wildcard imports hold the name: not resolved
	}
	return out
}

// chain is the classes a type name stands for: following the file's own classes to their superclass, then the imported one.
func (r *resolver) chain(simple string) []string {
	seen := map[string]bool{}
	for {
		sup, mine := r.own[simple]
		if !mine || seen[simple] {
			return r.classes(simple)
		}
		seen[simple] = true
		if sup == "" {
			return nil
		}
		simple = sup
	}
}

// receiver resolves a receiver name to the classes it stands for: this and super to the class holding the use, a declared
// name to its type, an upper case name to the class of that name.
func (r *resolver) receiver(name string, decls []javasrc.Decl, k int) []string {
	switch {
	case name == "this" || name == "super":
		if d := enclosing(decls, k); d >= 0 {
			return r.chain(decls[d].Class)
		}
	case r.declared[name] != "" && r.declared[name] != "<>":
		return r.chain(r.declared[name])
	case name[0] >= 'A' && name[0] <= 'Z':
		return r.chain(name)
	}
	return nil
}

// member judges a method call or a constructor at toks[open] against the entries of that name with the call's arity: the
// first one the arguments fit, else the first one they may fit, else none.
func (r *resolver) member(toks []javasrc.Token, open int, classes []string, name string) (found entry, best fit) {
	n := linescan.Args(toks, open)
	for _, c := range classes {
		for _, e := range r.l.members[c][name] {
			if (e.kind != "method" && e.kind != "constructor") || len(params(e)) != n {
				continue
			}
			if f := fits(toks, open, params(e)); f > best {
				found, best = e, f
			}
		}
	}
	return found, best
}

// field is a field or enum constant of a class named by a receiver.
func (r *resolver) field(classes []string, name string, add func(int, entry), line int) {
	for _, c := range classes {
		for _, e := range r.l.members[c][name] {
			if e.kind == "field" || e.kind == "enum-constant" {
				add(line, e)
				return
			}
		}
	}
}

// overrides: the class that holds the call at k declares a method of that name and arity itself, so the call is to it.
func overrides(toks []javasrc.Token, decls []javasrc.Decl, k int) bool {
	d := enclosing(decls, k)
	if d < 0 {
		return false
	}
	n := linescan.Args(toks, k+1)
	for _, o := range decls {
		if o.Class == decls[d].Class && o.Name == toks[k].Text && len(o.Params) == n {
			return true
		}
	}
	return false
}

// enclosing is the index of the innermost declaration whose body holds token k, -1 when none.
func enclosing(decls []javasrc.Decl, k int) int {
	best := -1
	for i, d := range decls {
		if k >= d.Body[0] && k < d.Body[1] && (best < 0 || d.Body[0] > decls[best].Body[0]) {
			best = i
		}
	}
	return best
}
