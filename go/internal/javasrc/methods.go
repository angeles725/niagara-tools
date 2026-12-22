package javasrc

import (
	"regexp"
	"strings"
)

// Method is one method body: Start is the line of its opening brace, End the line where it closes
// (equal for a one-liner). Lines are 1-based.
type Method struct {
	Name       string
	Start, End int
}

const ident = `[A-Za-z_][A-Za-z0-9_<>\[\]]*`

var (
	signature = regexp.MustCompile(ident + `[[:space:]]*\([^)]*\)[[:space:]]*(throws[^{]*)?\{`)
	call      = regexp.MustCompile(ident + `[[:space:]]*\(`)
	leadIdent = regexp.MustCompile(`^` + ident)
	keyword   = regexp.MustCompile(`^(if|for|while|switch|catch|try|else|do|new)$`)
	typeOrKw  = regexp.MustCompile(`^(if|for|while|switch|catch|try|else|do|new|class|interface|enum)$`)
	accessor  = regexp.MustCompile(`^(get|set|is)[A-Z_]`)
	// the last line of a wrapped signature: a ")" with no "(" before it, or a throws clause, then the "{"
	wrappedEnd = regexp.MustCompile(`^[^(]*\)[[:space:]]*(throws[^{]*)?\{|^[[:space:]]*throws[^{(]*\{`)
)

// space is awk's [[:space:]] in the C locale.
const space = " \t\n\v\f\r"

// backScanLines is how many lines above a lone "{" the signature search looks.
const backScanLines = 20

// Methods finds the method bodies in already-stripped lines (the output of Strip).
func Methods(stripped []string) []Method { return bodies(stripped, false) }

// Scopes is Methods plus every lambda body opened outside a method (a field initializer such as
// `Runnable r = () -> {`, its "->" on the line of the "{" or the line before), named "lambda": the
// bodies a statement can belong to, in source order and never nested. A lambda inside a method belongs to
// that method's body, as the locals it captures do. Unlike Methods, a body still open at the end of the
// file (unbalanced braces) is a scope that runs to the last line, so a statement in it keeps its scope.
func Scopes(stripped []string) []Method { return bodies(stripped, true) }

// Enclosing is the scope holding 1-based line, ok false when no scope holds it.
func Enclosing(scopes []Method, line int) (m Method, ok bool) {
	for _, m := range scopes {
		if m.Start <= line && line <= m.End {
			return m, true
		}
	}
	return Method{}, false
}

// lambdaOpen reports whether the body opening on line i (0-based) is a lambda's: "->" on that line, or
// a lone "{" right after a line ending in "->".
func lambdaOpen(stripped []string, i int) bool {
	if strings.Contains(stripped[i], "->") {
		return true
	}
	return i > 0 && strings.Trim(stripped[i], space) == "{" && strings.HasSuffix(strings.TrimRight(stripped[i-1], space), "->")
}

// bodies scans the method bodies, and the lambda bodies opened outside a method when lambdas is set.
func bodies(stripped []string, lambdas bool) []Method {
	var (
		methods        []Method
		depth          int
		inText, inBody bool
		bodyDepth      int
		cur            Method
	)
	for i, ln := range stripped {
		oldDepth := depth
		var peak int
		var opened map[int]int
		depth, peak, opened, inText = braces(ln, depth, inText)
		if !inBody && peak > oldDepth && peak >= 2 {
			name, brace := methodName(stripped, i)
			if name != "" && depth <= oldDepth && accessor.MatchString(name) {
				name = ""
			}
			if name == "" && lambdas && lambdaOpen(stripped, i) {
				arrow := max(strings.Index(ln, "->"), 0) // -1 on a lone "{" after a "->" line
				name, brace = "lambda", arrow+strings.IndexByte(ln[arrow:], '{')
			}
			if name != "" {
				// The body is the block of the brace that opens it, not the deepest block of the line:
				// `void x() { if (a) {` ends where x's brace closes.
				bd, ok := opened[brace]
				if !ok {
					bd = peak
				}
				inBody, bodyDepth, cur = true, bd, Method{Name: name, Start: i + 1}
			}
		}
		if inBody && depth < bodyDepth {
			cur.End = i + 1
			methods = append(methods, cur)
			inBody = false
		}
	}
	if inBody && lambdas { // Scopes: a body still open at the end of the file (unbalanced) runs to it
		cur.End = len(stripped)
		methods = append(methods, cur)
	}
	return methods
}

// braces counts the code braces of one line, literals skipped, from the depth and text-block state it starts in:
// the depth and state it ends in, the peak depth, and the depth each "{" opens, by its byte index.
func braces(ln string, depth int, inText bool) (end, peak int, opened map[int]int, stillText bool) {
	peak, opened = depth, map[int]int{}
	var quote byte
	for j := 0; j < len(ln); j++ {
		c := ln[j]
		switch {
		case inText:
			if c == '\\' {
				j++
			} else if strings.HasPrefix(ln[j:], textBlock) {
				inText = false
				j += 2
			}
		case quote != 0:
			if c == '\\' {
				j++
			} else if c == quote {
				quote = 0
			}
		case strings.HasPrefix(ln[j:], textBlock):
			inText = true
			j += 2
		case c == '"' || c == '\'':
			quote = c
		case c == '{':
			depth++
			peak = max(peak, depth)
			opened[j] = depth
		case c == '}':
			depth--
		}
	}
	return depth, peak, opened, inText
}

// methodName names the method opening on line i (0-based), or returns "", and the byte index of the "{"
// that opens its body on that line.
func methodName(stripped []string, i int) (string, int) {
	ln := stripped[i]
	// The '(' checks only skip regexp work on lines that cannot match.
	if strings.Contains(ln, "(") {
		if loc := signature.FindStringIndex(ln); loc != nil {
			if name := leadIdent.FindString(ln[loc[0]:]); !keyword.MatchString(name) {
				return name, loc[1] - 1
			}
			return "", 0
		}
	}
	// A lone "{" (awk: the line is "{" once all whitespace is removed), or the ") {" end of a signature
	// wrapped over several lines: the name is on the line above that opened the parameter list.
	if strings.Trim(ln, space) != "{" && !wrappedEnd.MatchString(ln) {
		return "", 0
	}
	brace := strings.IndexByte(ln, '{')
	for k := i - 1; k >= 0 && k >= i-backScanLines; k-- {
		lk := stripped[k]
		if strings.HasPrefix(strings.TrimLeft(lk, space), "@") {
			break
		}
		if strings.HasSuffix(strings.TrimRight(lk, space), ";") || strings.Contains(lk, "{") {
			break
		}
		if !strings.Contains(lk, "(") {
			continue
		}
		if loc := call.FindStringIndex(lk); loc != nil {
			if name := leadIdent.FindString(lk[loc[0]:]); !typeOrKw.MatchString(name) {
				return name, brace
			}
		}
	}
	return "", 0
}
