package schemarisk

import (
	"fmt"
	"slices"
	"strings"
)

// classSet is one side: its classes by qualified name.
type classSet struct {
	classes map[string]*javaClass
	twice   error // the first class that two files declare
}

func (s *classSet) add(c *javaClass) {
	if o := s.classes[c.fqn]; o != nil && s.twice == nil {
		s.twice = fmt.Errorf("class %s is declared twice: %s and %s", c.fqn, o.file, c.file)
	}
	s.classes[c.fqn] = c
}

// base is the superclass of c inside the snapshot, nil when c extends none or one that is not there: a member
// type of an enclosing class, else the one an import names, else one of the own package, of a wildcard import or
// written qualified.
func (s *classSet) base(c *javaClass) *javaClass {
	if c.super == "" {
		return nil
	}
	enclosing := func(name string) string { return name[:max(strings.LastIndexByte(name, '.'), 0)] }
	for scope := enclosing(c.fqn); len(scope) > len(c.pkg); scope = enclosing(scope) { // never c itself
		if b := s.classes[scope+"."+c.super]; b != nil {
			return b
		}
	}
	head, rest, qualified := strings.Cut(c.super, ".")
	if qualified {
		rest = "." + rest
	}
	for _, im := range c.imports {
		if strings.HasSuffix("."+im, "."+head) {
			return s.classes[im+rest]
		}
	}
	if b := s.classes[join(c.pkg, c.super)]; b != nil {
		return b
	}
	for _, im := range c.imports {
		if pkg, ok := strings.CutSuffix(im, ".*"); ok && s.classes[pkg+"."+c.super] != nil {
			return s.classes[pkg+"."+c.super]
		}
	}
	return s.classes[c.super]
}

// inherited is the slots of the class named fqn and of its superclasses inside the snapshot, the base's first.
func (s *classSet) inherited(fqn string) []Slot {
	var out []Slot
	seen := map[*javaClass]bool{}
	for c := s.classes[fqn]; c != nil && !seen[c]; c = s.base(c) {
		seen[c] = true
		out = append(slices.Clone(c.slots), out...)
	}
	return out
}
