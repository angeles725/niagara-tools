// The deprecated lists of lint-deprecated-api: one data/deprecated-api/<version>.tsv per registered Niagara version, written by
// toolbelt/gen-deprecated-api.sh from the bajadoc copies (kind, member, replacement text; # lines are comments).

package deprecatedapi

import (
	"errors"
	"os"
	"sort"
	"strings"
)

// entry is one deprecated API: its kind, the member as the page writes it and the replacement text.
type entry struct{ kind, member, note string }

// list is one version's entries, indexed for the scan.
type list struct {
	version string
	n       int
	types   map[string]entry              // fully qualified deprecated class or interface -> entry
	owners  map[string]bool               // every fully qualified class that holds an entry (a deprecated type or a member's class)
	members map[string]map[string][]entry // class -> member name -> entries (methods, constructors under "<init>", fields)
	byKey   map[string]bool               // kind + member, to tell what the next version adds
}

// versions are the versions with a list in dir, in name order.
func versions(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".tsv") && !strings.HasPrefix(n, ".") {
			out = append(out, strings.TrimSuffix(n, ".tsv"))
		}
	}
	sort.Strings(out)
	return out
}

// resolve is the registered version v names: v itself, or the only registered version that starts with v + "." (4.14).
func resolve(dir, v string) (string, error) {
	have := versions(dir)
	var match []string
	for _, h := range have {
		if h == v || strings.HasPrefix(h, v+".") {
			match = append(match, h)
		}
	}
	for _, m := range match {
		if m == v {
			return m, nil
		}
	}
	if len(match) == 1 {
		return match[0], nil
	}
	return "", errors.New("lint-deprecated-api: no deprecated list for Niagara " + v + " (lists: " + strings.Join(have, ", ") + ")\n")
}

// load reads the list of version v from dir.
func load(dir, v string) (*list, error) {
	data, err := os.ReadFile(dir + "/" + v + ".tsv")
	if err != nil {
		return nil, errors.New("lint-deprecated-api: cannot read the deprecated list of Niagara " + v + ": " + err.Error() + "\n")
	}
	l := &list{version: v, types: map[string]entry{}, owners: map[string]bool{}, members: map[string]map[string][]entry{}, byKey: map[string]bool{}}
	for _, ln := range strings.Split(string(data), "\n") {
		f := strings.SplitN(ln, "\t", 3)
		if ln == "" || ln[0] == '#' || len(f) < 2 {
			continue
		}
		e := entry{kind: f[0], member: f[1]}
		if len(f) == 3 {
			e.note = f[2]
		}
		l.n++
		l.byKey[e.kind+"\t"+e.member] = true
		switch e.kind {
		case "class", "interface":
			l.types[e.member], l.owners[e.member] = e, true
		default:
			class, name := split(e)
			l.owners[class] = true
			if l.members[class] == nil {
				l.members[class] = map[string][]entry{}
			}
			l.members[class][name] = append(l.members[class][name], e)
		}
	}
	return l, nil
}

// split is the class of a member entry and the name it is called by: a constructor "a.b.C(P)" is class a.b.C, name "<init>"; a
// method "a.b.C.m(P)" is a.b.C and "m"; a field or enum constant "a.b.C.F" is a.b.C and "F".
func split(e entry) (class, name string) {
	head := e.member
	if i := strings.IndexByte(head, '('); i >= 0 {
		head = head[:i]
	}
	if e.kind == "constructor" {
		return head, "<init>"
	}
	i := strings.LastIndexByte(head, '.')
	return head[:i], head[i+1:]
}

// params are the parameter types a method or constructor entry declares (generic arguments are not separators).
func params(e entry) []string {
	i := strings.IndexByte(e.member, '(')
	if i < 0 {
		return nil
	}
	list := strings.TrimSuffix(e.member[i+1:], ")")
	if strings.TrimSpace(list) == "" {
		return nil
	}
	var out []string
	from, depth := 0, 0
	for j, c := range list {
		switch c {
		case '<':
			depth++
		case '>':
			depth--
		case ',':
			if depth == 0 {
				out, from = append(out, strings.TrimSpace(list[from:j])), j+1
			}
		}
	}
	return append(out, strings.TrimSpace(list[from:]))
}
