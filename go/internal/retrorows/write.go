package retrorows

import (
	"fmt"
	"strings"
)

// AppendIssue appends " #N" to the delta cell of the row on the given 1-based line and returns the new text. The line
// count, the other cells and a CRLF ending stay as they are. A row that already carries the same number is a no-op; a
// line that is not a delta row, or a row that carries another number, is an error.
func AppendIssue(data string, line, n int) (string, error) {
	lines := strings.Split(data, "\n")
	if line < 1 || line > len(lines) {
		return "", fmt.Errorf("line %d is outside the retro", line)
	}
	var row *Row
	for _, r := range Parse(data) {
		if r.Line == line {
			r := r
			row = &r
		}
	}
	if row == nil {
		return "", fmt.Errorf("line %d is not a delta row", line)
	}
	if row.Issue == n {
		return data, nil
	}
	if row.Issue != 0 {
		return "", fmt.Errorf("delta %s already carries #%d, not #%d", row.ID, row.Issue, n)
	}
	raw := lines[line-1]
	cr := ""
	if strings.HasSuffix(raw, "\r") {
		raw, cr = strings.TrimSuffix(raw, "\r"), "\r"
	}
	// the delta cell lies between the pipes that Parse split on: the row starts with "|" (a row Parse took does)
	indent := len(raw) - len(strings.TrimLeft(raw, " \t"))
	pipes := cellPipes(raw, !row.plain)
	if len(pipes) <= row.col || pipes[0] != indent {
		return "", fmt.Errorf("line %d has no delta cell", line)
	}
	from, to := pipes[row.col]+1, len(raw)
	tail := ""
	if row.col+1 < len(pipes) {
		to, tail = pipes[row.col+1], " "+raw[pipes[row.col+1]:]
	}
	lines[line-1] = raw[:from] + strings.TrimRight(raw[from:to], " ") + fmt.Sprintf(" #%d", n) + tail + cr
	return strings.Join(lines, "\n"), nil
}

// cellPipes returns the byte offsets of the pipes of a table row that separate its cells. A pipe does not separate when
// it is escaped (`\|`) or, with spans, when it sits inside an inline code span: a run of N backticks opens a span that
// the next run of exactly N backticks closes, and a run with no closing run is plain text. This is the one splitter of
// the package: Parse reads the cells with it and AppendIssue finds the delta cell with it, so both see the same cells.
func cellPipes(line string, spans bool) []int {
	var pipes []int
	for i := 0; i < len(line); {
		switch line[i] {
		case '\\':
			if i+1 < len(line) && line[i+1] == '|' {
				i++
			}
			i++
		case '`':
			n := tickRun(line, i)
			if end := closingRun(line, i+n, n); spans && end >= 0 {
				i = end
			} else {
				i += n
			}
		case '|':
			pipes = append(pipes, i)
			i++
		default:
			i++
		}
	}
	return pipes
}

// tickRun is the length of the backtick run that starts at line[i].
func tickRun(line string, i int) int {
	n := 0
	for i+n < len(line) && line[i+n] == '`' {
		n++
	}
	return n
}

// closingRun returns the offset just past the first run of exactly n backticks at or after from, or -1.
func closingRun(line string, from, n int) int {
	for i := from; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		k := tickRun(line, i)
		if k == n {
			return i + k
		}
		i += k
	}
	return -1
}
