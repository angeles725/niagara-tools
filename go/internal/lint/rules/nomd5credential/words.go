package nomd5credential

import "github.com/angeles725/niagara-tools/go/internal/lint"

// words splits s into lower-cased words: a run of letters ends at any other byte, at a lower-to-upper change
// (userPin -> user, pin) and before the last capital of a capital run followed by a lower-case letter
// (PINCode -> pin, code). Digits and punctuation separate words.
func words(s string) []string {
	var out []string
	start := -1
	flush := func(end int) {
		if start >= 0 && end > start {
			out = append(out, lint.ASCIILower(s[start:end]))
		}
		start = -1
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !letter(c) {
			flush(i)
			continue
		}
		if start < 0 {
			start = i
			continue
		}
		prev := s[i-1]
		if upper(c) && (lowerCase(prev) || i+1 < len(s) && upper(prev) && lowerCase(s[i+1])) {
			flush(i)
			start = i
		}
	}
	flush(len(s))
	return out
}

func upper(c byte) bool     { return 'A' <= c && c <= 'Z' }
func lowerCase(c byte) bool { return 'a' <= c && c <= 'z' }
func letter(c byte) bool    { return upper(c) || lowerCase(c) }
