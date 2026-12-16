package cardwidth

import (
	"regexp"
	"strings"
)

// Never introduce a block marker by moving it to the start of a line.
var blockStart = regexp.MustCompile("^(?:[#>~=_+-]|\\*+(?: |$)|[0-9]{1,9}[.)](?: |$)|`{3})")

// softSpaces returns byte offsets of single spaces outside code spans,
// bracketed text (including evidence tags) and inline link destinations.
// Unbalanced delimiters can cross lines: leave those paragraphs alone.
func softSpaces(s string) ([]int, bool) {
	var spaces []int
	brackets := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\', '<':
			if i+1 < len(s) {
				return nil, false
			}
		case '`':
			i = codeEnd(s, i)
			if i < 0 {
				return nil, false
			}
		case '[':
			brackets++
		case ']':
			brackets--
			if brackets < 0 {
				return nil, false
			}
			if strings.HasPrefix(s[i+1:], "(") {
				i = linkEnd(s, i+1)
				if i < 0 {
					return nil, false
				}
			}
		case ' ':
			if brackets == 0 && i > 0 && s[i-1] != ' ' && s[i+1] != ' ' && !blockStart.MatchString(s[i+1:]) {
				spaces = append(spaces, i)
			}
		}
	}
	return spaces, brackets == 0
}

// Only an equally long run of backticks closes a code span.
func codeEnd(s string, start int) int {
	ticks := 0
	for i := start; i < len(s); i++ {
		if s[i] != '`' {
			continue
		}
		first := i
		for i+1 < len(s) && s[i+1] == '`' {
			i++
		}
		if first == start {
			ticks = i - first + 1
		} else if i-first+1 == ticks {
			return i
		}
	}
	return -1
}

func linkEnd(s string, start int) int {
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '(', ')':
			if s[i] == '(' {
				depth++
			} else {
				depth--
			}
			if depth == 0 {
				return i
			}
		case '\\':
			return -1
		case '"', '\'', '<':
			close := s[i]
			if close == '<' {
				close = '>'
			}
			n := strings.IndexByte(s[i+1:], close)
			if n < 0 || strings.Contains(s[i+1:i+1+n], "\\") {
				return -1
			}
			i += n + 1
		}
	}
	return -1
}
