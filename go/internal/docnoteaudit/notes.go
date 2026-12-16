package docnoteaudit

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type note struct {
	ref   string
	terms []string
}

var (
	blockStart = regexp.MustCompile(`^(?:[-*+]|[0-9]+\.|#+)\s`)
	marker     = regexp.MustCompile(`(?i)\bnot\s+documented\s+by\s+tridium\b`)
	backticks  = regexp.MustCompile("`([^`\n]+)`")
	symbol     = regexp.MustCompile(`^@?(?:[a-zA-Z_]\w*\.)*([a-zA-Z_]\w{2,})(?:\([^()]*\))?$`)
)

// Keep wrapped notes together, but never take a symbol from the next bullet.
func guideNotes(path, text string) []note {
	var notes []note
	var block strings.Builder
	start := 1
	flush := func() {
		body := block.String()
		block.Reset()
		matches := marker.FindAllStringIndex(body, -1)
		for i, m := range matches {
			end := len(body)
			if i+1 < len(matches) {
				end = matches[i+1][0]
			}
			terms := symbols(body[m[1]:end])
			if i == 0 && len(terms) == 0 {
				// Some notes qualify the preceding claim in parentheses.
				terms = symbols(body[:m[0]])
			}
			line := start + strings.Count(body[:m[0]], "\n")
			notes = append(notes, note{fmt.Sprintf("%s:%d", path, line), terms})
		}
	}
	line := 0
	for row := range strings.Lines(text) {
		line++
		trimmed := strings.TrimSpace(row)
		if trimmed == "" || blockStart.MatchString(trimmed) {
			flush()
			start = line
		}
		block.WriteString(row)
	}
	flush()
	return notes
}

func symbols(context string) []string {
	var terms []string
	for _, span := range backticks.FindAllStringSubmatch(context, -1) {
		m := symbol.FindStringSubmatch(span[1])
		if m == nil || slices.Contains(terms, m[1]) {
			continue
		}
		switch m[1] {
		case "txt", "java", "jar", "xml", "html", "null", "true", "false":
			continue
		}
		terms = append(terms, m[1])
		if len(terms) == 4 {
			break
		}
	}
	return terms
}
