package shellsubsterrexit

import "strings"

// heredoc is a here-document waiting for its body: the delimiter, and whether <<- lets the closing line start with
// tabs.
type heredoc struct {
	word string
	tabs bool
}

// heredocStart reads `<<[-] [quote]WORD[quote]` at i and queues its body; the redirection itself stays code.
func (s *scanner) heredocStart(i int) int {
	src := s.src
	j := i + 2
	tabs := false
	if j < len(src) && src[j] == '-' {
		tabs = true
		j++
	}
	for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	start := j
	quote := byte(0)
	if j < len(src) && (src[j] == '\'' || src[j] == '"') {
		quote = src[j]
		j++
		start = j
	}
	for j < len(src) && isWordByte(src[j]) {
		j++
	}
	word := src[start:j]
	if quote != 0 && j < len(src) && src[j] == quote {
		j++
	}
	if word == "" {
		s.emit('<')
		s.emit('<')
		return i + 2
	}
	s.pending = append(s.pending, heredoc{word, tabs})
	for k := i; k < j; k++ {
		s.emit(src[k])
	}
	return j
}

func isWordByte(c byte) bool {
	return c == '_' || c == '-' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// newline emits the "\n" at i and, when heredocs are waiting, blanks their bodies up to each delimiter line.
func (s *scanner) newline(i int) int {
	src := s.src
	s.emit('\n')
	i++
	for len(s.pending) > 0 {
		h := s.pending[0]
		s.pending = s.pending[1:]
		for i < len(src) {
			end := strings.IndexByte(src[i:], '\n')
			ln := src[i:]
			if end >= 0 {
				ln = src[i : i+end]
			}
			cmp := ln
			if h.tabs {
				cmp = strings.TrimLeft(ln, "\t")
			}
			for range ln {
				s.emit(' ')
			}
			if end < 0 {
				i = len(src)
			} else {
				s.emit('\n')
				s.line++
				i += end + 1
			}
			if cmp == h.word {
				break
			}
		}
	}
	return i
}
