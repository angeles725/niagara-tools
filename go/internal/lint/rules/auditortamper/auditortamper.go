// Package auditortamper is lint-auditor-tamper (issue #1209, corpus B1471 §1471.3.5 ways 4 and 5): code that removes the
// station's audit trail from inside the VM. Sys.setAuditor(null) has no permission check, Nre.auditor is a public static field,
// and removing the security auditor needs only the permission SET_SECURITY_AUDITOR (javax/baja/sys/Sys.java:463-466; com/tridium/
// sys/Nre.java:137, :1392-1399): any code in the station can switch the audit trail off with one call, and no trace is left
// (corpus B75 §75.2 records the auditor shut off this way in an incident). No module has a reason to touch it. FAIL.
// toolbelt/lint-auditor-tamper.sh is the wrapper and its header is the user-facing contract; the guide is types/security.md § 1.4.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens: a comment, a
// Javadoc or a string never matches. A row is a reference to Sys.setAuditor, Nre.auditor or Nre.setSecurityAuditor (a call, an
// assignment, a read, a method reference or a static import; package-qualified or not), at its line. There is no waiver.
//
// Limits: reflection and other indirect ways to reach the auditor are not read. The bytecode twin of this check for a jar
// nobody here wrote is not part of this rule.
package auditortamper

import (
	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-auditor-tamper"

// Spec registers the rule: [--strict] [--] <src-root>, FAIL rows (exit 1 with or without --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-auditor-tamper.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

const guide = " (types/security.md § 1.4)"

// names maps the class and member that tamper to what a row says of them.
var names = map[[2]string][2]string{
	{"Sys", "setAuditor"}: {"Sys.setAuditor(", " removes or replaces the station auditor: it has no permission check and leaves no trace, so one call from any " +
		"code in the station VM switches the audit trail off"},
	{"Nre", "auditor"}: {"Nre.auditor", " is the station auditor itself, a public static field: assigning it switches the audit trail off with no " +
		"permission check and no trace"},
	{"Nre", "setSecurityAuditor"}: {"Nre.setSecurityAuditor(", " replaces the security auditor: it needs the SET_SECURITY_AUDITOR permission " +
		"but a module has no reason to hold it, and a replaced one leaves no trace"},
}

// Check reports each reference to one of the three names, at its line.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	var out []lint.Finding
	for k := 0; k+2 < len(toks); k++ {
		member := k + 2
		if toks[k+1].Text == ":" && k+3 < len(toks) && toks[k+2].Text == ":" { // Sys::setAuditor
			member = k + 3
		} else if toks[k+1].Text != "." {
			continue
		}
		if m, ok := names[[2]string{toks[k].Text, toks[member].Text}]; ok {
			out = append(out, lint.Finding{Line: toks[member].Line + 1, Msg: m[0] + m[1] + guide})
		}
	}
	return out, nil
}
