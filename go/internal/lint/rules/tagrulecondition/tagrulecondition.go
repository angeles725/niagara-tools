// Package tagrulecondition is lint-tag-rule-condition (issue #1325, corpus B1488 §1488.2 and §1488.3): a tag rule a module ships that
// implies nothing, or that is expensive for every component of the station. The condition property of BTagRule defaults to BNever, so
// a rule saved without one implies nothing (BTagRule.java:51); BHasAncestor walks the entity and every ancestor with no visited set
// (BHasAncestor.java:30-52); BScopedTagRule tests its scope first (BScopedTagRule.java:49-51); an or of tag tests evaluates every
// term for a component that matches none (OrExpression.java:37-39). No timing was taken (gap B1488-G1), so the rows are advisory.
// toolbelt/lint-tag-rule-condition.sh is the wrapper and its header is the user-facing contract; the guide is types/logic.md § Ship a
// tag dictionary.
//
// A per-file rule over *.java, *.xml and *.palette (srcTest/ and a part's own test/ and build/ not entered). Java is read as javasrc
// tokens: no-condition is a `new BTagRule(` in a file with no setCondition identifier and no "condition" literal; unscoped-walk is a
// `new BHasAncestor(` or `new BHasRelation(` in a file that creates a BTagRule and no BScopedTagRule. A palette or XML file that
// mentions TagRule is parsed (xmlsrc; a malformed one is exit 3): no-condition is an element whose t type ends in TagRule with no
// child p n="condition"; unscoped-walk is a HasAncestor or HasRelation element under an element of type TagRule (not ScopedTagRule);
// or-terms is an Or element with more than --max-or (default 6) children that have a type. A `tag-rule-ok: <reason>` comment line
// directly above waives a row (// in Java, <!-- --> in XML); a bare marker, a trailing one and one further up do not.
//
// Limits: one file, no data flow: a rule built through a helper, a condition set in another class and an Or of Java expressions are
// not read; a template (.ntpl) is not opened.
package tagrulecondition

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-tag-rule-condition"

const maxOrFlag = "--max-or"

// Spec registers the rule: [--strict] [--max-or <n>] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{maxOr: 6},
		Mode:       lint.One,
		Usage:      "usage: lint-tag-rule-condition.sh [--strict] [--max-or <n>] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java", "*.xml", "*.palette"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java, *.xml or *.palette to scan (K20: wrong path or empty scaffold)"},
		IntFlags:   []lint.IntFlag{{Name: maxOrFlag, Default: 6}},
		Configure:  func(v map[string]int) lint.Rule { return rule{maxOr: v[maxOrFlag]} },
	}
}

type rule struct{ maxOr int }

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`tag-rule-ok:[ \t]+\S`)

const (
	waive        = "or put \"tag-rule-ok: <reason>\" in a comment on the line above (types/logic.md § Ship a tag dictionary)"
	noCond       = "the condition property defaults to BNever, so the rule implies nothing (BTagRule.java:51); set one, for example an IsType test"
	walkAncestor = "is tested for every component of the station and BHasAncestor walks the entity and every ancestor with no visited set " +
		"(BHasAncestor.java:30-52): use a scoped rule, which tests its scope first (BScopedTagRule.java:49-51)"
	walkRelation = "is tested for every component of the station: use a scoped rule, which tests its scope first (BScopedTagRule.java:49-51)"
)

// walkText is the reason a walking condition is costly, by its class name.
func walkText(name string) string {
	if strings.HasSuffix(name, "Ancestor") {
		return walkAncestor
	}
	return walkRelation
}

// Check reads a Java file as tokens and a palette or XML file as a document.
func (r rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if strings.HasSuffix(f.Path, ".java") {
		return javaRows(f), nil
	}
	return r.xmlRows(f)
}

func javaRows(f *javasrc.File) []lint.Finding {
	toks := javasrc.Tokens(f.Stripped())
	var news, walks []int // token indexes of `new BTagRule(` and of a walking condition
	hasCond, scoped := false, false
	for k, t := range toks {
		switch {
		case t.Text == "setCondition", t.Kind == javasrc.TokLiteral && t.Text == `"condition"`:
			hasCond = true
		case k > 0 && toks[k-1].Text == "new" && k+1 < len(toks) && toks[k+1].Text == "(":
			switch t.Text {
			case "BTagRule":
				news = append(news, k)
			case "BScopedTagRule":
				scoped = true
			case "BHasAncestor", "HasAncestor", "BHasRelation", "HasRelation":
				walks = append(walks, k)
			}
		}
	}
	var out []lint.Finding
	add := func(k int, msg string) {
		if !linescan.WaivedAbove(f, toks[k].Line, marker, false) {
			out = append(out, lint.Finding{Line: toks[k].Line + 1, Msg: msg})
		}
	}
	if !hasCond {
		for _, k := range news {
			add(k, "no-condition: new BTagRule() with no setCondition( or \"condition\" in the file: "+noCond+"; "+waive)
		}
	}
	if len(news) > 0 && !scoped {
		for _, k := range walks {
			add(k, "unscoped-walk: new "+toks[k].Text+"( in a rule that is not scoped "+walkText(toks[k].Text)+"; "+waive)
		}
	}
	return out
}
