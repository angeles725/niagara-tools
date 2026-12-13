package machinedefaultpath

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// script is the const/let/var initializers and object-literal property defaults of an rc JavaScript file.
func script(f *javasrc.File) []lint.Finding {
	var r perLine
	toks := jssrc.Tokens(f.Raw)
	text := func(k int, s string) bool { return k >= 0 && toks[k].Kind == jssrc.Punct && toks[k].Text == s }
	for k := 3; k < len(toks); k++ {
		t := toks[k]
		if t.Kind != jssrc.String && (t.Kind != jssrc.Template || strings.Contains(t.Text, "${")) {
			continue
		}
		switch name, kw := toks[k-2], toks[k-3]; {
		case text(k-1, "=") && name.Kind == jssrc.Ident && kw.Kind == jssrc.Ident &&
			(kw.Text == "const" || kw.Text == "let" || kw.Text == "var"):
			r.add(t.Line, path(unescape(t.Text)), "a const/let/var initializer")
		case text(k-1, ":") && (name.Kind == jssrc.Ident || name.Kind == jssrc.String) && (text(k-3, "{") || text(k-3, ",")):
			r.add(t.Line, path(unescape(t.Text)), "an object-literal property default")
		}
	}
	return r.out
}
