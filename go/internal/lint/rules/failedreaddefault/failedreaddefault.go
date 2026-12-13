// Package failedreaddefault is lint-failed-read-default (issue #1260, corpus B1107 and B1141): a read helper that returns 0.0 when a
// slot is missing, null, in fault, down or stale turns "I do not know" into a number. Every caller then compares it: a failed
// temperature is 0.0, below any positive low limit; a failed current is 0.0 and never trips; a failed schedule output is 0.0 and is
// written to every command linked to it. isValid() is false for disabled, fault, down, stale and null (BStatus.java:287-294), and
// a comparison with NaN is false both ways, so NaN stays "unknown" where 0.0 does not. toolbelt/lint-failed-read-default.sh is the
// wrapper and its header is the user-facing contract; the guide is types/logic.md § Tridium rt idioms ("Degrade honestly").
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. In a method that
// returns double, float, int, long, Double or Float and reads a status value (getValue, getNumeric, getOut, getStatus, getIn, a
// slot get), a row is a `return 0`, `0.0`, `0.0f`, `0d` or `0L` in the then-branch of an `if` whose condition tests `== null`,
// isFault(), isNull(), isDown(), isStale(), isDisabled() or `!isValid()`/`!isOk()`; in the else-branch of an `if` that tests isValid(),
// isOk() or `!= null` (and no comparison operator); or as the zero arm of a ternary in a return that tests one of those. A
// `// failed-read-ok: <reason>` comment line directly above the return waives the row and prints an INFO row with the reason; a
// marker with no reason, one that trails code and one further up do not.
//
// Limits: names only, no types are resolved; a zero kept in a local first, a zero built by a helper and a ternary outside a return
// are not seen; the callers of the helper are not judged.
package failedreaddefault

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-failed-read-default"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-failed-read-default.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	marker = regexp.MustCompile(`failed-read-ok:[ \t]+\S`)
	reason = regexp.MustCompile(`failed-read-ok:[ \t]+(\S.*)$`)
	reads  = regexp.MustCompile(`^get(Value|Numeric|Out|Status|Double|Float|Int|Long|In\d*)?$`)
	number = map[string]bool{"double": true, "float": true, "int": true, "long": true, "Double": true, "Float": true}
)

const tail = ": a control decision never treats a not-ok input as a number, and 0.0 is below every positive limit and above every " +
	"negative one -- return NaN or Optional.empty() and decide at the caller (hold the last good value, go to the safe state, or " +
	"skip the step and say why), or put \"// failed-read-ok: <reason>\" on the line above (types/logic.md § Tridium rt idioms, " +
	"\"Degrade honestly\"; BStatus.java:287-294)"

// Check reports each zero returned for a failed read.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	seen := map[int]bool{}
	for _, d := range javasrc.Decls(toks) {
		if !number[d.Result] || !readsStatus(toks[d.Body[0]:d.Body[1]]) {
			continue
		}
		for _, h := range hits(toks, d.Body) {
			if seen[h.at] {
				continue
			}
			seen[h.at] = true
			line := toks[h.at].Line
			if linescan.WaivedAbove(f, line, marker, false) {
				if m := reason.FindStringSubmatch(strings.TrimSpace(f.Raw[line-1])); m != nil {
					out = append(out, lint.Finding{Severity: lint.Info, Line: line + 1, Msg: "failed-read-default waived: " + strings.TrimSpace(m[1])})
				}
				continue
			}
			out = append(out, lint.Finding{Line: line + 1, Msg: "failed-read-default: return " + toks[h.at+1].Text + " " + h.where + tail})
		}
	}
	return out, nil
}

func readsStatus(body []javasrc.Token) bool {
	for k := 0; k+1 < len(body); k++ {
		if body[k].Kind == javasrc.TokIdent && body[k+1].Text == "(" && reads.MatchString(body[k].Text) {
			return true
		}
	}
	return false
}

// zero: token k is a numeric literal equal to 0 (0, 0.0, 0.0f, 0d, 0L).
func zero(toks []javasrc.Token, k int) bool {
	if k >= len(toks) || toks[k].Kind != javasrc.TokNumber {
		return false
	}
	v, err := strconv.ParseFloat(strings.TrimRight(toks[k].Text, "dDfFlL"), 64)
	return err == nil && v == 0
}
