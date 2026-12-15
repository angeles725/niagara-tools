package typespec

import (
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
)

// xml reads a .bog, .px, palette or module-include.xml: the t= and media= attributes of every element and the type=
// of an <on>. Each is a type context. A document that is not well-formed is an error (exit 3), never a pass.
func (r rule) xml(f *javasrc.File) ([]lint.Finding, error) {
	sc, err := indexed.Open(f.Path)
	if err != nil {
		return nil, err
	}
	out := lint.XMLWarnings(sc.Doc)
	named := filepath.Ext(f.Path) == ".px" // a .px names the module itself, as module-include.xml does
	for i, e := range sc.Doc.Elements() {
		for _, name := range []string{"t", "media", "type"} {
			v, ok := e.Attr(name)
			if !ok || name == "type" && e.Name != "on" {
				continue
			}
			if mod, typ, ok := sc.Spec(i, v, named || e.Name == "on"); ok {
				out = append(out, r.judgeAll(f.Path, mod, typ, true, e.Line)...)
			}
		}
	}
	return append(out, r.lexXML(sc.Doc)...), nil
}
