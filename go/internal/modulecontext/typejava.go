package modulecontext

import (
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// declare records the class a source file declares, so it is never looked up as a framework type.
func (s *scan) declare(f *javasrc.File) {
	name := strings.TrimSuffix(filepath.Base(f.Path), ".java")
	s.mine[name] = true
	toks := javasrc.Tokens(f.Stripped())
	for k, t := range toks {
		if t.Text == "package" {
			s.mine[qualified(toks, k+1)+"."+name] = true
			return
		}
	}
}

// qualified reads a dotted name (or a.b.*) from toks[i] up to the semicolon.
func qualified(toks []javasrc.Token, i int) string {
	var b strings.Builder
	for ; i < len(toks) && toks[i].Text != ";"; i++ {
		b.WriteString(toks[i].Text)
	}
	return b.String()
}

// java counts the B-types an import names (on each mention), those of the slot annotations and the specs of literals.
func (s *scan) java(f *javasrc.File) {
	toks := javasrc.Tokens(f.Stripped())
	named, wild := map[string]string{}, []string{}
	for k, t := range toks {
		if t.Text != "import" || k+1 >= len(toks) || toks[k+1].Text == "static" {
			continue
		}
		path := qualified(toks, k+1)
		if pkg, all := strings.CutSuffix(path, ".*"); all {
			wild = append(wild, pkg)
		} else if simple := path[strings.LastIndexByte(path, '.')+1:]; bName.MatchString(simple) {
			named[simple] = path
		}
	}
	// resolve counts the class a simple name stands for; declared is true where the name can only be a type.
	resolve := func(simple string, declared bool) {
		if class, ok := named[simple]; ok {
			if !s.mine[class] {
				s.add(s.specs[class], class)
			}
			return
		}
		if s.mine[simple] {
			return
		}
		for _, pkg := range wild {
			if spec, ok := s.specs[pkg+"."+simple]; ok {
				s.add(spec, pkg+"."+simple)
				return
			}
		}
		if declared {
			s.add("", simple)
		}
	}
	for k, t := range toks {
		switch {
		case t.Kind == javasrc.TokIdent && bName.MatchString(t.Text):
			resolve(t.Text, false)
		case t.Kind == javasrc.TokLiteral && len(t.Text) > 1 && t.Text[0] == '"' && !strings.HasPrefix(t.Text, `"""`):
			called := false
			for j := k - 1; j >= 0 && j >= k-30 && toks[j].Text != ";"; j-- {
				called = called || javaContext[toks[j].Text]
			}
			s.literal(t.Text[1:len(t.Text)-1], called)
		}
	}
	for _, a := range typeindex.Annotations(strings.Join(f.Stripped(), "\n")) {
		for _, attr := range []string{"type", "parameterType", "returnType", "eventType"} {
			if t := a.Attrs[attr]; bName.MatchString(t) {
				resolve(t, true)
			}
		}
	}
}
