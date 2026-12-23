package servlet

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/servletwriteguard"
)

// permissionCall are the calls that test a permission: one of them before a helper call protects the helper's writes.
var permissionCall = regexp.MustCompile(`^(getPermissions|getPermissionsFor|check|checkWrite|checkInvoke|checkCanWrite|` +
	`canWrite|canInvoke|requireTargetWrite|has(Operator|Admin)(Write|Invoke))$`)

// handlerNames are the method names the handler expression matches.
var handlerNames = []string{"doGet", "doPost", "service"}

// scan is what the per-handler rows read: the lines with literal contents removed, their tokens and methods, and the writes.
type scan struct {
	lines  []string
	toks   []javasrc.Token
	decls  []javasrc.Decl
	writes []servletwriteguard.Write
}

// helperRow is the row of one check for the handler on 0-based line at, from the private methods it calls (one level):
// ok false when none of them has it. The row stays on the handler and names both.
func (s scan) helperRow(check string, at int) (lint.Finding, bool) {
	from := slices.IndexFunc(s.decls, func(d javasrc.Decl) bool { return d.Line == at && slices.Contains(handlerNames, d.Name) })
	if from < 0 {
		return lint.Finding{}, false
	}
	calls := linescan.Helpers(s.toks, s.decls, from)
	if check == "auth" {
		calls = linescan.Unchecked(s.toks, s.decls, from, func(k int) bool {
			return k+1 < len(s.toks) && s.toks[k+1].Text == "(" && permissionCall.MatchString(s.toks[k].Text)
		})
	}
	for _, h := range calls {
		d := s.decls[h.Decl]
		if slices.Contains(handlerNames, d.Name) {
			continue
		}
		first, last := d.Line, s.toks[d.Body[1]].Line
		body := strings.Join(s.lines[first:last+1], " ")
		where := d.Name + "(), called from " + s.decls[from].Name + "()"
		row := lint.Finding{Check: check, Severity: lint.Unset, Line: at + 1}
		switch check {
		case "auth":
			for _, w := range s.writes {
				if w.Line > first && w.Line <= last+1 && !w.Target && !w.User {
					row.Severity = lint.Fail
					row.Msg = msgAuth + fmt.Sprintf(" (the write is in %s(), line %d, called from %s())", d.Name, w.Line, s.decls[from].Name)
					return row, true
				}
			}
		case "unbounded-set":
			before := strings.Join(s.lines[at:s.toks[h.At].Line+1], " ")
			if typedSet.MatchString(body) && !clamp.MatchString(body) && !clamp.MatchString(before) {
				row.Msg = "typed set* in " + where + ", without MIN/MAX facet enforcement"
				return row, true
			}
		case "log-in-handler":
			if strings.Contains(body, "LOG.info(") {
				row.Msg = "LOG.info in " + where + " (per-request log spam)"
				return row, true
			}
		}
	}
	return lint.Finding{}, false
}
