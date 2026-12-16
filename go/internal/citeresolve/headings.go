package citeresolve

import (
	"regexp"
	"strings"
)

// headingMatcher matches a kit heading by number (`## 2. Software`, `### 2.2 Go`, `## 1 · How`) or by
// title (a heading or the bold lead of a bullet): the title's words and the heading's words (each cut at its first `—`, `(`, `[`, `:` or backtick,
// numbering dropped) agree until one of them ends, so a title that runs on into prose still matches.
func headingMatcher(s string) func(string) bool {
	tw := titleWords(s)
	return func(l string) bool {
		h, ok := headingText(l)
		if numeric.MatchString(s) {
			return ok && numbered(h, s)
		}
		if !ok {
			if h, ok = boldBullet(l); !ok {
				return false
			}
		}
		hw := titleWords(h)
		n := 0
		for n < len(tw) && n < len(hw) && tw[n] == hw[n] {
			n++
		}
		return n > 0 && (n == len(tw) || n == len(hw))
	}
}

var boldLead = regexp.MustCompile(`^\s*[-*]\s+\*\*([^*]+)\*\*`)

// boldBullet is the bold lead of a `- **Title:** text` bullet, which kit cards cite like a heading.
func boldBullet(l string) (string, bool) {
	m := boldLead.FindStringSubmatch(l)
	if m == nil {
		return "", false
	}
	return m[1], true
}

var titleCut = regexp.MustCompile("\\s[—–]\\s|\\(|\\[|:\\s|`")

// titleWords lowercases the words of a title up to its first cut, numbering and punctuation dropped. A
// title that opens with a code span (`module-include.xml` vs …) keeps that span's text as its first word.
func titleWords(s string) []string {
	s = unwrapLeadingCode(s)
	if loc := titleCut.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	var out []string
	for _, w := range strings.Fields(strings.ToLower(s)) {
		if w = strings.Trim(w, "\"'*,.;:·"); w != "" && !(len(out) == 0 && numeric.MatchString(w)) {
			out = append(out, w)
		}
	}
	return out
}

// unwrapLeadingCode drops the backticks of a code span that opens s, so the backtick cut of titleWords
// ends the title after it, not before it.
func unwrapLeadingCode(s string) string {
	rest, ok := strings.CutPrefix(strings.TrimSpace(s), "`")
	if !ok {
		return s
	}
	if code, after, closed := strings.Cut(rest, "`"); closed {
		return code + after
	}
	return s
}
