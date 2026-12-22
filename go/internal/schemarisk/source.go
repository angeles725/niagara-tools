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

// kinds is the slot kind that each field type and each slot annotation (the type after "Niagara") declares.
var kinds = map[string]string{"Property": "property", "Action": "action", "Topic": "topic"}

// readClasses is the classes of one source of the snapshot in dir with the slots of each, and the 1-based lines
// of the slot annotations that never close, or whose name (or a property's type) is not one string literal. A
// slot annotation that belongs to no class goes to the class the file is named after.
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
		kind, at := kinds[strings.TrimPrefix(t.Text, "Niagara")], -1
		if kind != "" && strings.HasPrefix(t.Text, "Niagara") {
			at = javasrc.AnnotationStart(toks, i)
		}
		if at < 0 {
			continue
		}
		var args []javasrc.Token
		if i+1 < len(toks) && toks[i+1].Text == "(" {
			if shut := javasrc.CloseOf(toks, i+1); shut < len(toks) {
				args = toks[i+2 : shut]
			}
		}
		s := Slot{Kind: kind, Name: literal(argument(args, "name")), Override: argument(args, "override") == "true"}
		if kind == "property" {
			s.Type = literal(argument(args, "type"))
		}
		if s.Name == "" || kind == "property" && s.Type == "" {
			unparsed = append(unparsed, toks[at].Line+1)
			continue
		}
		c := owner(at)
		c.slots = append(c.slots, s)
	}
	for i, d := range decls {
		addFields(classes[i], toks, d)
	}
	return classes, unparsed
}

// argument is the value that the annotation arguments give to param itself, not to a nested annotation; "" when
// they give none or it is more than one token.
func argument(args []javasrc.Token, param string) string {
	depth := 0
	for i, t := range args {
		switch t.Text {
		case "(", "{":
			depth++
		case ")", "}":
			depth--
		case param:
			if depth == 0 && i+2 < len(args) && args[i+1].Text == "=" && (i+3 == len(args) || args[i+3].Text == ",") {
				return args[i+2].Text
			}
		}
	}
	return ""
}

// literal is the content of the string literal v, "" when v is none.
func literal(v string) string {
	if len(v) > 1 && v[0] == '"' && v[len(v)-1] == '"' {
		return v[1 : len(v)-1]
	}
	return ""
}

// addFields adds the slots that c declares only as a static field, whatever initializes it: the type of such a
// property is not known ("").
func addFields(c *javaClass, toks []javasrc.Token, d javasrc.Class) {
	for _, f := range javasrc.Fields(toks, d.Body) {
		kind := kinds[f.Type[strings.LastIndexByte(f.Type, '.')+1:]]
		if !f.Static || kind == "" {
			continue
		}
		if !slices.ContainsFunc(c.slots, func(o Slot) bool { return o.Name == f.Name }) {
			c.slots = append(c.slots, Slot{Kind: kind, Name: f.Name})
		}
	}
}
