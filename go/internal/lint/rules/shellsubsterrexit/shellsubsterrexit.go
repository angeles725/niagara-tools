// Package shellsubsterrexit is lint-shell-subst-errexit: a shell script under errexit that takes a value through
// `$(...)` or backticks from a pipeline or from one of its own functions, without `shopt -s inherit_errexit`.
// toolbelt/lint-shell-subst-errexit.sh is the wrapper and its header is the user-facing contract.
//
// Under `set -e` bash still clears errexit inside a command substitution unless inherit_errexit is set (bash 4.4
// or later). A helper called as n=$(count_something ...) that runs a tool such as javap can then go on after the
// tool fails and print 0: the caller sees a clean count (issue #1330: a security verdict printed
// checkWrite=0 checkInvoke=0 for a class whose javap had failed).
//
// A per-file rule over *.sh, read by internal/shsrc (comments, heredoc bodies and quoted text are not code; its
// header says what it does not read; a construct left open is an error, exit 3, after the row). A file is judged
// when it has set -e (alone or in a bundle such as -euo, as -o errexit, or on its shebang line) and no
// `shopt -s inherit_errexit`. One WARN row per file, at the first substitution whose own commands hold a pipeline or
// a call of a function the file defines, counting the others.
package shellsubsterrexit

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/shsrc"
)

// ID is the lint name printed in every row.
const ID = "lint-shell-subst-errexit"

// Spec registers the rule: [--strict] <scripts-dir>..., WARN rows (exit 1 under --strict), every *.sh under each
// root. Its roots are script directories, not Java source roots, so n4lint --all leaves it out (Spec.ModuleRoot).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.Each,
		ModuleRoot: true,
		Usage:      "usage: lint-shell-subst-errexit.sh [--strict] <scripts-dir>...",
		Select:     lint.Selection{Names: []string{"*.sh"}, Prune: []string{"testdata", "fixtures", "node_modules"}},
		EmptyError: lint.EmptyRow{Msg: "no *.sh under the root (wrong path: pass a scripts directory)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const msg = "SE1 a command substitution runs a pipeline or a script function with errexit off (no shopt -s inherit_errexit): " +
	"a failure inside it is swallowed and the count or verdict it returns can be a false zero -- " +
	"set shopt -s inherit_errexit after a BASH_VERSINFO >= 4.4 check, or test the tool with `if ! out=$(cmd); then die` " +
	"(types/structure.md § Shell scripts: errexit inside $(...))"

var (
	funcDef   = regexp.MustCompile(`^\s*(?:function\s+)?([A-Za-z_][A-Za-z0-9_.:+-]*)\s*\(\s*\)`)
	funcKw    = regexp.MustCompile(`^\s*function\s+([A-Za-z_][A-Za-z0-9_.:+-]*)`)
	shebangE  = regexp.MustCompile(`^#!\S+(?:\s+\S+)*?\s-[A-Za-z]*e`)
	optBundle = regexp.MustCompile(`^-[A-Za-z]*e[A-Za-z]*$`)
)

// Check reports the first hazardous substitution of a file that runs under errexit without inherit_errexit.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	script, err := shsrc.Read(strings.Join(f.Raw, "\n"))
	lines := strings.Split(script.Code, "\n")
	if !errexit(f.Raw, lines) || inherited(lines) {
		return nil, err
	}
	funcs := functions(lines)
	first, n := 0, 0
	for _, s := range script.Subs {
		if hazard(s.Tokens, funcs) {
			if n == 0 {
				first = s.Line
			}
			n++
		}
	}
	if n == 0 {
		return nil, err
	}
	m := msg
	if n > 1 {
		m += fmt.Sprintf(" (+%d more %s in this file)", n-1, plural(n-1))
	}
	return []lint.Finding{{Line: first, Msg: m}}, err
}

func plural(n int) string {
	if n == 1 {
		return "substitution"
	}
	return "substitutions"
}
