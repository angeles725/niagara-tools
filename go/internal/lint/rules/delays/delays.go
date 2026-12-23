// Package delays is the lint-delays rule: a Clock.schedule / Clock.schedulePeriodically delay or
// period with no strictly-positive floor, which Niagara rejects at runtime ("time <= 0") and drops the
// schedule. A zero the file shows (a BRelTime(0), a Math.max floor <= 0, a slot whose facet MIN is 0 and whose
// value the file never tests) FAILs; a value the file cannot bound (a variable, a helper, a slot with no MIN
// facet) WARNs, since a guard elsewhere may floor it. Port of the awk in toolbelt/lint-delays.sh (the wrapper keeps the user-facing contract and
// its header documents the rule and its mutation pins).
//
// It is a TreeRule because a helper method proven to floor its result (D2b) may be declared in any file
// under the root; the report is still one file after another, in walk order.
package delays

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

const id = "lint-delays"

// check is the bash row's check column: printf "%-14s" of the lint name.
var check = padRight(id, 14)

// Spec registers the rule with the argument contract of toolbelt/lint-delays.sh: no --strict; the walk is scan_files_or_exit (a walk error stops the rule). A root
// with no *.java keeps the K20 row of the bash lint's scan_files_nonempty_or_exit.
func Spec() lint.Spec {
	return lint.Spec{
		Tree:       rule{},
		NoStrict:   true,
		Usage:      "usage: lint-delays.sh <java-src-dir>",
		Select:     lint.Selection{Names: []string{"*.java"}},
		EmptyError: lint.EmptyRow{Msg: "no files to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return id }
func (rule) Severity() lint.Severity { return lint.Fail }

func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	helpers := map[string]bool{}
	for _, f := range files {
		positiveHelpers(f, helpers)
	}
	var out []lint.Finding
	for _, f := range files {
		out = append(out, scanFile(f, helpers)...)
	}
	return out, nil
}

// re compiles an awk regular expression: POSIX ERE syntax, leftmost-longest matching.
func re(s string) *regexp.Regexp { return regexp.MustCompilePOSIX(s) }

var (
	helperHead = re(`static[[:space:]]+(final[[:space:]]+)?long[[:space:]]+[A-Za-z_][A-Za-z0-9_]*[[:space:]]*\(`)
	helperMods = re(`static[[:space:]]+(final[[:space:]]+)?long[[:space:]]+`)
	ident      = re(`^[A-Za-z_][A-Za-z0-9_]*`)
	floors     = []*regexp.Regexp{
		re(`Math\.max\([^)]+,[[:space:]]*[1-9]`),
		re(`Math\.max\([[:space:]]*[1-9][0-9]*[lL]?[[:space:]]*,`),
		re(`>=[[:space:]]*1[^0-9]`),
		re(`<[[:space:]]*1[L]?[[:space:]]*\?[[:space:]]*1`),
		re(`return[[:space:]]+1[L]?[[:space:]]*;`),
	}
)

// positiveHelpers adds to set every `static [final] long <fn>(` method of one file whose body holds a
// strictly-positive floor: Math.max(.., N>=1) or Math.max(N>=1, ..), a >= 1 comparison, a `< 1 ? 1` ternary or a `return 1;`
// branch (D2b). Bodies are javasrc.Methods over comment-free code (Strip), so a brace in a literal or a
// comment never moves a body's end and a floor in a comment never counts; a method is a helper when the
// text from the previous body's end to its opening line (its signature) declares it `static [final] long`.
func positiveHelpers(f *javasrc.File, set map[string]bool) {
	code, prev := f.Stripped(), 0
	for _, m := range f.Methods() {
		sig := strings.Join(code[max(prev, m.Start-1-sigLines):m.Start], "\n")
		prev = m.End
		heads := helperHead.FindAllStringIndex(sig, -1)
		if len(heads) == 0 {
			continue
		}
		h := sig[heads[len(heads)-1][0]:]
		if fn := ident.FindString(h[len(helperMods.FindString(h)):]); fn != m.Name {
			continue
		}
		body := strings.Join(code[m.Start-1:m.End], "\n")
		for _, r := range floors {
			if r.MatchString(body) {
				set[m.Name] = true
				break
			}
		}
	}
}

// sigLines is how many lines above a body's opening line its signature may start (javasrc's back-scan).
const sigLines = 20

// num prints an awk number the way awk turns an integral value into a string.
func num(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) }

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}
