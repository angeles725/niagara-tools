package indexed

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// Scope is a .bog, .px or palette read as elements, each with the module prefixes in effect (the m="b=baja c=control"
// attributes of
// the element and of its ancestors).
type Scope struct {
	Doc      *xmlsrc.Doc
	prefixes []map[string]string
}

// Open reads path (a zipped .bog too) and resolves the prefixes of every element.
func Open(path string) (*Scope, error) {
	doc, err := xmlsrc.Open(path)
	if err != nil {
		return nil, err
	}
	s := &Scope{Doc: doc}
	for _, e := range doc.Elements() {
		m := map[string]string{}
		if e.Parent >= 0 {
			for k, v := range s.prefixes[e.Parent] {
				m[k] = v
			}
		}
		if v, ok := e.Attr("m"); ok {
			for _, part := range strings.Fields(v) {
				if k, mod, ok := strings.Cut(part, "="); ok {
					m[k] = mod
				}
			}
		}
		s.prefixes = append(s.prefixes, m)
	}
	return s, nil
}

// Spec splits a "prefix:Type" value at element i into the module its prefix names and the type. A prefix no m= declares
// is not
// resolvable (ok false: a fragment of a bog, cut from its header) unless direct is set, for a file that names the
// module itself
// (module-include.xml's <on type>, a .px media); ok is also false for a value that is not of that shape.
func (s *Scope) Spec(i int, value string, direct bool) (module, typ string, ok bool) {
	pfx, typ, found := strings.Cut(value, ":")
	if !found || pfx == "" || typ == "" || strings.ContainsAny(value, " |/") {
		return "", "", false
	}
	if m, has := s.prefixes[i][pfx]; has {
		return m, typ, true
	}
	return pfx, typ, direct
}

// Component is the nearest ancestor-or-self element of i that carries a t= type, with its resolved module and type.
func (s *Scope) Component(i int) (idx int, module, typ string, ok bool) {
	for j := i; j >= 0; j = s.Doc.Elements()[j].Parent {
		if t, has := s.Doc.Elements()[j].Attr("t"); has {
			m, ty, ok := s.Spec(j, t, false)
			return j, m, ty, ok
		}
	}
	return -1, "", "", false
}
