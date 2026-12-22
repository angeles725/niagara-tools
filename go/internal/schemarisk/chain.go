package schemarisk

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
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

// inherited is the slots of the class named fqn and of its superclasses inside the snapshot, the base's first,
// and the last of those classes (nil when the snapshot has no class fqn): what it extends is outside.
func (s *classSet) inherited(fqn string) (out []Slot, last *javaClass) {
	seen := map[*javaClass]bool{}
	for c := s.classes[fqn]; c != nil && !seen[c]; c = s.base(c) {
		seen[c], last = true, c
		out = append(slices.Clone(c.slots), out...)
	}
	declared := map[string]bool{} // by a class of the chain that does not override it
	for _, sl := range out {
		declared[sl.Name] = declared[sl.Name] || !sl.Override
	}
	for i := range out {
		out[i].Override = !declared[out[i].Name]
	}
	return out, last
}

// outside is the superclass of c, qualified when an import or its own spelling says so.
func (c *javaClass) outside() string {
	head, _, _ := strings.Cut(c.super, ".")
	for _, im := range c.imports {
		if strings.HasSuffix("."+im, "."+head) {
			return im + strings.TrimPrefix(c.super, head)
		}
	}
	return c.super
}

// sameOutside reports whether a and b extend the same class. A name that no import qualifies is a qualified one
// when its side imports that package by wildcard or is in it.
func sameOutside(a, b *javaClass) bool {
	short, long := a.outside(), b.outside()
	if len(short) > len(long) {
		short, long, a = long, short, b
	}
	pkg, ok := strings.CutSuffix(long, "."+short)
	return short == long || ok && (pkg == a.pkg || pkg == "java.lang" || slices.Contains(a.imports, pkg+".*"))
}

// sourceFault is why side holds no readable source of class, "" when it does. The source is the file that
// declares it, else the one named after it (its outer class, when nested).
func sourceFault(files map[string]*javasrc.File, side *classSet, class string) string {
	found := side.classes[dotted(class)]
	if found != nil && found.undeclared {
		found = nil
	}
	outer, _, _ := strings.Cut(class, "$")
	for _, f := range slices.Sorted(maps.Keys(files)) {
		named := strings.HasSuffix(f, "/"+strings.ReplaceAll(outer, ".", "/")+".java")
		if !named && (found == nil || found.file != f) {
			continue
		}
		if why := files[f].Damage(); why != "" {
			return "cannot scan " + f + ": " + why
		}
		if found == nil {
			return f + " does not declare " + class
		}
	}
	if found == nil {
		return "no source for " + class
	}
	return ""
}
