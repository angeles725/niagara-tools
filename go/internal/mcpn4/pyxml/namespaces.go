// Building an element and applying its namespaces (see tags.go).

package pyxml

import (
	"strings"
)

// openElement checks the attributes of a complete start tag, builds the element and opens it.
func (p *xparser) openElement(s int, qname string, raws []rawAttr, empty bool) error {
	el := &Element{Tag: qname}
	seen := make(map[string]bool, len(raws))
	for _, a := range raws {
		if seen[a.name] {
			return p.fail(a.pos, errDupAttr)
		}
		seen[a.name] = true
		v, err := p.attrValue(s, a)
		if err != nil {
			return err
		}
		el.Attrs = append(el.Attrs, Attr{a.name, v})
	}
	var scope map[string]string
	if len(p.stack) > 0 {
		scope = p.stack[len(p.stack)-1].ns
	}
	scope, err := p.namespaces(s, el, scope)
	if err != nil {
		return err
	}
	if len(p.stack) == 0 {
		p.root = el
	} else {
		parent := p.stack[len(p.stack)-1].elem
		parent.Children = append(parent.Children, el)
	}
	if !empty {
		p.stack = append(p.stack, &openElem{qname: qname, elem: el, ns: scope})
	}
	return nil
}

// namespaces applies the element's xmlns declarations and expands its names (ElementTree's
// "{uri}local"); it returns the scope for the element's content.
func (p *xparser) namespaces(s int, el *Element, parent map[string]string) (map[string]string, error) {
	scope, copied := parent, false
	kept := el.Attrs[:0:0]
	for _, a := range el.Attrs {
		prefix, isDecl := "", a.Name == "xmlns"
		if strings.HasPrefix(a.Name, "xmlns:") {
			prefix, isDecl = a.Name[6:], true
			if a.Value == "" {
				return nil, p.fail(s, errUndeclare)
			}
		}
		if !isDecl {
			kept = append(kept, a)
			continue
		}
		if !copied {
			scope, copied = make(map[string]string, len(parent)+1), true
			for k, v := range parent {
				scope[k] = v
			}
		}
		scope[prefix] = a.Value
	}
	seen := make(map[string]bool, len(kept))
	for i, a := range kept {
		if j := strings.IndexByte(a.Name, ':'); j >= 0 {
			uri, ok := lookupNS(scope, a.Name[:j])
			if !ok {
				return nil, p.fail(s, errUnbound)
			}
			kept[i].Name = "{" + uri + "}" + a.Name[j+1:]
		}
		if seen[kept[i].Name] {
			return nil, p.fail(s, errDupAttr)
		}
		seen[kept[i].Name] = true
	}
	el.Attrs = kept
	if j := strings.IndexByte(el.Tag, ':'); j >= 0 {
		uri, ok := lookupNS(scope, el.Tag[:j])
		if !ok {
			return nil, p.fail(s, errUnbound)
		}
		el.Tag = "{" + uri + "}" + el.Tag[j+1:]
	} else if uri := scope[""]; uri != "" {
		el.Tag = "{" + uri + "}" + el.Tag
	}
	return scope, nil
}

func lookupNS(scope map[string]string, prefix string) (string, bool) {
	if prefix == "xml" {
		return xmlNS, true
	}
	uri, ok := scope[prefix]
	return uri, ok && uri != ""
}
