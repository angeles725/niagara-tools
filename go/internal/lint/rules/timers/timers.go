// Package timers is lint-timers: the timer-lifecycle checks of Niagara N4 module Java, ported
// from the bash/awk toolbelt/lint-timers.sh (the declared differences are listed in its header: every
// check reads code and every row carries its line). Its report is ordered by check, each check
// over every file in walk order, so it is a lint.TreeRule. The check families live one per file:
// ticket.go (discarded-ticket, timer-ticket), companion.go (companion-flag), threads.go (jdk-thread,
// job-cancel; threadname.go: thread-name), sched.go (changed-sched, atSteadyState-only-timer) and lifecycle.go
// (orphan-flag,
// release-gate-parity). awk.go keeps gawk's matching semantics for all of them.
package timers

import (
	"regexp"
	"slices"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the rule ID: the n4lint rule name and the prefix of its stderr lines.
const ID = "lint-timers"

// leftTicket is what a missing cancel can cause: NClockTicket.process drops a ticket only while its component
// is not running.
const leftTicket = " -- a stop and start in quick succession of the ticket's component can leave the old one beside the new one"

// Spec registers lint-timers with the argument contract of toolbelt/lint-timers.sh: no --strict, a wrong call exits 2.
func Spec() lint.Spec {
	return lint.Spec{
		Tree:      rule{},
		NoStrict:  true,
		Usage:     "usage: lint-timers.sh <java-root>",
		UsageExit: 2,
		Select:    lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

// CheckTree scans one file at a time but reports in the bash lint's pass order.
// Copies of shared start with separate, empty outputs and share both cache maps.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	shared := run{rx: rxCache{}, perms: map[string]grant{}}
	tickets, companions, threads := shared, shared, shared
	changed, steady, lifecycle, wall := shared, shared, shared, shared
	var err error
	for _, f := range files {
		// Reuse already cached views, but keep any new Stripped cache local too.
		local := *f
		srcs := []*source{{File: &local}}
		tickets.ticketPass(srcs)
		companions.companionPass(srcs)
		if err != nil {
			continue
		}
		if err = threads.threadPass(srcs); err != nil {
			continue
		}
		changed.changedSchedPass(srcs)
		steady.steadyStatePass(srcs)
		lifecycle.lifecyclePass(srcs)
		wall.wallTickPass(srcs)
	}
	// A permissions error ends the thread pass mid-file. The two earlier
	// passes still cover the whole root; discard even earlier files' later rows.
	if err != nil {
		return slices.Concat(tickets.out, companions.out, threads.out), err
	}
	return slices.Concat(tickets.out, companions.out, threads.out, changed.out, steady.out, lifecycle.out, wall.out), nil
}

// run holds one pass's rows and the caches shared by the passes.
type run struct {
	out   []lint.Finding
	rx    rxCache
	perms map[string]grant // nearest module-permissions.xml lookup, by directory
}

// row appends the row "<SEV>  <check>  <path>:<line>  <msg>"; line is the 1-based line the check is
// about (a row with line 0 would print the file-level "<path>: <msg>", which no check uses).
func (r *run) row(sev lint.Severity, check string, f *source, line int, msg string) {
	r.out = append(r.out, lint.Finding{Severity: sev, Check: check, Path: f.Path, Line: line, Msg: msg})
}

// source is one file plus the views the awk programs derived from it, each computed once.
type source struct {
	*javasrc.File
	plain   []string // linescan.Plain: the stripped lines every check reads
	code    []string // blank_str over the plain lines (ticket.awk, threads.awk)
	methods []javasrc.Method
}

func (s *source) lines() []string {
	if s.plain == nil {
		s.plain = linescan.Plain(s.File)
	}
	return s.plain
}

// blanked is the code every check reads: comments stripped, literal contents blanked (the shared
// javasrc helpers), so a call or a brace in a comment or a string is never code.
func (s *source) blanked() ([]string, []javasrc.Method) {
	if s.code == nil {
		st := s.lines()
		s.code = make([]string, len(st))
		for i, ln := range st {
			s.code[i] = javasrc.BlankLine(ln)
		}
		s.methods = javasrc.Methods(s.code)
	}
	return s.code, s.methods
}

// joinLines is the awk "for (i = a; i <= b; i++) s = s line[i] sep" accumulation (a, b 1-based).
func joinLines(lines []string, a, b int, before, after string) string {
	n := 0
	for i := a; i <= b; i++ {
		n += len(before) + len(lines[i-1]) + len(after)
	}
	buf := make([]byte, 0, n)
	for i := a; i <= b; i++ {
		buf = append(buf, before...)
		buf = append(buf, lines[i-1]...)
		buf = append(buf, after...)
	}
	return string(buf)
}

// methodLine is the line of the opening brace of the first method named name, or 0 when there is none.
func methodLine(ms []javasrc.Method, name string) int {
	for _, m := range ms {
		if m.Name == name {
			return m.Start
		}
	}
	return 0
}

// inMethod marks the lines inside any method body (inm[] of the awk programs).
func inMethod(n int, ms []javasrc.Method) []bool {
	in := make([]bool, n+1)
	for _, m := range ms {
		for i := m.Start; i <= m.End; i++ {
			in[i] = true
		}
	}
	return in
}

var scheduleCall = regexp.MustCompile(`Clock\.schedule(Periodically)?\(`)
