// Package buildstate generates the per-change parts of the kit block of
// build-n4-module-kit/BUILD-STATE.md — `last_change:`, the `open_issues:` items and the session log
// after `last_session:` — from one fragment file per change under build-n4-module-kit/ledger.d/.
// Parallel kit PRs used to edit those same lines and conflicted on every merge; a fragment is a new
// file, so two PRs never touch the same line. [ev: retro ledger-fragments]
//
// Fragment contract (build-n4-module-kit/ledger.d/<YYYY-MM-DD>-<slug>.md, line based):
//
//	<!-- ledger: kit -->                    required, once
//	<!-- date: YYYY-MM-DD -->               required, once; equals the filename date
//	<!-- last-change-note: <text> -->       optional, once; the `# comment` of last_change
//	log: YYYY-MM-DD · <text>                exactly one (its date = the header date); one session-log line
//	open_issue: <text>                      zero or more; each becomes an `  - <text>` item
//
// Blank lines are ignored; any other line is a violation. The one archive fragment,
// 0000-archive-<label>.md, holds the ledger as it stood before fragments: any number of log lines of
// any date, kept in file order.
package buildstate

import (
	"bufio"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Fragment is one parsed ledger.d file.
type Fragment struct {
	Name, Date, Note string
	Archive          bool
	Logs, Issues     []string
}

const (
	errLedger    = "needs exactly one <!-- ledger: kit --> header"
	errDate      = "needs exactly one <!-- date: YYYY-MM-DD --> header"
	errName      = "the filename must be <date header>-<slug>.md (slug: a-z, 0-9, '.', '-') or 0000-archive-<label>.md"
	errLogCount  = "needs exactly one log: line (the archive fragment: at least one)"
	errLogDate   = "the log: line date must equal the date header"
	errLogShape  = "a log: line must read `log: YYYY-MM-DD · <text>`"
	errIssue     = "an open_issue: line needs text"
	errLine      = "not a header, log: or open_issue: line"
	errDuplicate = "header given twice"
	errStray     = "not a ledger fragment (only *.md files belong in ledger.d/)"
)

var (
	datePattern    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	logPattern     = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2}) · \S`)
	namePattern    = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2})-[a-z0-9][a-z0-9.-]*\.md$`)
	archivePattern = regexp.MustCompile(`^0000-archive-[A-Za-z0-9][A-Za-z0-9.-]*\.md$`)
)

// header returns the value of a `<!-- key: value -->` line and whether the line is one.
func header(line, key string) (string, bool) {
	rest, ok := strings.CutPrefix(line, "<!-- "+key+":")
	if !ok || !strings.HasSuffix(rest, "-->") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimSuffix(rest, "-->")), true
}

// ParseFragment parses the fragment called name. It returns the fragment, or the violation that keeps
// it out ("" = ok), or the read error that stopped it (never reported as a violation).
func ParseFragment(name string, r io.Reader) (Fragment, string, error) {
	f := Fragment{Name: name, Archive: archivePattern.MatchString(name)}
	var ledger string
	seen := map[string]bool{}
	br := bufio.NewReader(r)
	for n := 1; ; n++ {
		line, err := br.ReadString('\n')
		if err != nil && err != io.EOF {
			return Fragment{}, "", err
		}
		if line == "" && err == io.EOF {
			break
		}
		line = strings.TrimSuffix(line, "\n")
		if strings.TrimSpace(line) == "" && !strings.Contains(line, "\r") {
			continue
		}
		if v := f.readLine(line, &ledger, seen); v != "" {
			return Fragment{}, "line " + strconv.Itoa(n) + ": " + v, nil
		}
	}
	switch {
	case ledger != "kit":
		return Fragment{}, errLedger, nil
	case !datePattern.MatchString(f.Date):
		return Fragment{}, errDate, nil
	case !f.Archive && !(namePattern.MatchString(name) && strings.HasPrefix(name, f.Date+"-")):
		return Fragment{}, errName, nil
	case len(f.Logs) == 0 || (!f.Archive && len(f.Logs) != 1):
		return Fragment{}, errLogCount, nil
	}
	if !f.Archive {
		for _, l := range f.Logs { // a log line read before the date header
			if l[:10] != f.Date {
				return Fragment{}, errLogDate, nil
			}
		}
	}
	return f, "", nil
}

// readLine adds one non-blank line to the fragment and returns its violation ("" = ok).
func (f *Fragment) readLine(line string, ledger *string, seen map[string]bool) string {
	hdr := false
	for _, key := range []string{"ledger", "date", "last-change-note"} {
		v, ok := header(line, key)
		if !ok {
			continue
		}
		if seen[key] {
			return errDuplicate
		}
		seen[key], hdr = true, true
		switch key {
		case "ledger":
			*ledger = v
		case "date":
			f.Date = v
		default:
			f.Note = v
		}
	}
	if hdr {
		return ""
	}
	if v, ok := strings.CutPrefix(line, "log: "); ok {
		m := logPattern.FindStringSubmatch(v)
		if m == nil || strings.Contains(v, "\r") {
			return errLogShape
		}
		if !f.Archive && datePattern.MatchString(f.Date) && m[1] != f.Date {
			return errLogDate
		}
		f.Logs = append(f.Logs, v)
		return ""
	}
	if v, ok := strings.CutPrefix(line, "open_issue:"); ok && !strings.Contains(v, "\r") {
		if v = strings.TrimPrefix(v, " "); strings.TrimSpace(v) == "" {
			return errIssue
		}
		f.Issues = append(f.Issues, v)
		return ""
	}
	return errLine
}
