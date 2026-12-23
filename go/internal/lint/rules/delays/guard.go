package delays

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// condition is the test of a ternary; negated on its second branch.
type condition struct {
	text    string
	negated bool
}

// The comparisons that show a value is positive: on an earlier line (== 0 for an early return), where a ternary
// condition holds, and where it does not.
var (
	lineTests  = []string{`>[[:space:]]*0`, `>=[[:space:]]*1`, `==[[:space:]]*0`}
	holdsTests = []string{`>[[:space:]]*[0-9]`, `>=[[:space:]]*[1-9]`}
	zeroTests  = []string{`[!=]=[[:space:]]*0`, `>[[:space:]]*0`, `>=[[:space:]]*1`, `<=[[:space:]]*0`, `<[[:space:]]*1`}
	failsTests = []string{`==[[:space:]]*0`, `<=[[:space:]]*0`, `<[[:space:]]*1`}
)

// conditionGuard judges expr against the ternary conditions around it: one that shows it is positive on the branch
// taken is a PASS row, one that only reads it is a WARN row.
func (r *file) conditionGuard(lnum int, expr string) bool {
	for _, c := range r.conds {
		tests, weak := holdsTests, "||" // an operand of weak decides nothing on the branch taken
		if c.negated {
			tests, weak = failsTests, "&&"
		}
		if strings.Contains(c.text, weak) || provesNothing(c.text, expr) {
			continue
		}
		text := turned(c.text)
		for _, p := range guardPatterns(expr, tests) {
			if p.MatchString(text) {
				r.emit(lint.Pass, lnum, "guarded at :"+strconv.Itoa(lnum))
				return true
			}
		}
	}
	for _, c := range r.conds {
		if nameAt(c.text, expr) >= 0 {
			r.emit(lint.Warn, lnum, "unfloored  the ternary condition reads "+expr+" but does not show it is positive")
			return true
		}
	}
	return false
}

// turned writes each whole comparison that has the number first the other way round: 0 < x reads x > 0.
func turned(cond string) string {
	return numberFirst.ReplaceAllStringFunc(cond, func(s string) string {
		m := numberFirst.FindStringSubmatch(s)
		return m[1] + m[4] + mirrored[m[3]] + m[2] + m[7]
	})
}

// provesNothing: cond compares with true or false, or expr stands in one of its !( ) groups.
func provesNothing(cond, expr string) bool {
	for _, at := range negation.FindAllStringIndex(cond, -1) {
		group := cond[at[1]:]
		tail, _ := afterCall(group)
		if nameAt(group[:len(group)-len(tail)], expr) >= 0 {
			return true
		}
	}
	return boolTest.MatchString(cond)
}

// guarded looks back to the start of the call's method or lambda body (scopeStart) for a positivity guard on
// expr (`expr > 0`, `>= 1`, `== 0`, or the same on `expr().getMillis()`), comments cut, and reports a PASS
// row at the call when one is found; a guard in another method never counts.
// expr is matched as text (the bash lint spliced it into a regular expression) and as a whole name.
func (r *file) guarded(lnum int, expr string) bool {
	if expr == "" {
		return false
	}
	if r.conditionGuard(lnum, expr) {
		return true
	}
	var pats []*regexp.Regexp
	for j := lnum - 1; j >= r.scopeStart(lnum); j-- {
		ln := r.lines[j-1]
		if !strings.Contains(ln, expr) {
			continue
		}
		ln = javasrc.CutComments(ln)
		if !strings.Contains(ln, expr) {
			continue
		}
		if pats == nil {
			pats = guardPatterns(expr, lineTests)
		}
		for _, p := range pats {
			if p.MatchString(ln) {
				r.emit(lint.Pass, lnum, "guarded at :"+strconv.Itoa(j))
				return true
			}
		}
	}
	return false
}

// testsZero: some line of the file compares getter's value with zero, in this method or another.
func (r *file) testsZero(getter string) bool {
	for _, p := range guardPatterns(getter, zeroTests) {
		if slices.ContainsFunc(r.code, p.MatchString) {
			return true
		}
	}
	return false
}

// guardPatterns are the regexps of tests on the literal text expr or expr().getMillis(), which no name character may
// precede.
func guardPatterns(expr string, tests []string) []*regexp.Regexp {
	q := regexp.QuoteMeta(expr)
	if isNameByte(expr[0]) {
		q = `(^|[^A-Za-z0-9_$])` + q
	}
	var out []*regexp.Regexp
	for _, of := range []string{"", `\(\)\.getMillis\(\)`} {
		for _, test := range tests {
			out = append(out, re(q+of+`[[:space:]]*`+test))
		}
	}
	return out
}
