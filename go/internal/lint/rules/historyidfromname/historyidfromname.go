// Package historyidfromname is lint-history-id-from-name (issue #1302, corpus B1485 §1485.4 and §1485.6): a module that builds a
// BHistoryId from a component's name at the moment it needs it. The id is the contract between stations (an import descriptor
// uses the one stored id both to ask the JACE and to name the local copy, BHistoryExt.java:685-692), and an id rebuilt from a
// name changes when the component is renamed, with nothing on the module side that knows. The kit's own cloud-connector example
// builds BHistoryId.make("/" + stationName + "/" + historyName) from names. toolbelt/lint-history-id-from-name.sh is the wrapper
// and its header is the user-facing contract; the guide is types/logic-authoring.md § History identity.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. A row is a
// BHistoryId.make( call whose argument list holds a concatenation (a + outside a literal) or a String.format( / .concat( call and a
// name: getName(), getDisplayName(), getSlotPath*(), or an identifier ending in name or Name, slotPath or path. The class stores
// the id when the file declares a BHistoryId property: a newProperty( with BHistoryId among its arguments, an annotation with
// type = "BHistoryId", or a BHistoryId get<...>( getter; then no row. A `// history-id-name-ok: <reason>` comment line directly
// above the line waives a row; a marker with no reason, a trailing one and one further up do not. One row per call, at its line.
//
// Limits: one class, no data flow: an id derived from a name by design is allowed with the waiver; a name that reaches the call
// through a helper, and a store in another class, are not seen.
package historyidfromname

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-history-id-from-name"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-history-id-from-name.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	marker   = regexp.MustCompile(`history-id-name-ok:[ \t]+\S`)
	nameLike = regexp.MustCompile(`^(getName|getDisplayName|getSlotPath\w*|slotPath|path)$|[a-z0-9]Name$|^name$`)
)

const tail = "an id built from a name changes with the name, and the id is the contract between stations (imports and exports key on it): " +
	"store the id in a BHistoryId property, or put \"// history-id-name-ok: <reason>\" on the line above " +
	"(types/logic-authoring.md § History identity)"

// Check reports each BHistoryId.make( built from a name in a class that stores no BHistoryId property.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	stores := storesId(toks)
	for k := 0; k+3 < len(toks) && !stores; k++ {
		if toks[k].Text != "BHistoryId" || toks[k+1].Text != "." || toks[k+2].Text != "make" || toks[k+3].Text != "(" {
			continue
		}
		args := toks[k+4 : linescan.CloseParen(toks, k+3)]
		if !builtFromName(args) || linescan.WaivedAbove(f, toks[k].Line, marker, false) {
			continue
		}
		out = append(out, lint.Finding{Line: toks[k].Line + 1, Msg: "id-from-name: BHistoryId.make(" + linescan.Render(args) + ") builds the history id from a name; " + tail})
	}
	return out, nil
}

// builtFromName: the argument list concatenates (or formats) and holds a name.
func builtFromName(args []javasrc.Token) bool {
	joined, named := false, false
	for k, t := range args {
		switch {
		case t.Text == "+", t.Text == "format" && k > 0 && args[k-1].Text == ".", t.Text == "concat":
			joined = true
		case t.Kind == javasrc.TokIdent && nameLike.MatchString(t.Text):
			named = true
		}
	}
	return joined && named
}

// storesId: the file declares a BHistoryId property: newProperty( with BHistoryId in its arguments, an annotation with
// type = "BHistoryId", or a BHistoryId get<...>( getter.
func storesId(toks []javasrc.Token) bool {
	for k, t := range toks {
		switch {
		case t.Kind == javasrc.TokLiteral && strings.Trim(t.Text, `"`) == "BHistoryId":
			return true
		case t.Text == "newProperty" && k+1 < len(toks) && toks[k+1].Text == "(":
			for _, a := range toks[k+2 : linescan.CloseParen(toks, k+1)] {
				if a.Text == "BHistoryId" {
					return true
				}
			}
		case t.Text == "BHistoryId" && k+2 < len(toks) && strings.HasPrefix(toks[k+1].Text, "get") && toks[k+2].Text == "(":
			return true
		}
	}
	return false
}
