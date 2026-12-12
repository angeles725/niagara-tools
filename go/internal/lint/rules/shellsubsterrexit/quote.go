package shellsubsterrexit

import "strings"

func (s *scanner) inQuote(i int) int {
	src := s.src
	switch c := src[i]; {
	case c == '\\' && i+1 < len(src):
		s.blank(c)
		if src[i+1] == '\n' {
			s.line++
		}
		s.blank(src[i+1])
		return i + 2
	case c == '"':
		s.pop()
		s.clean.WriteByte('"')
		return i + 1
	case c == '$' && i+1 < len(src) && src[i+1] == '(' && !strings.HasPrefix(src[i:], "$(("):
		return s.openSubst(i)
	default:
		s.blank(c)
		return i + 1
	}
}

func (s *scanner) openSubst(i int) int {
	s.placeholder()
	s.subs = append(s.subs, subst{line: s.line})
	s.body = append(s.body, &strings.Builder{})
	s.push(kSubst, len(s.subs)-1)
	s.clean.WriteString("$(")
	return i + 2
}

func (s *scanner) commentStart(i int) bool {
	if i == 0 {
		return true
	}
	switch s.src[i-1] {
	case ' ', '\t', '\n', ';', '&', '|', '(', ')':
		return true
	}
	return false
}

func (s *scanner) single(i int) int {
	src := s.src
	s.placeholder()
	s.clean.WriteByte('\'')
	i++
	for i < len(src) && src[i] != '\'' {
		if src[i] == '\n' {
			s.line++
			s.clean.WriteByte('\n')
		} else {
			s.clean.WriteByte(' ')
		}
		i++
	}
	if i < len(src) {
		s.clean.WriteByte('\'')
		i++
	}
	return i
}
