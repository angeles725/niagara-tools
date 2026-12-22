package lint

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// XMLWarnings are doc's warnings (xmlsrc.Doc.Warnings: what Niagara reads although XML 1.0 forbids it) as Warn
// findings at their line, the column in the message, so every rule that reads a .bog reports them alike.
func XMLWarnings(doc *xmlsrc.Doc) []Finding {
	var out []Finding
	for _, w := range doc.Warnings() {
		out = append(out, Finding{Severity: Warn, Line: w.Line, Msg: fmt.Sprintf("col %d: %s", w.Col, w.Msg)})
	}
	return out
}

// CheckBogs is CheckTree for a rule that reads one .bog at a time: each bog's XMLWarnings, then check's rows. A
// malformed or unreadable bog fails the scan (exit 3) after the other bogs' rows.
func CheckBogs(files []*javasrc.File, check func(path string, doc *xmlsrc.Doc) []Finding) ([]Finding, error) {
	var out []Finding
	var bad error
	for _, f := range files {
		doc, err := xmlsrc.Open(f.Path)
		if err != nil {
			bad = err
			continue
		}
		for _, w := range XMLWarnings(doc) {
			w.Path = f.Path
			out = append(out, w)
		}
		out = append(out, check(f.Path, doc)...)
	}
	return out, bad
}
