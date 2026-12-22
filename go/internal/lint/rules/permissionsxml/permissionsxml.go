// Package permissionsxml is lint-permissions-xml (G21): a module-permissions.xml the security manager does not read as
// written, and an absolute file path in -rt code that only a FILE_WRITE/FILE_READ grant would allow. The contract is
// the deferred G21 spec (build-n4-module-kit/ledger.d/2026-10-23-r8-p1-sign.md, C47); toolbelt/lint-permissions-xml.sh
// is the wrapper and its header is the user-facing contract.
//
// It is a lint.TreeRule over each module root: every module-permissions.xml and every *.java under a -rt part's src/
// (srcTest/ and a part's own test/ and build/ not entered). The XML is parsed (comments are not elements, so the kit
// template's commented-out requests are not read; ISO-8859-1 and US-ASCII are decoded). FAIL: no root element (an empty
// or comment-only file) or a root other than <permissions> (baja 4.14.0.162 NModule.java:442-452 reads only
// <permissions>), a <niagara-permission-groups> whose type is not station, workbench or all. WARN: a <req-permission>
// or <opt-permission> without <name> or <purposeKey>; a new File("/…") or Paths.get("/…") whose first argument is an
// absolute string literal in -rt code (Java read as javasrc tokens, so a comment or a string is never one).
package permissionsxml

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name n4lint accepts and every row prints in its check column.
const ID = "lint-permissions-xml"

// Spec registers the rule: [--strict] [--] <module-root>... (each root on its own), FAIL and WARN rows (exit 1 on
// any FAIL, and on a WARN under --strict), left out of n4lint --all (a module root).
func Spec() lint.Spec {
	return lint.Spec{Tree: rule{}, ManyRoots: true, ModuleRoot: true, Usage: "usage: lint-permissions-xml.sh [--strict] <module-root>...",
		Select:     lint.Selection{Names: []string{"*.java", "module-permissions.xml"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: emptyMsg}}
}

const emptyMsg = "no module-permissions.xml and no *.java under a -rt part's src/ (wrong path: pass the module root)"

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var rtPart = regexp.MustCompile(`(^|/)[^/]+-rt/src/`)

// groupTypes are the <niagara-permission-groups> types the devkit wizard and the devguide name.
var groupTypes = map[string]bool{"station": true, "workbench": true, "all": true}

// CheckTree reads every permissions file, then every -rt source.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	read := false
	for _, f := range files {
		switch {
		case lint.Basename(f.Path) == "module-permissions.xml":
			read = true
			fs, err := checkXML(f)
			out = append(out, fs...)
			if err != nil {
				return out, fmt.Errorf("cannot parse %s: %v", f.Path, err)
			}
		case strings.HasSuffix(f.Path, ".java") && rtPart.MatchString(f.Path):
			read = true
			out = append(out, absolutePaths(f)...)
		}
	}
	if !read {
		return nil, lint.ErrEmptyRoot
	}
	return out, nil
}

// absolutePaths finds new File("/…") and Paths.get("/…") whose first argument is an absolute string literal.
func absolutePaths(f *javasrc.File) []lint.Finding {
	toks := f.Tokens()
	var out []lint.Finding
	for k := 2; k < len(toks); k++ {
		lit := toks[k]
		if lit.Kind != javasrc.TokLiteral || !strings.HasPrefix(lit.Text, `"/`) || toks[k-1].Text != "(" {
			continue
		}
		callee := ""
		switch {
		case toks[k-2].Text == "File" && isNew(toks, k-2):
			callee = "new File"
		case toks[k-2].Text == "get" && k >= 4 && toks[k-3].Text == "." && toks[k-4].Text == "Paths":
			callee = "Paths.get"
		default:
			continue
		}
		rest := ")"
		if k+1 < len(toks) && toks[k+1].Text != ")" {
			rest = ", …)"
		}
		out = append(out, lint.Finding{Path: f.Path, Line: lit.Line + 1, Msg: callee + "(" + lit.Text + rest +
			" is an absolute path outside the station and user homes: the security manager refuses it without a FILE_READ or FILE_WRITE grant for it (use Sys.getStationHome())"})
	}
	return out
}

// isNew reports whether the type name at toks[i] is the class of a `new` expression, qualified or not
// (new File, new java.io.File).
func isNew(toks []javasrc.Token, i int) bool {
	for i >= 2 && toks[i-1].Text == "." && toks[i-2].Kind == javasrc.TokIdent {
		i -= 2
	}
	return i >= 1 && toks[i-1].Text == "new"
}
