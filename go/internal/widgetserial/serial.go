// Package widgetserial flags a narrow serial ORD lookup pattern in AMD widgets.
package widgetserial

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/cli"
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/jssrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// Main runs only this advisory, without adding a rule to n4lint --all.
func Main(args []string, io cli.Stdio) int {
	spec := specification()
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(io.Out, spec.Usage)
		fmt.Fprintln(io.Out, "Warn on direct serial ORD lookups in AMD Widget methods. --strict exits 1 on warnings.")
		return 0
	}
	return lint.Command(spec)(append([]string{spec.ID()}, args...), io)
}

func specification() lint.Spec {
	return lint.Spec{
		Rule: rule{}, Mode: lint.One, EmptyOK: true,
		Usage: "usage: widget-serial-resolve [--strict] <src-root>",
		Select: lint.Selection{Names: []string{"*.js"}, Except: []string{"*.min.js"},
			Prune: []string{"build", "node_modules", "vendor", "dist"}},
	}
}

type rule struct{}

func (rule) ID() string              { return "widget-serial-resolve" }
func (rule) Severity() lint.Severity { return lint.Warn }

func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	t := jssrc.Tokens(f.Raw)
	s := scan{tokens: t, close: jssrc.Match(t)}
	if s.isWidgetFactory() {
		s.classes()
	}
	return s.rows, nil
}

type scan struct {
	tokens []jssrc.Token
	close  []int
	rows   []lint.Finding
}

func (s *scan) at(i int, words ...string) bool {
	if i < 0 || i+len(words) > len(s.tokens) {
		return false
	}
	for j, word := range words {
		t := s.tokens[i+j]
		if (t.Kind != jssrc.Ident && t.Kind != jssrc.Punct) || t.Text != word {
			return false
		}
	}
	return true
}

// Require a literal dependency array and corresponding simple factory parameters.
func (s *scan) isWidgetFactory() bool {
	if !s.at(0, "define", "(", "[") {
		return false
	}
	end := s.close[2]
	if !s.at(end, "]", ",", "function", "(") {
		return false
	}
	param := end + 4
	var baja, widget bool
	for i := 3; i < end; i, param = i+2, param+2 {
		if s.tokens[i].Kind != jssrc.String || param >= len(s.tokens) || s.tokens[param].Kind != jssrc.Ident {
			return false
		}
		switch s.tokens[i].Text {
		case "baja!":
			baja = s.at(param, "baja")
		case "bajaux/Widget":
			widget = s.at(param, "Widget")
		}
		if i+1 < end && (!s.at(i+1, ",") || !s.at(param+1, ",")) {
			return false
		}
	}
	return baja && widget && s.at(param-1, ")", "{")
}

// Each walk visits only the current brace depth. Do not borrow an outer loop
// for a nested callback or treat an unrelated class as a widget.
func (s *scan) next(i int) int {
	if s.close[i] > i {
		return s.close[i] + 1
	}
	return i + 1
}

func (s *scan) classes() {
	body := s.close[s.close[2]+3] + 1
	for i := body + 1; i < s.close[body]; i = s.next(i) {
		if !s.at(i, "class") {
			continue
		}
		j := i + 1
		if !s.at(j, "extends") {
			j++ // optional class name
		}
		if s.at(j, "extends", "Widget", "{") {
			s.methods(j + 2)
		}
	}
}

func (s *scan) methods(class int) {
	for i := class + 1; i < s.close[class]; i = s.next(i) {
		if !s.at(i, "async") || !s.at(i+2, "(") {
			continue
		}
		body := s.close[i+2] + 1
		if !s.at(body, "{") || s.close[body] >= len(s.tokens) {
			continue
		}
		// Skip ambiguous methods rather than guessing what a local baja means.
		shadow := false
		for j := i + 3; j < s.close[body]; j++ {
			if s.at(j, "baja") && !s.at(j+1, ".") {
				shadow = true
				break
			}
		}
		if !shadow {
			s.loops(body)
		}
	}
}

func (s *scan) loops(method int) {
	for i := method + 1; i < s.close[method]; i = s.next(i) {
		if !s.at(i, "for", "(", "const") || !s.at(i+4, "of") || s.tokens[i+3].Kind != jssrc.Ident {
			continue
		}
		body := s.close[i+1] + 1
		if !s.at(body, "{") {
			continue
		}
		for j := body + 1; j < s.close[body]; j = s.next(j) {
			if j != body+1 && !s.at(j-1, ";") {
				continue
			}
			at := j
			if s.at(j, "const") && s.at(j+2, "=") {
				at += 3
			}
			if s.at(at, "await", "baja", ".", "Ord", ".", "make", "(", s.tokens[i+3].Text, ")", ".", "resolve", "(", ")") {
				s.rows = append(s.rows, lint.Finding{Line: s.tokens[at].Line + 1,
					Msg: "awaiting one ORD per iteration; consider baja.BatchResolve for independent points"})
			}
		}
	}
}
