package ktssrc

import (
	"strings"
)

// blockComment skips a /* */ comment; Kotlin block comments nest.
func (s *scanner) blockComment() error {
	line, depth := s.line, 0
	for s.i < len(s.src) {
		switch rest := s.src[s.i:]; {
		case strings.HasPrefix(rest, "/*"):
			depth++
			s.i += 2
		case strings.HasPrefix(rest, "*/"):
			s.i += 2
			if depth--; depth == 0 {
				return nil
			}
		default:
			if s.src[s.i] == '\n' {
				s.line++
			}
			s.i++
		}
	}
	return s.fail(line, "unterminated /* comment")
}

// str reads a "..." (or, raw, a """...""") literal at s.i, templates included.
func (s *scanner) str(raw bool) (Token, error) {
	start, line, q := s.i, s.line, 1
	if raw {
		q = 3
	}
	s.i += q
	tok := Token{Kind: String, Line: line}
	from := s.i
	for s.i < len(s.src) {
		c := s.src[s.i]
		switch {
		case raw && strings.HasPrefix(s.src[s.i:], `"""`):
			for strings.HasPrefix(s.src[s.i+1:], `"""`) { // the last three quotes of a run close it
				s.i++
			}
			tok.Value, s.i = s.src[from:s.i], s.i+3
			tok.Text = s.src[start:s.i]
			return tok, nil
		case !raw && c == '"':
			tok.Value, s.i = s.src[from:s.i], s.i+1
			tok.Text = s.src[start:s.i]
			return tok, nil
		case !raw && c == '\\':
			s.i += 2
		case !raw && c == '\n':
			return Token{}, s.fail(line, "unterminated string")
		case c == '$' && strings.HasPrefix(s.src[s.i+1:], "{"):
			tok.Template = true
			s.i += 2
			inner := &scanner{src: s.src, i: s.i, line: s.line}
			if _, err := inner.tokens(true); err != nil {
				return Token{}, err
			}
			s.i, s.line = inner.i, inner.line
		case c == '$' && s.i+1 < len(s.src) && isIdentStart(s.src[s.i+1]):
			tok.Template = true
			s.i++
		default:
			if c == '\n' {
				s.line++
			}
			s.i++
		}
	}
	return Token{}, s.fail(line, "unterminated string")
}

// char reads a '...' literal at s.i (\ escapes honoured).
func (s *scanner) char() error {
	start, line := s.i, s.line
	for s.i++; s.i < len(s.src) && s.src[s.i] != '\n'; s.i++ {
		switch s.src[s.i] {
		case '\\':
			s.i++
		case '\'':
			s.i++
			s.out = append(s.out, Token{Kind: Char, Text: s.src[start:s.i], Line: line})
			return nil
		}
	}
	return s.fail(line, "unterminated char literal")
}

// backquoted reads a `name` at s.i as an identifier.
func (s *scanner) backquoted() error {
	end := strings.IndexAny(s.src[s.i+1:], "`\n")
	if end < 0 || s.src[s.i+1+end] != '`' {
		return s.fail(s.line, "unterminated `name`")
	}
	s.out = append(s.out, Token{Kind: Ident, Text: s.src[s.i+1 : s.i+1+end], Line: s.line})
	s.i += end + 2
	return nil
}
