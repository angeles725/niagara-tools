// Package historyliteralname is lint-history-literal-name (issue #1302, corpus B1485 §1485.4): a history extension whose historyName
// is a literal, set by module code, a palette or a bog, resolves the same id for every copy. A copy arrives disabled; enabling a
// second extension whose literal resolves to an id that exists throws "Duplicate history id: <id>", the extension faults and writes
// nothing, with no error at build time or at the copy (BHistoryExt.java:122, :603-613, :721-723). A template upgrade restores a
// literal as a literal (build-types/distribution.md:387). The guides said "keep historyName a script" and no lint checked it.
// toolbelt/lint-history-literal-name.sh is the wrapper and its header is the user-facing contract; the guide is
// types/logic-authoring.md § History identity.
//
// A per-file rule over *.java, *.xml, *.bog and *.palette (srcTest/ and a part's own test/ and build/ not entered). In Java, read as
// javasrc tokens: setHistoryName(BFormat.make("<text>")) with <text> a literal holding no %. In the other files, read by line with
// <!-- --> comments cut out: a <p ...> element whose name (name= or the bog's n=) attribute is historyName and whose v attribute is not empty and holds no
// %. A `history-name-ok: <reason>` comment line directly above the line waives a row (// in Java, <!-- --> in XML); a marker with
// no reason, one that trails code and one further up do not. One row per setter call or element, at its line.
//
// Limits: a pattern built at run time, a literal set through a variable and an element split over several lines are not read; a
// template (.ntpl) and a station bog that is a zip are not opened; what a palette's consumer does with the extension is not checked.
package historyliteralname

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-history-literal-name"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-history-literal-name.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java", "*.xml", "*.bog", "*.palette"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java, *.xml, *.bog or *.palette to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	marker    = regexp.MustCompile(`history-name-ok:[ \t]+\S`)
	xmlMarker = regexp.MustCompile(`^<!--.*history-name-ok:[ \t]+[^ \t>-].*-->$`)
	comment   = regexp.MustCompile(`<!--.*?-->`)
	element   = regexp.MustCompile(`<p\s[^>]*>`)
	nameAttr  = regexp.MustCompile(`\b(?:name|n)=["']historyName["']`)
	valueAttr = regexp.MustCompile(`\bv=(?:"([^"]*)"|'([^']*)')`)
)

const tail = "a literal historyName makes every copy collide: the second copy is enabled, faults \"Duplicate history id\" and records " +
	"nothing; use %parent.name% or a name built from tokens, or put \"history-name-ok: <reason>\" in a comment on the line above " +
	"(types/logic-authoring.md § History identity)"

// Check reports each literal historyName of a Java file, or of an XML, bog or palette file.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if strings.HasSuffix(f.Path, ".java") {
		return javaRows(f), nil
	}
	return xmlRows(f), nil
}

// javaRows: setHistoryName(BFormat.make("<text>")) with no % in the text.
func javaRows(f *javasrc.File) []lint.Finding {
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	for k := 0; k+7 < len(toks); k++ {
		if toks[k].Text != "setHistoryName" || toks[k+1].Text != "(" || toks[k+2].Text != "BFormat" || toks[k+3].Text != "." ||
			toks[k+4].Text != "make" || toks[k+5].Text != "(" || toks[k+6].Kind != javasrc.TokLiteral || toks[k+7].Text != ")" {
			continue
		}
		text := strings.Trim(toks[k+6].Text, `"`)
		if strings.ContainsRune(text, '%') || linescan.WaivedAbove(f, toks[k].Line, marker, false) {
			continue
		}
		out = append(out, lint.Finding{Line: toks[k].Line + 1, Msg: "literal-name: setHistoryName(BFormat.make(" + toks[k+6].Text + ")) sets the literal historyName \"" + text + "\"; " + tail})
	}
	return out
}

// xmlRows: a <p> element named historyName with a non-empty v and no % in it.
func xmlRows(f *javasrc.File) []lint.Finding {
	var out []lint.Finding
	for i, raw := range f.Raw {
		for _, el := range element.FindAllString(comment.ReplaceAllString(raw, ""), -1) {
			v := valueAttr.FindStringSubmatch(el)
			if v == nil || !nameAttr.MatchString(el) {
				continue
			}
			text := v[1] + v[2]
			if text == "" || strings.ContainsRune(text, '%') || i > 0 && xmlMarker.MatchString(strings.TrimSpace(f.Raw[i-1])) {
				continue
			}
			out = append(out, lint.Finding{Line: i + 1, Msg: "literal-name: <p name=\"historyName\"> holds the literal \"" + text + "\"; " + tail})
		}
	}
	return out
}
