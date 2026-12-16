// Package widgetchecks implements opt-in review hints, not runtime diagnoses.
package widgetchecks

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

const (
	destroy = "bajaux-destroy-leak"
	save    = "widget-save-without-modified"
	usage   = "usage: widget-checks <" + destroy + "|" + save + "> [--strict] <src-root>"
)

func Main(args []string, io cli.Stdio) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(io.Out, usage)
		return 0
	}
	if len(args) == 0 || (args[0] != destroy && args[0] != save) {
		fmt.Fprintln(io.Err, usage)
		return 3
	}
	return lint.Command(lint.Spec{Rule: rule(args[0]), Mode: lint.One, EmptyOK: true, Usage: usage,
		Select: lint.Selection{Names: []string{"*.js"}, Except: []string{"*.min.js"}, Prune: []string{"build", "node_modules", "vendor", "dist"}},
	})(args, io)
}

type rule string

func (r rule) ID() string            { return string(r) }
func (rule) Severity() lint.Severity { return lint.Warn }

func (r rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	t := jssrc.Tokens(f.Raw)
	s := scan{t: t, end: jssrc.Match(t)}
	body := s.factory()
	if body < 0 {
		return nil, nil
	}
	for i := body + 1; i < s.end[body]; i = s.next(i) {
		if !s.at(i, "class") {
			continue
		}
		j := i + 1
		if !s.at(j, "extends") {
			j++
		}
		if s.at(j, "extends", "Widget", "{") && s.end[j+2] < s.end[body] {
			s.class(j+2, r)
		}
	}
	return s.rows, nil
}

type scan struct {
	t    []jssrc.Token
	end  []int
	rows []lint.Finding
}

func (s *scan) at(i int, words ...string) bool {
	if i < 0 || i+len(words) > len(s.t) {
		return false
	}
	for j, w := range words {
		t := s.t[i+j]
		if (t.Kind != jssrc.Ident && t.Kind != jssrc.Punct) || t.Text != w {
			return false
		}
	}
	return true
}

func (s *scan) next(i int) int {
	if s.end[i] > i {
		return s.end[i] + 1
	}
	return i + 1
}

// Require a literal AMD dependency paired with the simple Widget parameter.
func (s *scan) factory() int {
	if !s.at(0, "define", "(", "[") {
		return -1
	}
	end := s.end[2]
	if !s.at(end, "]", ",", "function", "(") {
		return -1
	}
	param := end + 4
	widget := false
	for i := 3; i < end; i, param = i+2, param+2 {
		if s.t[i].Kind != jssrc.String || param >= len(s.t) || s.t[param].Kind != jssrc.Ident {
			return -1
		}
		if s.t[i].Text == "bajaux/Widget" {
			widget = s.at(param, "Widget")
		}
		if i+1 < end && (!s.at(i+1, ",") || !s.at(param+1, ",")) {
			return -1
		}
	}
	if !widget || !s.at(param-1, ")", "{") || !s.at(s.end[param], "}", ")") {
		return -1
	}
	return param
}

func (s *scan) class(class int, r rule) {
	removed := map[listener]bool{}
	if r == destroy {
		for i := class + 1; i < s.end[class]; i++ {
			if key, ok := s.listener(i, "removeEventListener"); ok {
				removed[key] = true
			}
		}
	}
	for i := class + 1; i < s.end[class]; i = s.next(i) {
		if s.t[i].Kind != jssrc.Ident || !s.at(i+1, "(") {
			continue
		}
		body := s.end[i+1] + 1
		if !s.at(body, "{") || s.end[body] >= s.end[class] {
			continue
		}
		if r == destroy && s.at(i, "doInitialize") {
			s.listeners(body, removed)
		}
		if r == save && !s.at(i, "doSave") && !s.at(i, "save") {
			s.saves(body)
		}
	}
}

// Consider direct statements only, never callbacks or conditional blocks.
func (s *scan) statement(i, body int) bool { return i == body+1 || s.at(i-1, ";") }

func (s *scan) saves(body int) {
	// Look inside conditions for guards, but only consider calls at statement depth.
	next := body + 1
	for i := body + 1; i < s.end[body]; i++ {
		if s.at(i, "this", ".", "isModified", "(", ")") {
			return
		}
		if i < next {
			continue
		}
		next = s.next(i)
		if !s.statement(i, body) {
			continue
		}
		j := i
		if s.at(j, "return") {
			j++
		}
		if s.at(j, "await") {
			j++
		}
		if s.at(j, "this", ".", "save", "(", ")") && (s.at(j+5, ";") || j+5 == s.end[body]) {
			s.rows = append(s.rows, lint.Finding{Line: s.t[j].Line + 1, Msg: "check whether this.save() should be gated by this.isModified()"})
		}
	}
}

type listener struct{ global, event, handler string }

func (s *scan) listener(i int, method string) (listener, bool) {
	if s.at(i-1, ".") || (!s.at(i, "window") && !s.at(i, "document")) ||
		!s.at(i+1, ".", method, "(") || !s.at(i+5, ",", "this", ".") || !s.at(i+9, ")") {
		return listener{}, false
	}
	if s.t[i+4].Kind != jssrc.String || s.t[i+8].Kind != jssrc.Ident {
		return listener{}, false
	}
	return listener{s.t[i].Text, s.t[i+4].Text, s.t[i+8].Text}, true
}

func (s *scan) listeners(body int, removed map[listener]bool) {
	for i := body + 1; i < s.end[body]; i = s.next(i) {
		if !s.statement(i, body) {
			continue
		}
		if key, ok := s.listener(i, "addEventListener"); ok && !removed[key] {
			s.rows = append(s.rows, lint.Finding{Line: s.t[i].Line + 1, Msg: "check teardown: no matching " + key.global + ".removeEventListener found in this class"})
		}
	}
}
