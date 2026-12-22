// Package javasrc is a small Java source scanner: it blanks comments and finds method bodies by
// brace depth. It is the Go port of the kit's retired awk lib toolbelt/lib/method-boundary.sh (mb_strip +
// mb_parse) and keeps its results; while the lib existed both ran on the same inputs and agreed byte for
// byte, and the package's own cases are now the reference.
//
// Semantics carried over from the awk lib (its invariants I1-I6):
//   - Strip blanks // and /* */ comments, carries block-comment and text-block state across lines and
//     keeps line numbers. "..." strings and '...' chars (\ escapes honoured) and """...""" text blocks
//     are copied as-is, contents included. An unterminated "..."/'...' ends at its line end.
//   - Methods ignores braces inside literals (I6), opens a method on a line whose peak depth rises to 2
//     or more (I1), names it from a single-line signature or, for a brace alone on its line, from a
//     backward scan that stops at an annotation, a prior statement or a prior block (I2), never names
//     if/for/while/switch/catch/try/else/do/new (I3) and skips one-liner get/set/is accessors (I4).
//   - Declared differences from mb_parse (2026-10-24): a method's body is the block of the brace that opens
//     it, not the deepest block its first line opens (`void x() { if (a) {` ends where x's brace closes; mb_parse
//     ended it with the if); and the same backward scan also names a signature
//     wrapped over several lines whose last line holds ") {" (`void m(int a,` / `    int b) {`); mb_parse
//     missed that method, a false negative for every method-scoped lint.
//
// Scanning is byte-wise: every character the rules test is ASCII, so multi-byte UTF-8 text passes
// through unchanged, as it does in awk.
package javasrc

import (
	"bufio"
	"io"
	"strings"
)

// EndState is the lexical state Strip ends in; callers may treat non-Closed as "boundaries not trusted".
type EndState int

const (
	Closed        EndState = iota // every comment and text block is closed
	OpenComment                   // the input ends inside /* */
	OpenTextBlock                 // the input ends inside a """ text block
)

// Lines splits r into lines like awk's default records: on "\n", keeping any "\r", and with no
// empty last line after a final "\n".
func Lines(r io.Reader) ([]string, error) {
	var lines []string
	br := bufio.NewReader(r)
	for {
		ln, err := br.ReadString('\n')
		if len(ln) > 0 {
			lines = append(lines, strings.TrimSuffix(ln, "\n"))
		}
		if err == io.EOF {
			return lines, nil
		}
		if err != nil {
			return lines, err
		}
	}
}

const textBlock = `"""`

// Strip returns the lines with comments blanked (literal text kept) and the state the input ends in.
func Strip(lines []string) ([]string, EndState) {
	code, _, state := StripComments(lines)
	return code, state
}

// StripComments is Strip that also returns each line's comment text, delimiters included ("// why", "/* x */",
// "   more */" for the tail of a block comment): the bytes Strip drops, in order. A comment marker inside a
// literal is code, as in Strip.
func StripComments(lines []string) (code, comments []string, state EndState) {
	code, comments = make([]string, len(lines)), make([]string, len(lines))
	var st stripper
	for i, ln := range lines {
		code[i], comments[i] = st.line(ln)
	}
	state = Closed
	if st.inComment {
		state = OpenComment
	} else if st.inText {
		state = OpenTextBlock
	}
	return code, comments, state
}

// stripper is the state StripComments carries from one line to the next.
type stripper struct {
	inComment, inText bool
	code, comment     strings.Builder
}

// line splits one line into its code and its comment text.
func (st *stripper) line(ln string) (code, comment string) {
	b, c := &st.code, &st.comment
	b.Reset()
	c.Reset()
	var quote byte
scan:
	for j := 0; j < len(ln); {
		rest := ln[j:]
		switch {
		case st.inComment:
			j += st.commentStep(rest)
		case (st.inText || quote != 0) && ln[j] == '\\':
			b.WriteString(rest[:min(2, len(rest))])
			j += 2
		case st.inText:
			if strings.HasPrefix(rest, textBlock) {
				b.WriteString(textBlock)
				st.inText = false
				j += 3
			} else {
				b.WriteByte(ln[j])
				j++
			}
		case quote != 0:
			if ln[j] == quote {
				quote = 0
			}
			b.WriteByte(ln[j])
			j++
		case strings.HasPrefix(rest, textBlock):
			b.WriteString(textBlock)
			st.inText = true
			j += 3
		case strings.HasPrefix(rest, "/*"):
			c.WriteString("/*")
			st.inComment = true
			j += 2
		case strings.HasPrefix(rest, "//"):
			c.WriteString(rest)
			break scan
		default:
			if ln[j] == '"' || ln[j] == '\'' {
				quote = ln[j]
			}
			b.WriteByte(ln[j])
			j++
		}
	}
	return b.String(), c.String()
}

// commentStep reads one step inside a block comment and returns the bytes it took.
func (st *stripper) commentStep(rest string) int {
	if strings.HasPrefix(rest, "*/") {
		st.comment.WriteString("*/")
		st.inComment = false
		return 2
	}
	st.comment.WriteByte(rest[0])
	return 1
}
