package schemarisk

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// javaClass is one class of a snapshot; fqn is its dotted name, package and enclosing classes included.
type javaClass struct {
	fqn, pkg, file string
	super          string   // the superclass as written
	imports        []string // the file's, as javasrc.Header gives them
	slots          []Slot   // those its own annotations and fields declare
	undeclared     bool     // no declaration: only annotations that belong to no class
}

func join(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

// annotated are the slot annotations; newSlot is the call that creates the slot a field of each type holds.
var (
	annotated = map[string]bool{"NiagaraProperty": true, "NiagaraAction": true, "NiagaraTopic": true}
	newSlot   = map[string]string{"Property": "newProperty", "Action": "newAction", "Topic": "newTopic"}
)

// readClasses is the classes of one source of the snapshot in dir with the slots of each, and the 1-based lines
// of the slot annotations that never close or have no name. A slot annotation that belongs to no class goes
// to the class the file is named after.
func readClasses(dir string, f *javasrc.File) (classes []*javaClass, unparsed []int) {
	toks := javasrc.Tokens(f.Stripped())
	pkg, imports := javasrc.Header(toks)
	if folder, err := filepath.Rel(dir, filepath.Dir(f.Path)); pkg == "" && err == nil && folder != "." {
		pkg = strings.ReplaceAll(filepath.ToSlash(folder), "/", ".")
	}
	var decls []javasrc.Class
	var heads []int
	for _, d := range javasrc.Classes(toks) {
		prefix, from := pkg, 0
		for i, outer := range decls {
			if outer.Body[0] <= d.At && d.At < outer.Body[1] {
				prefix, from = classes[i].fqn, outer.Body[0]
			}
		}
		depth := 0
		for _, t := range toks[from:d.At] {
			switch t.Text {
			case "{":
				depth++
			case "}":
				depth--
			}
		}
		if depth != 0 {
			continue // a local class, or one inside an anonymous class: it is never a type nor above one
		}
		decls, heads = append(decls, d), append(heads, javasrc.Head(toks, d, nil))
		classes = append(classes, &javaClass{fqn: join(prefix, d.Name), pkg: pkg, file: f.Path, super: d.Super, imports: imports})
	}
	var orphan *javaClass
	owner := func(at int) *javaClass {
		var in *javaClass
		for i, d := range decls {
			if heads[i] <= at && at < d.At {
				return classes[i]
			}
			if d.Body[0] <= at && at < d.Body[1] {
				in = classes[i]
			}
		}
		if in != nil {
			return in
		}
		if orphan == nil {
			fqn := join(pkg, strings.TrimSuffix(filepath.Base(f.Path), ".java"))
			if i := slices.IndexFunc(classes, func(c *javaClass) bool { return c.fqn == fqn }); i >= 0 {
				return classes[i]
			}
			orphan = &javaClass{fqn: fqn, pkg: pkg, file: f.Path, undeclared: true}
			classes = append(classes, orphan)
		}
		return orphan
	}
	for i, t := range toks {
		at := -1
		if annotated[t.Text] {
			at = javasrc.AnnotationStart(toks, i)
		}
		if at < 0 {
			continue
		}
		name, typ := "", ""
		if i+1 < len(toks) && toks[i+1].Text == "(" {
			if shut := javasrc.CloseOf(toks, i+1); shut < len(toks) {
				name, typ = argument(toks[i+2:shut], "name"), argument(toks[i+2:shut], "type")
			}
		}
		if name == "" {
			unparsed = append(unparsed, toks[at].Line+1)
			continue
		}
		s := Slot{"property", name, typ}
		if t.Text != "NiagaraProperty" {
			s = Slot{"action", name, "action"}
		}
		c := owner(at)
		c.slots = append(c.slots, s)
	}
	for i, d := range decls {
		addFields(classes[i], toks, d)
	}
	return classes, unparsed
}

// argument is the string that the annotation arguments give to param itself, not to a nested annotation.
func argument(args []javasrc.Token, param string) string {
	depth := 0
	for i, t := range args {
		switch t.Text {
		case "(", "{":
			depth++
		case ")", "}":
			depth--
		case param:
			if depth == 0 && i+2 < len(args) && args[i+1].Text == "=" {
				if v := args[i+2].Text; len(v) > 1 && v[0] == '"' && v[len(v)-1] == '"' {
					return v[1 : len(v)-1]
				}
			}
		}
	}
	return ""
}

// addFields adds the slots that c declares only as a static field: the type of such a property is not known ("").
func addFields(c *javaClass, toks []javasrc.Token, d javasrc.Class) {
	for _, f := range javasrc.Fields(toks, d.Body) {
		kind := f.Type[strings.LastIndexByte(f.Type, '.')+1:]
		if !f.Static || newSlot[kind] == "" {
			continue
		}
		for k := f.Init[0]; k < f.Init[1]; k++ { // every declarator of the declaration
			if toks[k].Text != newSlot[kind] || toks[k-1].Text != "=" {
				continue
			}
			s := Slot{"property", toks[k-2].Text, ""}
			if kind != "Property" {
				s = Slot{"action", s.Name, "action"}
			}
			if !slices.ContainsFunc(c.slots, func(o Slot) bool { return o.Name == s.Name }) {
				c.slots = append(c.slots, s)
			}
		}
	}
}
