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
