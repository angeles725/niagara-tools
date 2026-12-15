package slotname

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// xml reads a .bog or palette: under the nearest element with a t= type, a <p n> with no t= and no h= is a frozen
// property (a dynamic slot is saved with its type) and an <a n> an action. A document that is not well-formed is an
// error (exit 3).
func (r rule) xml(f *javasrc.File) ([]lint.Finding, error) {
	sc, err := indexed.Open(f.Path)
	if err != nil {
		return nil, err
	}
	out := lint.XMLWarnings(sc.Doc)
	for _, e := range sc.Doc.Elements() {
		slot, _ := e.Attr("n")
		_, hasT := e.Attr("t")
		_, hasH := e.Attr("h")
		if slot == "" || e.Parent < 0 || e.Name != "p" && e.Name != "a" || e.Name == "p" && (hasT || hasH) {
			continue
		}
		_, mod, typ, ok := sc.Component(e.Parent)
		if !ok {
			continue
		}
		class, ok := r.x.Class(mod + ":" + typ)
		if !ok {
			continue
		}
		if fd, bad := r.saved(mod+":"+typ, class, e.Name, slot, e.Line); bad {
			out = append(out, fd)
		}
	}
	return out, nil
}

// saved judges one saved slot of spec (class): a <p> must be a property, an <a> an action.
func (r rule) saved(spec, class, element, slot string, line int) (lint.Finding, bool) {
	want, saved := typeindex.Property, "<p>"
	if element == "a" {
		want, saved = typeindex.Action, "<a>"
	}
	s, from, res := r.x.Slot(class, slot)
	head := `slot "` + slot + `" on ` + spec + ": "
	switch {
	case res == typeindex.Unknown || res == typeindex.Missing && element == "a":
		return lint.Finding{}, false
	case res == typeindex.Missing:
		msg := head + "not a slot of " + class + " or its supertypes in the " + r.x.Version +
			" index (a dynamic slot is saved with a t= attribute)"
		return lint.Finding{Line: line, Severity: lint.Warn, Msg: msg + guide}, true
	case s.Kind == want:
		return lint.Finding{}, false
	}
	msg := head + "is " + article(s.Kind) + " of " + from + ", not " + article(want) + " (saved as " + saved + ")"
	return lint.Finding{Line: line, Severity: lint.Fail, Msg: msg + guide}, true
}
