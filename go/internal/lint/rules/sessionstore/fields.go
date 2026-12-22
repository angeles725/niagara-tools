package sessionstore

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// staticFields is every class-level static Map field name (outside each method and static initializer),
// first declaration first, each name once. It reads comment- and literal-blanked code.
func staticFields(code []string, methods []javasrc.Method, init []bool) []string {
	skip := append([]bool(nil), init...)
	for _, m := range methods {
		for i := m.Start - 1; i < m.End && i < len(skip); i++ {
			skip[i] = true
		}
	}
	var names []string
	seen := map[string]bool{}
	for i, ln := range code {
		if skip[i] || !strings.Contains(ln, "static") {
			continue
		}
		for _, m := range fieldDecl.FindAllStringSubmatch(ln, -1) {
			if !seen[m[1]] {
				seen[m[1]] = true
				names = append(names, m[1])
			}
		}
	}
	return names
}

// staticInits marks the lines of every `static { ... }` initializer (to the file end if it never closes)
// in blanked code.
func staticInits(code []string) []bool {
	in := make([]bool, len(code))
	depth, open, start, word := 0, -1, 0, ""
	for i, ln := range code {
		for k := 0; k < len(ln); k++ {
			switch c := ln[k]; {
			case identByte(c):
				j := k
				for j < len(ln) && identByte(ln[j]) {
					j++
				}
				word, k = ln[k:j], j-1
			case c == '{':
				depth++
				if open < 0 && word == "static" {
					open, start = depth, i
				}
				word = ""
			case c == '}':
				if open == depth {
					for l := start; l <= i; l++ {
						in[l] = true
					}
					open = -1
				}
				depth--
				word = ""
			case !strings.ContainsRune(" \t\r\v\f", rune(c)):
				word = ""
			}
		}
	}
	for l := start; open >= 0 && l < len(in); l++ {
		in[l] = true
	}
	return in
}

func identByte(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
