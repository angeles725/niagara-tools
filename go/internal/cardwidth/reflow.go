package cardwidth

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	itemPrefix = regexp.MustCompile(`^ *(?:(?:[-+*]|[0-9]{1,9}[.)]) +)?`)
	fenceStart = regexp.MustCompile("^(`{3,}|~{3,})")
	rawHTML    = regexp.MustCompile(`(?i)^<(pre|script|style|textarea)(?:\s|>|$)`)
	underline  = regexp.MustCompile(`^(?:=+|-+)$`)
	// A nested item needs another indent. A run of punctuation on its own
	// could become a horizontal rule or a Setext underline after a split.
	ambiguousLead = regexp.MustCompile(`^(?:[=_*-]+|\+|[0-9]{1,9}[.)])(?: |$)`)
)

// reflow never joins lines. In particular, retain the original line ending and
// any hard break on the final fragment of each line.
func reflow(text string) string {
	lines := strings.Split(text, "\n")
	// A Setext title can occupy several lines before its underline.
	title := make([]bool, len(lines))
	protect := false
	for i := len(lines) - 1; i >= 0; i-- {
		t := strings.TrimSpace(lines[i])
		protect = t != "" && (protect || underline.MatchString(t))
		title[i] = protect
	}
	var fence, until string
	var inset int
	var uncertain bool
	for i, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")
		trim := strings.TrimSpace(line)
		prefix := itemPrefix.FindString(line)
		body := line[len(prefix):]
		switch {
		case fence != "":
			left := strings.TrimLeft(line, " ")
			if len(line)-len(left) <= inset+3 && strings.HasPrefix(left, fence) && strings.Trim(trim, fence[:1]) == "" {
				fence = ""
			}
		case until != "":
			if strings.Contains(strings.ToLower(line), until) {
				until = ""
			}
		case trim == "":
			uncertain = false
		case fenceStart.MatchString(body):
			fence = fenceStart.FindString(body)
			inset = len(prefix)
			if inset <= 3 && strings.TrimSpace(prefix) == "" {
				inset = 0 // ordinary fence, not a list item
			}
		case strings.Contains(line, "<!--"):
			if strings.LastIndex(line, "<!--") > strings.LastIndex(line, "-->") {
				until = "-->"
			}
		case rawHTML.MatchString(body):
			end := "</" + strings.ToLower(rawHTML.FindStringSubmatch(body)[1]) + ">"
			if !strings.Contains(strings.ToLower(body), end) {
				until = end
			}
		case strings.HasPrefix(body, "<"), strings.Contains(body, "]:"):
			uncertain = true // HTML block or reference definition with a possible title
		case uncertain, title[i], strings.HasPrefix(body, "#"), strings.HasPrefix(line, "    "):
		default:
			prose := strings.TrimRight(body, " ")
			spaces, ok := softSpaces(prose)
			if !ok {
				uncertain = true // possibly a span that continues on the next line
				continue
			}
			if strings.HasPrefix(body, ">") || ambiguousLead.MatchString(body) ||
				strings.HasSuffix(prefix, "     ") || strings.ContainsAny(line, "\t|") {
				continue
			}
			// Like Overlong, ignore a final token that alone crosses Limit.
			if len(spaces) == 0 || len(prefix)+utf8.RuneCountInString(prose[:spaces[len(spaces)-1]]) < Limit {
				continue
			}
			eol := raw[len(line):] + "\n"
			lines[i] = wrap(prefix, prose, spaces, eol) + raw[len(prefix)+len(prose):]
		}
	}
	return strings.Join(lines, "\n")
}

func wrap(prefix, body string, spaces []int, eol string) string {
	var out strings.Builder
	out.WriteString(prefix)
	indent := strings.Repeat(" ", len(prefix))
	start, last, width := 0, 0, len(prefix)
	for _, end := range append(spaces, len(body)) {
		width += utf8.RuneCountInString(body[last:end])
		if last != 0 && width > Limit {
			out.WriteString(body[start:last])
			out.WriteString(eol)
			out.WriteString(indent)
			start = last + 1
			width = len(indent) + utf8.RuneCountInString(body[start:end])
		}
		last = end
	}
	out.WriteString(body[start:])
	return out.String()
}
