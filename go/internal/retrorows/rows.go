// Package retrorows reads the delta rows of a retro: the table rows under a "delta" heading, whatever column layout
// the retro uses (kit retros: `| Δ | Delta | Target file / § | Token |`; research retros: `| # | Proposed change |
// Target | Evidence | Type | Priority |`). It also classifies a row as mcp-n4 or build-n4-module work and writes a
// GitHub issue number back onto a kit retro's row. Shared by retro-issues and the fold audit.
package retrorows

import (
	"regexp"
	"strconv"
	"strings"
)

// Row is one delta row of a retro.
type Row struct {
	Line     int    // 1-based line of the row in the retro
	ID       string // normalised: "Δ" + the id cell without its own Δ ("Δ1", "ΔB2")
	Text     string // the delta cell, without a trailing "#N"
	Target   string // the target column ("" when the table has none)
	Evidence string // the evidence (or token) column
	Heading  string // the heading of the section the row sits in
	Issue    int    // the trailing "#N" of the delta cell: the GitHub issue that tracks the row (0 = none)
	col      int    // the column of the delta cell, for AppendIssue
	plain    bool   // the row was split without code spans (see splitCells), for AppendIssue
	Done     string // APPLIED, DISMISSED, SHIPPED, REJECTED, FOLDED or PARKED when the delta text starts with it
}

var (
	idRe       = regexp.MustCompile(`^Δ?([A-Za-z]{0,2}[0-9]+)$`)
	headingRe  = regexp.MustCompile(`^#{2,6} +(.*)$`)
	deltaHead  = regexp.MustCompile(`(?i)delta`)
	notDelta   = regexp.MustCompile(`(?i)\b(not (a )?(kit )?delta|no delta|already|reinforced|rationale|verdict|summary|run quality|state, not)`)
	sepCell    = regexp.MustCompile(`^:?-+:?$`)
	trailIssue = regexp.MustCompile(`\s+#([0-9]+)\s*$`)
	changeHead = regexp.MustCompile(`\b(delta|change|proposal|proposed)\b`)
	doneRe     = regexp.MustCompile(`^\**(APPLIED|DISMISSED|SHIPPED|REJECTED|FOLDED|PARKED)\b`)
	leadDateRe = regexp.MustCompile(`^\s*\d{4}-\d{2}-\d{2}`)
	openRe     = regexp.MustCompile(`^\**(OPEN|DEFERRED|PARTLY APPLIED)(?:$|[^A-Za-z0-9_-])`)
)

// OpenMark says a delta is still open although its retro is folded: "OPEN", "DEFERRED" or "PARTLY APPLIED" when the
// delta text starts with it (a bold lead is fine, a longer word like "OPENED" or "OPEN-ended" is not), else "". Done
// (APPLIED, DISMISSED...) never reads a "PARTLY APPLIED" row as applied: the text starts with PARTLY.
func OpenMark(text string) string {
	if m := openRe.FindStringSubmatch(strings.TrimSpace(text)); m != nil {
		return m[1]
	}
	return ""
}

// WithoutOpenLead drops the open-status lead OpenMark reads (the mark, an optional date, an optional parenthesised
// note, bold and the separating punctuation), so an issue title starts with the change itself. A text with no lead,
// or nothing after it, is returned trimmed.
func WithoutOpenLead(text string) string {
	t := strings.TrimSpace(text)
	m := OpenMark(t)
	if m == "" {
		return t
	}
	r := strings.TrimLeft(t, "*")[len(m):]
	r = strings.TrimSpace(leadDateRe.ReplaceAllString(r, ""))
	if strings.HasPrefix(r, "(") {
		depth := 0
		for i, c := range r {
			if c == '(' {
				depth++
			} else if c == ')' {
				if depth--; depth == 0 {
					r = r[i+1:]
					break
				}
			}
		}
	}
	r = strings.TrimLeft(r, "*.:;- \t")
	if r == "" {
		return t
	}
	return r
}

// splitCells splits a table row on its separating pipes (see cellPipes), trimmed, without the outer pipes; an escaped
// pipe reads as a plain "|". width is the cell count of the table's header (0 = unknown): a stray backtick can pair
// across two cells and swallow the pipe between them, so when the code-span reading gives a row of another width than
// the header and the escape-only reading gives the header's width, the escape-only reading is the right one. spans
// reports which reading was used (AppendIssue must find the same cells).
func splitCells(line string, width int) (cells []string, spans bool) {
	line = strings.TrimSpace(strings.TrimRight(line, "\r"))
	cells = cutCells(line, cellPipes(line, true))
	if plain := cutCells(line, cellPipes(line, false)); width > 0 && len(cells) != width && len(plain) == width {
		return plain, false
	}
	return cells, true
}

// cutCells cuts a trimmed row at its separating pipes and trims the cells.
func cutCells(line string, pipes []int) []string {
	var cells []string
	start := 0
	for _, p := range pipes {
		cells = append(cells, line[start:p])
		start = p + 1
	}
	cells = append(cells, line[start:])
	if len(pipes) > 0 && pipes[0] == 0 {
		cells = cells[1:]
	}
	if len(cells) > 1 && pipes[len(pipes)-1] == len(line)-1 {
		cells = cells[:len(cells)-1]
	}
	for i, c := range cells {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(c, `\|`, "|"))
	}
	return cells
}

// Parse returns the delta rows of a retro, in file order. Only tables under a heading that names deltas count (not
// "Not a kit delta", "Already covered", "Summary"…).
func Parse(data string) []Row {
	var rows []Row
	heading, in := "", false
	target, evidence, text, status := -1, -1, 1, -1
	started, width := false, 0
	for i, line := range strings.Split(data, "\n") {
		if m := headingRe.FindStringSubmatch(strings.TrimRight(line, "\r")); m != nil {
			heading = strings.TrimSpace(m[1])
			in = deltaHead.MatchString(heading) && !notDelta.MatchString(heading)
			started = false
			continue
		}
		if !in {
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			started = false
			continue
		}
		w := width
		if !started {
			w = 0 // the header row has no header to compare with
		}
		cells, spans := splitCells(line, w)
		if !started {
			width = len(cells)
			started, target, evidence, text, status = true, -1, -1, 1, -1
			found := false
			for j, h := range cells {
				h = strings.ToLower(h)
				switch {
				case strings.Contains(h, "target"):
					target = j
				case strings.Contains(h, "evidence") || strings.Contains(h, "token"):
					evidence = j
				case strings.Contains(h, "status"):
					status = j
				case j > 0 && !found && changeHead.MatchString(h):
					text, found = j, true // the change is read by its header, not by position
				}
			}
			continue
		}
		m := idRe.FindStringSubmatch(cells[0])
		if m == nil || len(cells) <= text {
			continue
		}
		r := Row{Line: i + 1, ID: "Δ" + m[1], Text: cells[text], Heading: heading, col: text, plain: !spans}
		if mi := trailIssue.FindStringSubmatchIndex(r.Text); mi != nil {
			r.Issue, _ = strconv.Atoi(r.Text[mi[2]:mi[3]])
			r.Text = strings.TrimSpace(r.Text[:mi[0]])
		}
		if d := doneRe.FindStringSubmatch(r.Text); d != nil {
			r.Done = d[1]
		} else if d := doneRe.FindStringSubmatch(cell(cells, status)); d != nil {
			r.Done = d[1]
		}
		r.Target, r.Evidence = cell(cells, target), cell(cells, evidence)
		rows = append(rows, r)
	}
	return rows
}

func cell(cells []string, i int) string {
	if i < 0 || i >= len(cells) {
		return ""
	}
	return cells[i]
}

// Stem is the retro file name without its directory, its leading YYYY-MM-DD- and its .md.
func Stem(path string) string {
	name := path[strings.LastIndex(path, "/")+1:]
	name = strings.TrimSuffix(name, ".md")
	if len(name) > 11 && name[4] == '-' && name[7] == '-' && name[10] == '-' {
		return name[11:]
	}
	return name
}
