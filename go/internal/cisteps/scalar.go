package cisteps

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ignored reports a blank or comment line.
func ignored(line string) bool {
	t := strip(line)
	return t == "" || t[0] == '#'
}

// nested is the index of the first line after lines[i] that is not under its key: not deeper, blank or a comment.
func nested(lines []string, i, keyIndent int) int {
	for i++; i < len(lines) && (ignored(lines[i]) || indentOf(lines[i]) > keyIndent); i++ {
	}
	return i
}

// unquote strips one pair of matching quotes, with no escape processing.
func unquote(val, where string) (string, error) {
	val = strip(val)
	if val != "" && (val[0] == '"' || val[0] == '\'') {
		if len(val) < 2 || val[len(val)-1] != val[0] {
			return "", fmt.Errorf("%s: unterminated quoted scalar", where)
		}
		return val[1 : len(val)-1], nil
	}
	return val, nil
}

// block collects the `|` block after lines[i]: every following line that is blank or indented
// deeper than keyIndent, trailing blank lines dropped, dedented by the smallest indent.
func block(lines []string, i, keyIndent int) (string, int) {
	j := i + 1
	for j < len(lines) && (strip(lines[j]) == "" || indentOf(lines[j]) > keyIndent) {
		j++
	}
	body := lines[i+1 : j]
	for len(body) > 0 && strip(body[len(body)-1]) == "" {
		body = body[:len(body)-1]
	}
	cut := -1
	for _, b := range body {
		if strip(b) != "" && (cut < 0 || indentOf(b) < cut) {
			cut = indentOf(b)
		}
	}
	out := make([]string, len(body))
	for k, b := range body {
		out[k] = dropRunes(b, cut)
	}
	return strings.Join(out, "\n"), j
}

// dropRunes is Python's s[n:] (a blank line may hold multi-byte whitespace).
func dropRunes(s string, n int) string {
	for ; n > 0 && s != ""; n-- {
		_, size := utf8.DecodeRuneInString(s)
		s = s[size:]
	}
	return s
}
