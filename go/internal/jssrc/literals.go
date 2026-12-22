package jssrc

import (
	"strings"
)

// skip moves to end (clamped), counting the newlines passed.
func (s *scanner) skip(end int) {
	end = min(end, len(s.src))
	s.line += strings.Count(s.src[s.i:end], "\n")
	s.i = end
}

// str reads a quoted string from its opening quote and returns where its content ends. An unescaped line
// end ends it unclosed (the newline is left for run), as does the end of input.
func (s *scanner) str(q byte) int {
	s.i++
	for s.i < len(s.src) {
		switch c := s.src[s.i]; {
		case c == '\\' && s.i+1 < len(s.src):
			s.skip(s.i + 2) // an escaped line end continues the string
		case c == q:
			s.i++
			return s.i - 1
		case c == '\n':
			return s.i
		default:
			s.i++
		}
	}
	return len(s.src)
}

// template reads a template literal body after its opening backtick, through its closing backtick, and
// returns where its content ends and the tokens of each substitution.
func (s *scanner) template() (int, [][]Token) {
	var subs [][]Token
	for s.i < len(s.src) {
		switch c := s.src[s.i]; {
		case c == '\\':
			s.skip(s.i + 2)
		case c == '`':
			s.i++
			return s.i - 1, subs
		case strings.HasPrefix(s.src[s.i:], "${"):
			s.i += 2
			n := len(s.out)
			s.run(true) // the substitution's tokens belong to the template, not the stream
			subs = append(subs, append([]Token(nil), s.out[n:]...))
			s.out = s.out[:n]
		default:
			s.skip(s.i + 1)
		}
	}
	return len(s.src), subs
}

// regex reads a regex literal from its opening slash: classes may hold a /, a line end stops it.
func (s *scanner) regex() {
	s.i++
	class := false
	for s.i < len(s.src) && s.src[s.i] != '\n' {
		c := s.src[s.i]
		s.i++
		switch {
		case c == '\\':
			s.i++
		case c == '[':
			class = true
		case c == ']':
			class = false
		case c == '/' && !class:
			for s.i < len(s.src) && ident(s.src[s.i]) {
				s.i++
			}
			return
		}
	}
	s.i = min(s.i, len(s.src))
}
