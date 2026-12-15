package templatedrift

import "strings"

// wildcard in a pattern matches any one token (a parameter or a variable name that differs per module).
const wildcard = "*"

// pattern is a token sequence written as one space-separated string, e.g. "static String line ( String * ) {".
type pattern []string

func pat(s string) pattern { return pattern(strings.Fields(s)) }

// in reports whether the pattern occurs in the tokens as one contiguous run.
func (p pattern) in(tokens []string) bool {
	if len(p) == 0 {
		return false
	}
	for start := 0; start+len(p) <= len(tokens); start++ {
		ok := true
		for k, want := range p {
			if want != wildcard && tokens[start+k] != want {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// anyIn reports whether any of the patterns occurs in the tokens.
func anyIn(patterns []pattern, tokens []string) bool {
	for _, p := range patterns {
		if p.in(tokens) {
			return true
		}
	}
	return false
}
