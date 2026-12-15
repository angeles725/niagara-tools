package templatedrift

import "strings"

// Literal tokens: a string or a char literal is one token whatever it holds, so a fingerprint never depends on a
// module's own names or messages. The angle brackets cannot be a token of their own beside the letters, so these
// never equal an identifier.
const (
	tokString = "<str>"
	tokChar   = "<chr>"
)

// twoChar are the operators of Java that a fingerprint names whole (the rest are one character each).
var twoChar = map[string]bool{"==": true, "!=": true, "<=": true, ">=": true, "&&": true, "||": true, "++": true,
	"--": true, "->": true, "::": true, "+=": true, "-=": true}

func isIdent(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// tokenize splits Java source into tokens: identifiers and numbers, string and char literals (tokString,
// tokChar), operators and punctuation. Comments and white space produce none.
func tokenize(src string) []string {
	var out []string
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			i++
		case strings.HasPrefix(src[i:], "//"):
			i = skipTo(src, i, "\n")
		case strings.HasPrefix(src[i:], "/*"):
			i = skipTo(src, i+2, "*/")
		case c == '"' && strings.HasPrefix(src[i:], `"""`):
			out = append(out, tokString)
			i = skipTo(src, i+3, `"""`)
		case c == '"' || c == '\'':
			out = append(out, map[byte]string{'"': tokString, '\'': tokChar}[c])
			i = skipLiteral(src, i)
		case isIdent(c):
			j := i
			for j < len(src) && isIdent(src[j]) {
				j++
			}
			out = append(out, src[i:j])
			i = j
		case i+1 < len(src) && twoChar[src[i:i+2]]:
			out = append(out, src[i:i+2])
			i += 2
		default:
			out = append(out, string(c))
			i++
		}
	}
	return out
}

// skipTo is the index after the first end at or after from, or the end of the text.
func skipTo(src string, from int, end string) int {
	if k := strings.Index(src[from:], end); k >= 0 {
		return from + k + len(end)
	}
	return len(src)
}

// skipLiteral is the index after the string or char literal that starts at i (a backslash escapes the next byte).
func skipLiteral(src string, i int) int {
	quote := src[i]
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case quote, '\n':
			return j + 1
		}
	}
	return len(src)
}
