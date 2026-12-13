package linescan

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
)

// CloseParen is the index of the ) that closes the ( at open, or len(toks) when it never closes.
func CloseParen(toks []javasrc.Token, open int) int {
	depth := 0
	for k := open; k < len(toks); k++ {
		switch toks[k].Text {
		case "(":
			depth++
		case ")":
			if depth--; depth == 0 {
				return k
			}
		}
	}
	return len(toks)
}

// Args is the number of top-level arguments of the call whose ( is at open (0 for an empty list). A comma inside a
// ( [ { pair is not a separator; a generic type argument list in an argument can miscount.
func Args(toks []javasrc.Token, open int) int {
	end := CloseParen(toks, open)
	if end == open+1 || end > len(toks) {
		return 0
	}
	n, depth := 1, 0
	for k := open + 1; k < end; k++ {
		switch toks[k].Text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			depth--
		case ",":
			if depth == 0 {
				n++
			}
		}
	}
	return n
}

// WaivedAbove reports whether the line above the 0-based line is a // comment line (nothing else on it) that marker
// matches. With skipAnnotations the lines that start with @ above line are read past first, so the marker may sit above a
// method's annotations. The comment-only test reads the stripped line, so a line inside a text block never counts; a
// marker that trails code or sits further up does not waive.
func WaivedAbove(f *javasrc.File, line int, marker *regexp.Regexp, skipAnnotations bool) bool {
	i := line - 1
	for skipAnnotations && i >= 0 && strings.HasPrefix(strings.TrimSpace(f.Raw[i]), "@") {
		i--
	}
	if i < 0 || i >= len(f.Raw) {
		return false
	}
	above := strings.TrimSpace(f.Raw[i])
	return strings.HasPrefix(above, "//") && strings.TrimSpace(f.Stripped()[i]) == "" && marker.MatchString(above)
}

// StmtEnd is the end (exclusive) of the statement that starts at k: a block, or up to the first ; outside brackets.
func StmtEnd(toks []javasrc.Token, k int) int {
	depth := 0
	for j := k; j < len(toks); j++ {
		switch toks[j].Text {
		case "{", "(", "[":
			depth++
		case "}", ")", "]":
			if depth--; depth == 0 && toks[k].Text == "{" {
				return j + 1
			} else if depth < 0 {
				return j
			}
		case ";":
			if depth == 0 {
				return j + 1
			}
		}
	}
	return len(toks)
}

// ArgRanges are the token ranges [from, to) of the top-level arguments of the call whose ( is at open (none for an empty
// list; the ranges of an unclosed call end at the last token).
func ArgRanges(toks []javasrc.Token, open int) [][2]int {
	end := CloseParen(toks, open)
	var out [][2]int
	depth, from := 0, open+1
	for j := open + 1; j <= end && j < len(toks); j++ {
		switch t := toks[j].Text; {
		case t == "(" || t == "[" || t == "{":
			depth++
		case t == ")" && j == end && depth == 0 || t == "," && depth == 0:
			if j > from {
				out = append(out, [2]int{from, j})
			}
			from = j + 1
		case t == ")" || t == "]" || t == "}":
			depth--
		}
	}
	return out
}

// Render writes tokens back as source for a row: a space between two names, numbers or literals that touch, and around a binary
// + or - (one that follows a name, a literal or a closing bracket).
func Render(ts []javasrc.Token) string {
	var b strings.Builder
	for i, t := range ts {
		binary := func(j int) bool {
			return (ts[j].Text == "+" || ts[j].Text == "-") && j > 0 && (ts[j-1].Kind != javasrc.TokPunct || ts[j-1].Text == ")" || ts[j-1].Text == "]")
		}
		if i > 0 && (t.Kind != javasrc.TokPunct && ts[i-1].Kind != javasrc.TokPunct || binary(i) || binary(i-1)) {
			b.WriteByte(' ')
		}
		b.WriteString(t.Text)
	}
	return b.String()
}
