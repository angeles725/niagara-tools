package stubgen

import "strings"

// annots writes the annotations of a declaration, one per line. An annotation that names a type the generator did
// not read (a third-party annotation) is left out whole: a stub that cannot resolve a name would not compile.
func (e *emitter) annots(as []Annotation, ind string) {
	for _, a := range as {
		if s, ok := e.annot(a); ok {
			e.b.WriteString(ind + s + "\n")
		}
	}
}

func descInternal(desc string) string {
	return strings.TrimSuffix(strings.TrimPrefix(desc, "L"), ";")
}

func (e *emitter) annot(a Annotation) (string, bool) {
	if !e.ix.known(descInternal(a.Type)) {
		return "", false
	}
	out := "@" + javaName(descInternal(a.Type))
	var elems []string
	for _, el := range a.Elems {
		v, ok := e.value(el.Val)
		if !ok {
			return "", false
		}
		if len(a.Elems) == 1 && el.Name == "value" {
			elems = append(elems, v)
		} else {
			elems = append(elems, el.Name+" = "+v)
		}
	}
	if len(elems) > 0 {
		out += "(" + strings.Join(elems, ", ") + ")"
	}
	return out, true
}

// value renders an element value; ok is false when it names a type that is not available.
func (e *emitter) value(v Value) (string, bool) {
	switch v.Tag {
	case 'e':
		if !e.ix.known(descInternal(v.Type)) {
			return "", false
		}
		return javaName(descInternal(v.Type)) + "." + v.Name, true
	case 'c':
		if v.Type[0] == 'L' && !e.ix.known(descInternal(v.Type)) {
			return "", false
		}
		return FieldType(v.Type) + ".class", true
	case '@':
		return e.annot(*v.Anno)
	case '[':
		var parts []string
		for _, el := range v.Arr {
			s, ok := e.value(el)
			if !ok {
				return "", false
			}
			parts = append(parts, s)
		}
		return "{" + strings.Join(parts, ", ") + "}", true
	}
	return v.Lit, true
}
