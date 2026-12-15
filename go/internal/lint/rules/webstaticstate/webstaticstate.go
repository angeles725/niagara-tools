// Package webstaticstate is lint-web-static-state (issue #1561, corpus B1316 and B1470 §1470.4): a static field in a web
// class that every request shares. BWebServlet builds a new WebOp for each request (BWebServlet.java:190-198) but the
// servlet is one object that every thread of the web server pool calls, so a static field that is not final, or a static
// final SimpleDateFormat, java.util collection or StringBuilder, is read and written by two users at once: a race, and
// the answer to one user can carry the data of another. toolbelt/lint-web-static-state.sh is the wrapper and its header
// is the user-facing contract; the guide is types/servlet-write.md § Concurrency.
//
// A whole-tree rule over *.java (srcTest/ and a part's own test/ and build/ not entered, a -wb part not read), read as
// javasrc tokens. A web class is one that extends BWebServlet, BServletView or HttpServlet, directly or through a class of
// the same root. Rows, at the field: a static field that is not final; a static final field whose declared type is a
// non-concurrent java.util collection (or its interface), SimpleDateFormat, DateFormat, NumberFormat, DecimalFormat,
// MessageFormat, Calendar or StringBuilder/StringBuffer, unless its initializer is unmodifiable, empty, concurrent,
// copy-on-write, synchronized or an immutable factory (of, copyOf, asList, singleton). A `// web-static-ok: <reason>`
// comment line directly above the field (annotation lines read past) waives it. Limits: instance fields are not read (a
// servlet is one object, so they are shared too); the modifiers are read on the line of the field's name; a base class in
// another root is not followed.
package webstaticstate

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-web-static-state"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Tree:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-web-static-state.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	bases  = []string{"BWebServlet", "BServletView", "HttpServlet"}
	wbPart = regexp.MustCompile(`(^|/)[^/]+-wb/`)
	marker = regexp.MustCompile(`web-static-ok:[ \t]+\S`)
	final  = regexp.MustCompile(`\bfinal\b`)
)

const tail = "; keep request state in locals or the WebOp, build a formatter per call (or use an immutable one), " +
	`or put "// web-static-ok: <reason>" above the field (types/servlet-write.md § Concurrency)`

// CheckTree finds the web classes of the root, then their static fields that concurrent requests share.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	type source struct {
		f    *javasrc.File
		toks []javasrc.Token
		cs   []javasrc.Class
	}
	var srcs []source
	var all []javasrc.Class
	for _, f := range files {
		if !wbPart.MatchString(f.Path) {
			toks := javasrc.Tokens(f.Stripped())
			s := source{f, toks, javasrc.Classes(toks)}
			srcs, all = append(srcs, s), append(all, s.cs...)
		}
	}
	web := javasrc.Descendants(all, bases...)
	var out []lint.Finding
	for _, s := range srcs {
		lines := s.f.Stripped()
		for _, c := range s.cs {
			if !web[c.Name] {
				continue
			}
			for _, fd := range javasrc.Fields(s.toks, c.Body) {
				if !fd.Static || fd.Line >= len(lines) || linescan.WaivedAbove(s.f, fd.Line, marker, true) {
					continue
				}
				isFinal := final.MatchString(lines[fd.Line][:strings.Index(lines[fd.Line]+" "+fd.Name, fd.Name)])
				var why string
				switch {
				case !isFinal:
					why = "static " + fd.Type + " " + fd.Name + " of " + c.Name + " is not final: every request thread of the web " +
						"server reads and writes it, so one user's data can reach another's answer"
				case shared(fd.Type, s.toks[fd.Init[0]:fd.Init[1]]):
					why = "static final " + fd.Type + " " + fd.Name + " of " + c.Name +
						" holds a mutable object that is not thread-safe: concurrent requests race on it"
				default:
					continue
				}
				out = append(out, lint.Finding{Path: s.f.Path, Line: fd.Line + 1, Msg: why + tail})
			}
		}
	}
	if len(srcs) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	return out, nil
}
