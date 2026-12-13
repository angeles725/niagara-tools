package tagrulecondition

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// local is the type name after the last colon of a t attribute ("td:TagRule" is "TagRule").
func local(e xmlsrc.Element) string {
	t, _ := e.Attr("t")
	return t[strings.LastIndex(t, ":")+1:]
}

// tag writes an element as a row names it: <p n="name" t="type">.
func tag(e xmlsrc.Element) string {
	n, _ := e.Attr("n")
	t, _ := e.Attr("t")
	return `<p n="` + n + `" t="` + t + `">`
}

var xmlMarker = regexp.MustCompile(`^<!--.*tag-rule-ok:[ \t]+[^ \t>-].*-->$`)

// waivedXML: the line above the 1-based line is a <!-- --> comment line with a tag-rule-ok marker and a reason.
func waivedXML(f *javasrc.File, line int) bool {
	if line < 2 {
		return false
	}
	return xmlMarker.MatchString(strings.TrimSpace(f.Raw[line-2]))
}

// xmlRows parses a file that mentions TagRule and reports its no-condition, unscoped-walk and or-terms rows.
func (r rule) xmlRows(f *javasrc.File) ([]lint.Finding, error) {
	text := strings.Join(f.Raw, "\n")
	if !strings.Contains(text, "TagRule") {
		return nil, nil
	}
	doc, err := xmlsrc.Parse(f.Path, []byte(text))
	if err != nil {
		return nil, err
	}
	var out []lint.Finding
	add := func(e xmlsrc.Element, msg string) {
		if !waivedXML(f, e.Line) {
			out = append(out, lint.Finding{Line: e.Line, Msg: msg})
		}
	}
	elems := doc.Elements()
	for i, e := range elems {
		if e.Name != "p" {
			continue
		}
		switch kind := local(e); kind {
		case "TagRule", "ScopedTagRule":
			if doc.SlotValue(i, "condition") == "" && !hasChild(doc, i, "condition") {
				add(e, "no-condition: "+tag(e)+" has no condition child: "+noCond+"; "+waive)
			}
		case "HasAncestor", "HasRelation":
			if inUnscoped(elems, i) {
				add(e, "unscoped-walk: "+tag(e)+" in a rule that is not scoped "+walkText(kind)+"; "+waive)
			}
		case "Or":
			if n := terms(doc, i); n > r.maxOr {
				add(e, fmt.Sprintf("or-terms: %s has %d terms, more than the limit of %d (%s <n>): an Or of tag tests evaluates every term for a "+
					"component that matches none (OrExpression.java:37-39); narrow it with a scoped rule or split it; %s", tag(e), n, r.maxOr, maxOrFlag, waive))
			}
		}
	}
	return out, nil
}

func hasChild(doc *xmlsrc.Doc, i int, name string) bool {
	for _, c := range doc.Children(i) {
		if n, _ := doc.Elements()[c].Attr("n"); n == name {
			return true
		}
	}
	return false
}

// terms is the number of children of element i that carry a type.
func terms(doc *xmlsrc.Doc, i int) int {
	n := 0
	for _, c := range doc.Children(i) {
		if _, ok := doc.Elements()[c].Attr("t"); ok {
			n++
		}
	}
	return n
}

// inUnscoped: the nearest rule above element i (TagRule or ScopedTagRule) is a plain TagRule.
func inUnscoped(elems []xmlsrc.Element, i int) bool {
	for p := elems[i].Parent; p >= 0; p = elems[p].Parent {
		if elems[p].Name != "p" {
			continue
		}
		switch local(elems[p]) {
		case "TagRule":
			return true
		case "ScopedTagRule":
			return false
		}
	}
	return false
}
