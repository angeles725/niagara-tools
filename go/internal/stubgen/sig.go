package stubgen

import "strings"

// sigParser reads field descriptors and generic signatures (JVMS 4.3, 4.7.9.1) and renders them as Java source
// types. Class names are written in full, so a stub never needs an import or meets a name clash.
type sigParser struct {
	s string
	i int
}

var primitives = map[byte]string{'B': "byte", 'C': "char", 'D': "double", 'F': "float", 'I': "int",
	'J': "long", 'S': "short", 'Z': "boolean", 'V': "void"}

func (p *sigParser) more() bool { return p.i < len(p.s) }
func (p *sigParser) peek() byte {
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

// javaName turns an internal class name into a source name: slashes and nested-class dollars become dots.
func javaName(internal string) string {
	return strings.ReplaceAll(strings.ReplaceAll(internal, "/", "."), "$", ".")
}

func (p *sigParser) ident(stops string) string {
	start := p.i
	for p.more() && !strings.ContainsRune(stops, rune(p.s[p.i])) {
		p.i++
	}
	return p.s[start:p.i]
}

// typ reads one type signature.
func (p *sigParser) typ() string {
	c := p.peek()
	p.i++
	switch {
	case c == '[':
		return p.typ() + "[]"
	case c == 'T':
		name := p.ident(";")
		p.i++
		return name
	case c == 'L':
		return p.classType()
	case primitives[c] != "":
		return primitives[c]
	}
	return "Object"
}

// classType reads after the L: Outer<args>.Inner<args>;
func (p *sigParser) classType() string {
	b := javaName(p.ident("<;."))
	for p.more() {
		switch p.peek() {
		case '<':
			b += p.args()
		case '.':
			p.i++
			b += "." + p.ident("<;.")
		case ';':
			p.i++
			return b
		}
	}
	return b
}

func (p *sigParser) args() string {
	p.i++ // <
	var out []string
	for p.more() && p.peek() != '>' {
		switch p.peek() {
		case '*':
			p.i++
			out = append(out, "?")
		case '+':
			p.i++
			out = append(out, "? extends "+p.typ())
		case '-':
			p.i++
			out = append(out, "? super "+p.typ())
		default:
			out = append(out, p.typ())
		}
	}
	p.i++ // >
	return "<" + strings.Join(out, ", ") + ">"
}

// typeParams reads an optional <T:bound:bound,...> and renders it ("<T extends A & B>"), "" when absent.
func (p *sigParser) typeParams() string {
	if p.peek() != '<' {
		return ""
	}
	p.i++
	var out []string
	for p.more() && p.peek() != '>' {
		name := p.ident(":")
		var bounds []string
		for p.peek() == ':' {
			p.i++
			if p.peek() != ':' { // an empty class bound is followed by the interface bounds
				bounds = append(bounds, p.typ())
			}
		}
		if len(bounds) == 1 && bounds[0] == "java.lang.Object" {
			bounds = nil
		}
		if len(bounds) > 0 {
			name += " extends " + strings.Join(bounds, " & ")
		}
		out = append(out, name)
	}
	p.i++
	return "<" + strings.Join(out, ", ") + ">"
}

// MethodSig is a method descriptor or Signature, rendered.
type MethodSig struct {
	TypeParams string
	Params     []string
	Ret        string
	Throws     []string
}

// ParseMethod renders a method descriptor or generic signature.
func ParseMethod(sig string) MethodSig {
	p := &sigParser{s: sig}
	m := MethodSig{TypeParams: p.typeParams()}
	p.i++ // (
	for p.more() && p.peek() != ')' {
		m.Params = append(m.Params, p.typ())
	}
	p.i++
	m.Ret = p.typ()
	for p.peek() == '^' {
		p.i++
		m.Throws = append(m.Throws, p.typ())
	}
	return m
}

// ClassSig is a class's generic Signature, rendered.
type ClassSig struct {
	TypeParams string
	Super      string
	Ifaces     []string
}

// ParseClass renders a class Signature attribute.
func ParseClass(sig string) ClassSig {
	p := &sigParser{s: sig}
	c := ClassSig{TypeParams: p.typeParams(), Super: p.typ()}
	for p.more() {
		c.Ifaces = append(c.Ifaces, p.typ())
	}
	return c
}

// FieldType renders a field descriptor or generic signature.
func FieldType(sig string) string { return (&sigParser{s: sig}).typ() }
