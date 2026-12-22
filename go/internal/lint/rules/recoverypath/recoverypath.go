// Package recoverypath is the lint-recovery-path rule: a protection or heat output slot (a name ending in
// Out, Resistance, Heat or Resistencia) written OFF (`getX().setValue(false)` or `setX(false)`) behind an if
// or switch, only in methods other than started, atSteadyState, changed, enable or start, FAILs: nothing resets it when the
// mode that gated it clears (the client A stranded heater). Port of the awk in
// toolbelt/lint-recovery-path.sh (the wrapper keeps the user-facing contract and its header documents the
// rule and its mutation pins). Per-file rule over javasrc.Methods; a file's rows come in gawk's
// `for (slot in a)` order.
package recoverypath

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/awkorder"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-recovery-path"

// Spec registers the rule with the argument contract of toolbelt/lint-recovery-path.sh: no --strict; an incomplete walk or a root with no *.java stops the lint
// (scan_files_nonempty_or_exit).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		NoStrict:   true,
		Usage:      "usage: lint-recovery-path.sh <java-src-dir>",
		Select:     lint.Selection{Names: []string{"*.java"}},
		EmptyError: lint.EmptyRow{Msg: "no files to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

func rx(s string) *regexp.Regexp { re := regexp.MustCompile(s); re.Longest(); return re }

var (
	// a safe-off write at an identifier boundary: getX().setValue(false) (group 2) or setX(false) (group 3)
	offWrite = rx(`(^|[^A-Za-z0-9_$])(?:get([A-Za-z][A-Za-z0-9_]*)\(\)\.setValue|set([A-Za-z][A-Za-z0-9_]*))\([[:space:]]*false[[:space:]]*\)`)
	outSlot  = rx(`(Out|Resistance|Heat|Resistencia)$`)
	resetter = rx(`^(` + strings.Join(resets, "|") + `)$`)
	// a mode gate: without one the write runs whenever its method does (a command, a handler, a helper)
	gate = rx(`(^|[^A-Za-z0-9_$])(if|switch)[[:space:]]*\(`)
)

// resets are the methods whose safe-off write counts as the unconditional reset, in the order the row names them.
var resets = []string{"started", "atSteadyState", "changed", "enable", "start"}

// guard is the first gated write of a slot outside a reset method.
type guard struct {
	line   int
	method string
	gated  bool // an if or switch stands between the method's start and the write
}

// Check reports every slot of the file written OFF outside a reset method and never inside one: FAIL when an if
// or switch of a writing method can skip the write, else WARN, since the file cannot tell what gates the call.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	code := linescan.Code(f) // comments blanked and literal contents removed: writes are code only
	method := make([]string, len(code))
	start := make([]int, len(code)) // the first line of the method that holds line i
	for i := range start {
		start[i] = i
	}
	for _, m := range f.Methods() { // the shared method scanner (javasrc.Methods): name and body lines
		for i := m.Start - 1; i < m.End; i++ {
			method[i], start[i] = m.Name, m.Start-1
		}
	}
	reset := map[string]bool{}
	guards := map[string]guard{}
	var order []string // guarded slots in first-write order, the order gawk inserted them
	for i, s := range code {
		m := method[i]
		if m == "" {
			m = "unknown"
		}
		for _, slot := range offSlots(s) {
			if resetter.MatchString(m) {
				reset[slot] = true
			} else if g, seen := guards[slot]; !g.gated {
				gated := modeGated(code[start[i]:i+1], slot)
				if !seen {
					order = append(order, slot)
				}
				if !seen || gated {
					guards[slot] = guard{i + 1, m, gated}
				}
			}
		}
	}
	var out []lint.Finding
	for _, slot := range awkorder.Order(order) {
		g := guards[slot]
		if reset[slot] {
			continue
		}
		row := lint.Finding{Line: g.line, Msg: "LRP: " + slot + " has guarded-only safe-off in method \"" +
			g.method + "\" -- no unconditional reset in " + strings.Join(resets, "/")}
		if !g.gated {
			row.Severity = lint.Warn
			row.Msg = "LRP: " + slot + " is written off in method \"" + g.method + "\", with no mode condition there -- " +
				"cannot tell whether a mode gates it; no reset in " + strings.Join(resets, "/")
		}
		out = append(out, row)
	}
	return out, nil
}

// modeGated: the condition of the nearest if or switch above the write (lines ends at its line) reads something
// else than the slot itself; `if (getX()) setX(false)` is a clear, not a mode gate.
func modeGated(lines []string, slot string) bool {
	text := strings.Join(lines, "\n")
	all := gate.FindAllStringIndex(text, -1)
	if all == nil {
		return false
	}
	open := all[len(all)-1][1] - 1
	end, depth := open, 0
	for ; end < len(text); end++ {
		switch text[end] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			break
		}
	}
	return !strings.Contains(text[open:end], "get"+slot+"(")
}

// offSlots are the protection slots line s writes OFF, in line order: every getX().setValue(false) and
// setX(false) starting at an identifier boundary whose X ends in Out, Resistance, Heat or Resistencia.
func offSlots(s string) []string {
	var out []string
	for _, m := range offWrite.FindAllStringSubmatch(s, -1) {
		if name := m[2] + m[3]; outSlot.MatchString(name) {
			out = append(out, name)
		}
	}
	return out
}
