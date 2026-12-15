package stubgen

// Access flags of class files (JVMS 4.1, 4.5, 4.6).
const (
	accPublic     = 0x0001
	accPrivate    = 0x0002
	accProtected  = 0x0004
	accStatic     = 0x0008
	accFinal      = 0x0010
	accBridge     = 0x0040
	accVarargs    = 0x0080
	accInterface  = 0x0200
	accAbstract   = 0x0400
	accSynthetic  = 0x1000
	accAnnotation = 0x2000
	accEnum       = 0x4000
)

// Member is a field or a method; only what a signature needs is kept, never code.
type Member struct {
	Access  int
	Name    string
	Desc    string
	Sig     string   // the generic Signature attribute, "" when absent
	Const   string   // a field's ConstantValue as a Java literal, "" when absent
	Throws  []string // internal names from the Exceptions attribute
	Annots  []Annotation
	Default *Value // an annotation element's default
}

// InnerEntry is one InnerClasses row: Outer is "" for a local or anonymous class, Name "" for an anonymous one.
type InnerEntry struct {
	Inner, Outer, Name string
	Access             int
}

// Class is one parsed class file.
type Class struct {
	Name, Super string // internal names ("a/b/C$D")
	Access      int
	Ifaces      []string
	Sig         string
	Fields      []Member
	Methods     []Member
	Annots      []Annotation
	Inner       []InnerEntry
}

// Parse reads a class file. Method bodies, debug tables and every attribute a signature does not need are skipped.
func Parse(data []byte) (*Class, error) {
	r := &reader{b: data}
	if r.u4() != 0xCAFEBABE {
		return nil, errBadMagic
	}
	r.take(4) // minor, major
	p := readPool(r)
	c := &Class{Access: r.u2()}
	c.Name, c.Super = p.className(r.u2()), p.className(r.u2())
	for n := r.u2(); n > 0 && r.err == nil; n-- {
		c.Ifaces = append(c.Ifaces, p.className(r.u2()))
	}
	c.Fields = readMembers(r, p, true)
	c.Methods = readMembers(r, p, false)
	forAttrs(r, p, func(name string, a *reader) {
		switch name {
		case "Signature":
			c.Sig = p.str(a.u2())
		case "RuntimeVisibleAnnotations":
			c.Annots = readAnnots(a, p)
		case "InnerClasses":
			for n := a.u2(); n > 0 && a.err == nil; n-- {
				e := InnerEntry{Inner: p.className(a.u2()), Outer: p.className(a.u2())}
				e.Name, e.Access = p.str(a.u2()), a.u2()
				c.Inner = append(c.Inner, e)
			}
		}
	})
	return c, r.err
}

func readMembers(r *reader, p pool, field bool) []Member {
	var out []Member
	for n := r.u2(); n > 0 && r.err == nil; n-- {
		m := Member{Access: r.u2()}
		m.Name, m.Desc = p.str(r.u2()), p.str(r.u2())
		forAttrs(r, p, func(name string, a *reader) {
			switch name {
			case "Signature":
				m.Sig = p.str(a.u2())
			case "ConstantValue":
				if field {
					m.Const = constLit(p, a.u2(), m.Desc)
				}
			case "Exceptions":
				for k := a.u2(); k > 0 && a.err == nil; k-- {
					m.Throws = append(m.Throws, p.className(a.u2()))
				}
			case "RuntimeVisibleAnnotations":
				m.Annots = readAnnots(a, p)
			case "AnnotationDefault":
				v := readValue(a, p)
				m.Default = &v
			}
		})
		out = append(out, m)
	}
	return out
}

// forAttrs reads an attribute table and hands each attribute's body to fn on a reader of its own.
func forAttrs(r *reader, p pool, fn func(name string, a *reader)) {
	for n := r.u2(); n > 0 && r.err == nil; n-- {
		name := p.str(r.u2())
		body := r.take(int(r.u4()))
		fn(name, &reader{b: body})
	}
}
