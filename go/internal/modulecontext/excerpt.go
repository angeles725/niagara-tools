package modulecontext

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/livedoctrine"
)

// find returns the 1-based line of the first line starting with (a heading) or holding anchor, and its excerpt: the
// whole section, with its deeper headings, for a heading anchor, span lines otherwise (from shortly before anchor when it lies
// past the cut), at most maxExcerpt bytes; clipped tells whether it was cut.
func find(b []byte, anchor string, span int) (int, string, bool) {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		if strings.HasPrefix(anchor, "#") && !strings.HasPrefix(l, anchor) || !strings.Contains(l, anchor) {
			continue
		}
		end := min(i+max(span, 1), len(lines))
		if depth := headingDepth(anchor); depth > 0 {
			end = sectionEnd(lines, i+1, depth)
		}
		text, cut := strings.TrimRight(strings.Join(lines[i:end], "\n"), "\n"), false
		if at := strings.Index(text, anchor); at+len(anchor) > maxExcerpt {
			start := max(at-120, 0)
			for !utf8.RuneStart(text[start]) {
				start++
			}
			text, cut = text[start:], true
		}
		return i + 1, clip(text, maxExcerpt), cut || len(text) > maxExcerpt
	}
	return 0, "", false
}

// sectionEnd is the index of the first line from i on that starts a section as high as depth, or len(lines). A line
// in a code fence is never a heading.
func sectionEnd(lines []string, i, depth int) int {
	fence := ""
	for ; i < len(lines); i++ {
		mark := fenceMark(lines[i])
		switch {
		case fence == "" && mark != "":
			fence = mark
		case fence != "" && strings.HasPrefix(mark, fence) && strings.Trim(lines[i], " \t"+fence[:1]) == "":
			fence = ""
		case fence == "":
			if d := headingDepth(lines[i]); d > 0 && d <= depth {
				return i
			}
		}
	}
	return len(lines)
}

// headingDepth is the level of a Markdown heading line, 0 for any other line.
func headingDepth(l string) int {
	rest := strings.TrimLeft(l, "#")
	if d := len(l) - len(rest); d <= 6 && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
		return d
	}
	return 0
}

// fenceMark is the run of three or more backticks or tildes that opens or closes a code fence on l, or "".
func fenceMark(l string) string {
	l = strings.TrimLeft(l, " \t")
	for _, c := range []string{"`", "~"} {
		if run := l[:len(l)-len(strings.TrimLeft(l, c))]; len(run) >= 3 {
			return run
		}
	}
	return ""
}

// grade is the evidence grade of a source: live doctrine, a generated page or a reference document.
func grade(rel string, b []byte) string {
	switch {
	case rel == buildState:
		return "historical" // a past build record, never current state or authority
	case livedoctrine.Is(rel):
		return "live-doctrine"
	case bytes.HasPrefix(b, []byte("<!-- GENERATED")):
		return "generated"
	}
	return "reference"
}

// clip cuts s to at most n bytes on a rune boundary.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func appendOnce(l []string, s string) []string {
	for _, x := range l {
		if x == s {
			return l
		}
	}
	return append(l, s)
}
