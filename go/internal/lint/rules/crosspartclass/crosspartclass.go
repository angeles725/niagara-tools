// Package crosspartclass is lint-cross-part-class (issue #1265): an -rt class that loads by name a class of the module's own
// -ux or -wb part. Each module part is its own jar and its own class loader and sees only its declared dependencies, and an
// rt part must not depend on ux (corpus B617, B630), so Class.forName("com.acme.mod.ux.Helper") in rt either fails at run time
// (and a catch turns that into a warning at every start) or works only on a station where both parts are loaded, and hides
// the missing dependency (niagara-research module-api-conformance-2026-11-30 §4.1 C12; the production module's own comment
// calls the cross-module call "safe"). lint-private-api-import and lint-structure read imports and layout, not names in
// strings. toolbelt/lint-cross-part-class.sh is the wrapper and its header is the user-facing contract; the guide is
// types/structure.md § A class of another part loaded by name.
//
// A lint.TreeRule over one module root: every *.java under a -rt, -ux or -wb part's src/ (srcTest/, test/ and build/ not
// entered), read as javasrc tokens. The parts of one module are those that share the directory holding them. A package of a
// ux or wb part is one a file of it declares (its package statement). A row is a call of Class.forName( or .loadClass( in
// an -rt file whose first argument is a plain string literal (a computed name, a concatenation and a call on the literal
// are not read) and whose package, the literal up to its last dot with a $Inner suffix dropped, is a package of a ux or wb
// part of the same module and no -rt file declares it. A `// cross-part-ok: <reason>` comment line directly above the
// call's line waives it; a marker with no reason, a marker further up and one that trails code do not.
//
// Limits: names that are computed, and dependency declarations (DependencyChecker), are out of scope; a class of a ux
// package that no file of the part declares is not known.
package crosspartclass

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-cross-part-class"

// Spec registers the rule: [--strict] <module-root>, WARN rows (exit 1 under --strict), left out of n4lint --all.
func Spec() lint.Spec {
	return lint.Spec{
		Tree: rule{}, Mode: lint.One, ModuleRoot: true,
		Usage:      "usage: lint-cross-part-class.sh [--strict] <module-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest", "test", "build"}},
		EmptyError: lint.EmptyRow{Msg: "no *.java under a -rt, -ux or -wb part's src/ (wrong path: pass the module root)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

// part splits a path at its part directory: the module root holding it, the part kind and the source tail.
var part = regexp.MustCompile(`^(.*/)?[^/]+-(rt|ux|wb)/src/`)

// marker is the waiver text of a comment: the word, a colon, then a reason.
var marker = regexp.MustCompile(`cross-part-ok:[ \t]+\S`)

const tail = ": an rt class cannot see its ux or wb part (each part is its own jar and class loader); move what rt needs into rt," +
	` or have the ux part register itself with the rt service, or put "// cross-part-ok: <reason>" on the line above` +
	" (types/structure.md § A class of another part loaded by name)"

// unit is one file read: its module root, part kind and tokens.
type unit struct {
	f    *javasrc.File
	mod  string
	kind string
	toks []javasrc.Token
}

// CheckTree collects the packages each part declares, then reads the by-name loads of every -rt file.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	var units []unit
	pkgs := map[string]map[string]bool{} // module root + "|" + kind -> declared packages
	for _, f := range files {
		m := part.FindStringSubmatch(f.Path)
		if m == nil {
			continue
		}
		u := unit{f: f, mod: m[1], kind: m[2], toks: javasrc.Tokens(f.Stripped())}
		units = append(units, u)
		key := u.mod + "|" + u.kind
		if pkgs[key] == nil {
			pkgs[key] = map[string]bool{}
		}
		if p := declared(u.toks); p != "" {
			pkgs[key][p] = true
		}
	}
	if len(units) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	var out []lint.Finding
	for _, u := range units {
		if u.kind != "rt" {
			continue
		}
		for _, c := range loads(u.toks) {
			other := "ux"
			switch pkg := packageOf(c.lit); {
			case pkg == "" || pkgs[u.mod+"|rt"][pkg]:
				continue
			case pkgs[u.mod+"|ux"][pkg]:
			case pkgs[u.mod+"|wb"][pkg]:
				other = "wb"
			default:
				continue
			}
			if linescan.WaivedAbove(u.f, c.line, marker, false) {
				continue
			}
			out = append(out, lint.Finding{Path: u.f.Path, Line: c.line + 1, Msg: c.fn + `("` + c.lit + `") names a class of the -` + other + " part of this module" + tail})
		}
	}
	return out, nil
}

// declared is the package of a file: the dotted name of its package statement, "" when it has none.
func declared(toks []javasrc.Token) string {
	var b strings.Builder
	for k := 0; k+1 < len(toks) && toks[0].Text == "package"; k++ {
		if toks[k+1].Text == ";" {
			break
		}
		b.WriteString(toks[k+1].Text)
	}
	return b.String()
}

// packageOf is the package of a class name: up to its last dot, a $Inner suffix dropped first; "" for a name with no dot.
func packageOf(name string) string {
	name, _, _ = strings.Cut(name, "$")
	if i := strings.LastIndex(name, "."); i > 0 {
		return name[:i]
	}
	return ""
}

// call is a by-name load: the function, its literal (no quotes) and its 0-based line.
type call struct {
	fn, lit string
	line    int
}

// loads lists each Class.forName("<literal>"...) and <receiver>.loadClass("<literal>"...) call: the literal alone is the first
// argument (the token after it is a comma or the closing parenthesis) and holds no escape.
func loads(toks []javasrc.Token) []call {
	var out []call
	for k := 2; k+3 < len(toks); k++ {
		t := toks[k]
		isLoad := t.Text == "forName" && toks[k-2].Text == "Class" || t.Text == "loadClass"
		lit := toks[k+2]
		if t.Kind != javasrc.TokIdent || !isLoad || toks[k-1].Text != "." || toks[k+1].Text != "(" ||
			lit.Kind != javasrc.TokLiteral || !strings.HasPrefix(lit.Text, `"`) || strings.HasPrefix(lit.Text, `"""`) ||
			strings.Contains(lit.Text, `\`) || toks[k+3].Text != "," && toks[k+3].Text != ")" {
			continue
		}
		out = append(out, call{t.Text, strings.Trim(lit.Text, `"`), t.Line})
	}
	return out
}
