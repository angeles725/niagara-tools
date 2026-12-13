package spapoll

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// sessionloss.go is the session-loss row (issue #1362): a file that calls fetch( and parses a response with .json(),
// and tests neither response.redirected nor a content type (a header name or a text/html string), reads a lost session
// as a parse error. A station whose session ended answers the login HTML page with status 200, every poller fails on
// `Unexpected token '<'` and retries; the shared fetch helper must tell the two apart and stop the pollers once.
// The check reads the file alone, so a helper that tests the response in another file is judged in that file, and
// a test of the content type anywhere in the file counts (a false negative the header states).

const tailSessionLoss = " and the file tests neither response.redirected nor a content type -- a lost session" +
	" answers the login HTML page, so every poll fails on a JSON parse error and keeps retrying; throw a" +
	" session-ended error for a redirected or HTML response and stop the pollers once" +
	" (types/dashboard.md Poll loop reliability)"

// sessionRows is one WARN row, at the first fetch( call, for a file that calls fetch( and .json( and tests neither
// response.redirected nor a content type.
func sessionRows(f *javasrc.File) []lint.Finding {
	src := f.Raw
	if strings.HasSuffix(f.Path, ".html") {
		src = jssrc.HTMLScripts(src)
	}
	toks := jssrc.Tokens(src)
	call, parses := -1, false
	for k, t := range toks {
		next := func(i int, text string) bool { return k+i < len(toks) && toks[k+i].Text == text }
		prev := func(text string) bool { return k > 0 && toks[k-1].Text == text }
		switch {
		case t.Kind == jssrc.Ident && t.Text == "fetch" && next(1, "(") && (!prev(".") || k > 1 && toks[k-2].Text == "window"):
			if call < 0 {
				call = t.Line
			}
		case t.Kind == jssrc.Ident && t.Text == "json" && prev(".") && next(1, "("):
			parses = true
		case t.Kind == jssrc.Ident && (t.Text == "redirected" || t.Text == "getResponseHeader"),
			(t.Kind == jssrc.String || t.Kind == jssrc.Template) && namesContentType(t.Text):
			return nil
		}
	}
	if call < 0 || !parses {
		return nil
	}
	return []lint.Finding{{Line: call + 1, Msg: "fetch( parses a response with .json()" + tailSessionLoss}}
}

// namesContentType: a string that names a Content-Type header or the text/html type.
func namesContentType(s string) bool {
	s = strings.ToLower(s)
	return strings.Contains(s, "content-type") || strings.Contains(s, "text/html")
}
