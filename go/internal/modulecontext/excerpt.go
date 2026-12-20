package modulecontext

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/niagara-tools/go/internal/livedoctrine"
)

// find returns the 1-based line of the first line starting with (a heading) or holding anchor, and its excerpt: the
// section to the next heading for a heading anchor, span lines otherwise (from shortly before anchor when it lies
// past the cut), at most maxExcerpt bytes; clipped tells whether it was cut.
func find(b []byte, anchor string, span int) (int, string, bool) {
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		if strings.HasPrefix(anchor, "#") && !strings.HasPrefix(l, anchor) || !strings.Contains(l, anchor) {
			continue
		}
		end := min(i+max(span, 1), len(lines))
		for strings.HasPrefix(anchor, "#") && end < len(lines) && !strings.HasPrefix(lines[end], "#") {
			end++
		}
		text, cut := strings.TrimRight(strings.Join(lines[i:end], "\n"), "\n"), false
		if at := strings.Index(text, anchor); at+len(anchor) > maxExcerpt {
			start := at - 120
			for !utf8.RuneStart(text[start]) {
				start++
			}
			text, cut = text[start:], true
		}
		return i + 1, clip(text, maxExcerpt), cut || len(text) > maxExcerpt
	}
	return 0, "", false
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
