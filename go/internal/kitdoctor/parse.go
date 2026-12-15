package kitdoctor

import (
	"fmt"
	"path/filepath"
	"strings"
)

const maxDetail = 300

// script runs a kit script through bash (so a stub need not be executable) and captures its output.
func (h Host) script(rel string, args ...string) Result {
	argv := append([]string{"bash", filepath.Join(h.Kit, rel)}, args...)
	return h.Run(argv, h.Timeout, true)
}

// clean is s on one line, without control characters, cut to maxDetail.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > maxDetail {
		s = s[:maxDetail] + "…"
	}
	return s
}

// statusRows is the rows of a check script's output whose first word is one of statuses, as the text after
// that word, in output order.
func statusRows(out string, statuses ...string) []string {
	var rows []string
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		for _, s := range statuses {
			if f[0] == s {
				rows = append(rows, strings.Join(f[1:], " "))
			}
		}
	}
	return rows
}

// didNotRun is the FAIL row of a script that timed out, was not found or ended with an exit the check does
// not define: nothing was compared, so it is never a pass.
func didNotRun(id, check, script string, r Result) Row {
	why := fmt.Sprintf("exit %d", r.Exit)
	if r.Err != nil {
		why = r.Err.Error()
	}
	detail := script + " could not run (" + why + ")"
	if first := strings.SplitN(strings.TrimSpace(r.Out), "\n", 2)[0]; first != "" && r.Err == nil {
		detail += ": " + first
	}
	return Row{ID: id, Check: check, Status: Fail, Detail: clean(detail), Fix: "run " + script + " by hand to see why"}
}
