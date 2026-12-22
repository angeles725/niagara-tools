package citeparse

import (
	"strings"
)

// maxWrap is how many following lines a tag may wrap over before it counts as unterminated.
const maxWrap = 3

// Card returns every evidence pointer of a card, in line order. Lines inside ``` fences are skipped.
func Card(text string) []Pointer {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	fenced := fences(lines)
	sc := &scan{lines: lines, fenced: fenced, masked: append([]string(nil), lines...), aliases: aliases(lines, fenced)}
	var out []Pointer
	for i := range lines {
		if fenced[i] {
			continue
		}
		out = append(out, sc.tags(i)...)
		out = append(out, sc.inline(i)...)
	}
	for i := range out {
		refine(&out[i])
	}
	return out
}

func fences(lines []string) []bool {
	f := make([]bool, len(lines))
	in := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			f[i], in = true, !in
			continue
		}
		f[i] = in
	}
	return f
}

type scan struct {
	lines, masked []string
	fenced        []bool
	aliases       map[string]string
}

// tags reads the tags that start on line i and blanks them in masked, so inline scanning skips them.
func (sc *scan) tags(i int) []Pointer {
	var out []Pointer
	for {
		l := sc.masked[i]
		at, deferred := strings.Index(l, "[ev:"), false
		if d := strings.Index(l, "[deferred:"); d >= 0 && (at < 0 || d < at) {
			at, deferred = d, true
		}
		if at < 0 {
			return out
		}
		if end := spanEnd(l, at); end > 0 && !strings.Contains(l[at:end], "]") {
			sc.masked[i] = l[:at] + strings.Repeat(" ", end-at) + l[end:] // literal code, not a tag
			continue
		}
		open := len("[ev:")
		if deferred {
			open = len("[deferred:")
		}
		body, ok := sc.body(i, at+open)
		if !ok {
			sc.masked[i] = l[:at]
			out = append(out, Pointer{Line: i + 1, Kind: Unparsed, Target: strings.TrimSpace(l[at:]), Raw: l[at:],
				Notes: []string{"unterminated tag"}, Deferred: deferred, Unterminated: true})
			continue
		}
		for _, p := range Clauses(body, sc.aliases) {
			p.Line, p.Deferred, p.Evidence = i+1, deferred, !deferred
			out = append(out, p)
		}
	}
}

// spanEnd is where the code span holding column at closes on line l (0 when at is outside a span, or the
// span runs on to the next line).
func spanEnd(l string, at int) int {
	if strings.Count(l[:at], "`")%2 == 0 {
		return 0
	}
	if end := strings.IndexByte(l[at:], '`'); end >= 0 {
		return at + end
	}
	return 0
}

// body returns the tag text after the opener at line i column col up to its `]`, joining wrapped lines
// (up to maxWrap, never across a blank or fenced line), and blanks what it read.
func (sc *scan) body(i, col int) (string, bool) {
	text := sc.masked[i][col:]
	if end := strings.IndexByte(text, ']'); end >= 0 {
		sc.masked[i] = sc.masked[i][:col-1] + strings.Repeat(" ", end+2) + text[end+1:]
		return text[:end], true
	}
	for j := i + 1; j < len(sc.lines) && j <= i+maxWrap; j++ {
		if sc.fenced[j] || strings.TrimSpace(sc.masked[j]) == "" {
			break
		}
		if end := strings.IndexByte(sc.masked[j], ']'); end >= 0 {
			text += " " + strings.TrimSpace(sc.masked[j][:end])
			sc.masked[i] = sc.masked[i][:col-1]
			for k := i + 1; k < j; k++ {
				sc.masked[k] = ""
			}
			sc.masked[j] = strings.Repeat(" ", end+1) + sc.masked[j][end+1:]
			return text, true
		}
		text += " " + strings.TrimSpace(sc.masked[j])
	}
	return "", false
}
