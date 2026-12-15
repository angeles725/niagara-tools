package stubgen

import (
	"strings"
)

type index map[string]*Class

// known reports whether a type can be named by a stub: the JDK, or a class the generator read.
func (ix index) known(internal string) bool {
	return strings.HasPrefix(internal, "java/") || ix[internal] != nil
}

type kind int

const (
	kClass kind = iota
	kInterface
	kAnnotation
	kEnum
)

func kindOf(access int) kind {
	switch {
	case access&accAnnotation != 0:
		return kAnnotation
	case access&accInterface != 0:
		return kInterface
	case access&accEnum != 0:
		return kEnum
	}
	return kClass
}

func visibility(a int) string {
	switch {
	case a&accPublic != 0:
		return "public "
	case a&accProtected != 0:
		return "protected "
	}
	return ""
}

const throwBody = "{ throw new UnsupportedOperationException(); }"

type emitter struct {
	ix index
	b  strings.Builder
}

// class writes one type: access is the flags it is declared with (the InnerClasses row for a nested one) and inner
// says it is a non-static member class, whose constructors carry the enclosing instance as a hidden first argument.
func (e *emitter) class(c *Class, access int, simple string, inner bool, ind string) {
	k := kindOf(c.Access)
	e.annots(c.Annots, ind)
	mods := visibility(access)
	if k == kClass {
		if access&accStatic != 0 {
			mods += "static "
		}
		if access&accAbstract != 0 {
			mods += "abstract "
		}
		if access&accFinal != 0 {
			mods += "final "
		}
	}
	word := map[kind]string{kClass: "class ", kInterface: "interface ", kAnnotation: "@interface ", kEnum: "enum "}[k]
	e.b.WriteString(ind + mods + word + simple + e.heritage(c, k) + " {\n")
	in := ind + "  "
	if k == kEnum {
		e.enumConstants(c, in)
	}
	e.fields(c, k, in)
	if k == kClass {
		e.ctors(c, simple, inner, in)
	}
	e.methods(c, k, in)
	e.nested(c, in)
	e.b.WriteString(ind + "}\n")
}

// heritage is the type-parameter list, the extends and the implements of the header.
func (e *emitter) heritage(c *Class, k kind) string {
	var tp, super string
	var ifaces []string
	if c.Sig != "" {
		cs := ParseClass(c.Sig)
		tp, super, ifaces = cs.TypeParams, cs.Super, cs.Ifaces
	} else {
		super = javaName(c.Super)
		for _, i := range c.Ifaces {
			ifaces = append(ifaces, javaName(i))
		}
	}
	out := tp
	switch k {
	case kClass:
		if super != "" && super != "java.lang.Object" {
			out += " extends " + super
		}
	case kInterface:
		if len(ifaces) > 0 {
			out += " extends " + strings.Join(ifaces, ", ")
		}
		return out
	case kAnnotation:
		return out
	}
	if len(ifaces) > 0 {
		out += " implements " + strings.Join(ifaces, ", ")
	}
	return out
}

func (e *emitter) enumConstants(c *Class, ind string) {
	var names []string
	for _, f := range c.Fields {
		if f.Access&accEnum != 0 {
			names = append(names, f.Name)
		}
	}
	e.b.WriteString(ind + strings.Join(names, ", ") + ";\n")
}

// nested writes the member types of c that a client can see or a signature may name (everything but private).
func (e *emitter) nested(c *Class, ind string) {
	for _, in := range c.Inner {
		n := e.ix[in.Inner]
		if in.Outer != c.Name || in.Name == "" || n == nil || in.Access&(accPrivate|accSynthetic) != 0 {
			continue
		}
		e.class(n, in.Access, in.Name, in.Access&accStatic == 0 && kindOf(n.Access) == kClass, ind)
	}
}

// topLevel reports whether c is a stand-alone type: not a member, local or anonymous class, not synthetic.
func topLevel(c *Class) bool {
	if c.Access&accSynthetic != 0 || strings.HasSuffix(c.Name, "package-info") || c.Name == "module-info" {
		return false
	}
	for _, in := range c.Inner {
		if in.Inner == c.Name {
			return false
		}
	}
	return true
}

// Source renders the stub of a top-level class: its package line and the type with its nested types.
func Source(ix index, c *Class) string {
	e := &emitter{ix: ix}
	if i := strings.LastIndex(c.Name, "/"); i >= 0 {
		e.b.WriteString("package " + strings.ReplaceAll(c.Name[:i], "/", ".") + ";\n\n")
	}
	e.class(c, c.Access, c.Name[strings.LastIndex(c.Name, "/")+1:], false, "")
	return e.b.String()
}
