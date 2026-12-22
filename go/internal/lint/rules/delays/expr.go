package delays

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ternary splits s at its own `cond ? yes : no`, one inside brackets or a literal aside.
func ternary(s string) (cond, yes, no string, ok bool) {
	m := javasrc.MaskLine(s)
	depth, at, open := 0, -1, 0
	for i := 0; i < len(m); i++ {
		switch m[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '?':
			if depth == 0 {
				if at < 0 {
					at = i
				}
				open++
			}
		case ':':
			if i+1 < len(m) && m[i+1] == ':' { // a method reference
				i++
			} else if depth == 0 && at >= 0 {
				if open--; open == 0 {
					return s[:at], s[at+1 : i], s[i+1:], true
				}
			}
		}
	}
	return "", "", "", false
}

// rest judges what follows a floored call (after is the text after its "("): arithmetic can take the value back to
// zero or less. A call whose ")" is not in after is not judged.
func (r *file) rest(lnum int, after, what string) {
	tail, closed := afterCall(after)
	switch {
	case !closed || keepsFloor.MatchString(tail):
	case scalesFloor.MatchString(tail):
		r.emit(lint.Warn, lnum, "unfloored  the arithmetic after a floored value may not keep it positive; "+what)
	default:
		r.emit(lint.Fail, lnum, "unfloored  "+what)
	}
}
