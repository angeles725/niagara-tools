package stubgen

import "errors"

var errBadMagic = errors.New("not a class file")

// Annotation is a runtime-visible annotation: Type is a field descriptor ("Ljava/lang/Deprecated;").
type Annotation struct {
	Type  string
	Elems []Elem
}

// Elem is one name = value pair.
type Elem struct {
	Name string
	Val  Value
}

// Value is an annotation element value (JVMS 4.7.16.1). Tag selects the field that is set: Lit holds a rendered
// constant (B C D F I J S Z s), Type and Name an enum constant (e) or a class literal's descriptor (c).
type Value struct {
	Tag  byte
	Lit  string
	Type string
	Name string
	Anno *Annotation
	Arr  []Value
}

func readAnnots(a *reader, p pool) []Annotation {
	var out []Annotation
	for n := a.u2(); n > 0 && a.err == nil; n-- {
		out = append(out, readAnnot(a, p))
	}
	return out
}

func readAnnot(a *reader, p pool) Annotation {
	an := Annotation{Type: p.str(a.u2())}
	for n := a.u2(); n > 0 && a.err == nil; n-- {
		name := p.str(a.u2())
		an.Elems = append(an.Elems, Elem{Name: name, Val: readValue(a, p)})
	}
	return an
}

func readValue(a *reader, p pool) Value {
	v := Value{Tag: byte(a.u1())}
	switch v.Tag {
	case 'B', 'C', 'I', 'S', 'Z', 'J', 'F', 'D':
		v.Lit = constLit(p, a.u2(), string(v.Tag))
	case 's':
		v.Lit = javaString(p[a.u2()].utf)
	case 'e':
		v.Type, v.Name = p.str(a.u2()), p.str(a.u2())
	case 'c':
		v.Type = p.str(a.u2())
	case '@':
		an := readAnnot(a, p)
		v.Anno = &an
	case '[':
		for n := a.u2(); n > 0 && a.err == nil; n-- {
			v.Arr = append(v.Arr, readValue(a, p))
		}
	default:
		a.err = errors.New("unknown annotation element tag")
	}
	return v
}
