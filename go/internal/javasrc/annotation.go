package javasrc

import (
	"regexp"
	"strings"
)

// annotationName is an annotation's name and the blanks after it, at the "@" that starts it.
var annotationName = regexp.MustCompile(`^@[A-Za-z_][A-Za-z0-9_.]*[[:space:]]*`)

// AnnotationSkip skips annotations in blanked code (see BlankLiterals) read char by char: an annotation
// is its name and, when a "(" follows the name, its balanced argument list, on one line or several.
// The zero value is outside any annotation.
type AnnotationSkip struct {
	open int // parentheses open in the argument list being skipped (0 outside one)
}

// Open reports whether an annotation's argument list is still being skipped.
func (a *AnnotationSkip) Open() bool { return a.open > 0 }

// Step reads code[k]: n is how many bytes from k the annotation consumes (0 when code[k] neither starts
// an annotation nor lies inside an open argument list) and ended reports that the annotation ends with
// them, where a reader that replaces each annotation by one blank writes it.
func (a *AnnotationSkip) Step(code string, k int) (n int, ended bool) {
	c := code[k]
	switch {
	case a.open > 0:
		if c == '(' {
			a.open++
		} else if c == ')' {
			a.open--
		}
		return 1, a.open == 0
	case c == '@':
		m := len(annotationName.FindString(code[k:]))
		if m == 0 {
			return 0, false
		}
		if k+m < len(code) && code[k+m] == '(' {
			a.open = 1
			return m + 1, false
		}
		return m, true
	}
	return 0, false
}

// Annotation is one annotation read from source lines.
type Annotation struct {
	Text   string // its lines as given, each prefixed with " " and joined
	Code   string // the same lines with comments blanked, literals kept
	Line   int    // 1-based line it opens on
	Closed bool   // false: the input ends before a "(" or with one still open
}

// Annotations returns each annotation that opens on a line starts accepts; lines may be raw or Strip
// output. starts and the parentheses are read on code only (comments blanked, literal contents masked). An
// annotation runs until a "(" was seen and the parentheses balance, and reading resumes on the next line;
// one that never closes runs to the end, and reading resumes on the line after its opening one.
func Annotations(lines []string, starts func(code string) bool) []Annotation {
	code, _ := Strip(lines)
	bare := MaskLiterals(code)
	var out []Annotation
	for i := 0; i < len(lines); i++ {
		if !starts(bare[i]) {
			continue
		}
		last, closed := balanced(bare, i)
		out = append(out, Annotation{joined(lines[i : last+1]), joined(code[i : last+1]), i + 1, closed})
		if closed {
			i = last
		}
	}
	return out
}

// balanced is the index of the line, from from on, where a "(" was seen and the parentheses balance.
func balanced(bare []string, from int) (last int, ok bool) {
	depth, seen := 0, false
	for i := from; i < len(bare); i++ {
		depth += strings.Count(bare[i], "(") - strings.Count(bare[i], ")")
		seen = seen || strings.Contains(bare[i], "(")
		if seen && depth <= 0 {
			return i, true
		}
	}
	return len(bare) - 1, false
}

func joined(lines []string) string { return " " + strings.Join(lines, " ") }

// OpensProperty reports that code opens a @NiagaraProperty annotation.
func OpensProperty(code string) bool { return strings.Contains(code, "@NiagaraProperty") }

// NiagaraProperties calls fn(text, line) for every closed @NiagaraProperty annotation of lines, with its
// Text and opening line (see Annotations).
func NiagaraProperties(lines []string, fn func(text string, line int)) {
	for _, a := range Annotations(lines, OpensProperty) {
		if a.Closed {
			fn(a.Text, a.Line)
		}
	}
}

// AnnotationStart is the index of the "@" that starts the annotation whose name is toks[i] (a qualified
// javax.x.Name walks back over its dots and package names), or -1 when no "@" starts it (`@interface Name`, a type
// reference).
func AnnotationStart(toks []Token, i int) int {
	for j := i - 1; j >= 0; j -= 2 {
		switch {
		case toks[j].Text == "@":
			return j
		case toks[j].Text != "." || j == 0 || toks[j-1].Kind != TokIdent:
			return -1
		}
	}
	return -1
}
