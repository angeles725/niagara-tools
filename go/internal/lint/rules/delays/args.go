package delays

import "strings"

// callClosed reports whether s (the text after a call's opening paren) holds its closing paren.
func callClosed(s string) bool {
	_, ok := afterCall(s)
	return ok
}

// afterCall is the text after the closing paren of the call whose arguments s opens with.
func afterCall(s string) (string, bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return s[i+1:], true
			}
			depth--
		}
	}
	return "", false
}

// args are the top-level arguments of s, the text after a call's opening paren.
func args(s string) []string {
	depth, from := 0, 0
	var out []string
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '(':
			depth++
		case c == ')':
			if depth == 0 {
				return append(out, s[from:i])
			}
			depth--
		case c == ',' && depth == 0:
			out = append(out, s[from:i])
			from = i + 1
		}
	}
	return append(out, s[from:])
}

// secondArg is the second argument of s, "" when it has none.
func secondArg(s string) string {
	if a := args(s); len(a) > 1 {
		return a[1]
	}
	return ""
}

// helperName is the method a call text starts with (the last name of Class.fn( or fn( ), or "".
func helperName(s string) string {
	if m := qualCall.FindString(s); m != "" {
		m = callTail.ReplaceAllString(m, "")
		return m[strings.LastIndexByte(m, '.')+1:]
	}
	if m := bareCall.FindString(s); m != "" {
		return callTail.ReplaceAllString(m, "")
	}
	return ""
}

// firstLiteral is the digits of a Math.max first argument that is a bare integer literal (1, 1L), "" for
// anything else (an expression such as 1 + x is no floor). Retro lint-dashboard-write-save Δ3.
func firstLiteral(arg string) string {
	if t := strings.TrimSpace(arg); bareLong.MatchString(t) {
		return digits.FindString(t)
	}
	return ""
}
