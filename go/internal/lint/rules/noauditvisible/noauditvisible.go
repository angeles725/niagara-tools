// Package noauditvisible is lint-no-audit-visible (issue #1208, corpus B1471 §1471.3.4 item 3, B1477 §1477.6): a
// slot flagged NO_AUDIT is skipped for audit on every write and invocation, whoever makes it
// (com/tridium/sys/schema/ComplexSlotMap.java:1659, ComponentSlotMap.java:1365; javax/baja/sys/Flags.java:107-110).
// The flag belongs on a hidden internal callback (a timer tick), so a visible action that carries it is a command
// an operator gives that no record names, and a property that carries it is a value nobody can show was changed.
// A READONLY property is not accessible to users (javax/baja/sys/Flags.java, the readonly flag): the station writes
// it with no user, which is never audited, so it gives no row.
// toolbelt/lint-no-audit-visible.sh is the wrapper and its header is the user-facing contract.
//
// A per-file rule over *.java read as javasrc tokens (comments blanked, a literal one token). FAIL rows, on the line
// of the "@" of the annotation or of the newAction( or newProperty( call: an action with Flags.NO_AUDIT and without
// Flags.HIDDEN, and a property with Flags.NO_AUDIT (hidden or not) and without Flags.READONLY. Slots are read from the NiagaraAction and
// NiagaraProperty annotations and from a newAction( or newProperty( call whose first argument is the flags. Only
// named flags are read (Flags.NO_AUDIT, a static import), never a numeric value or a setFlags call, as the sibling
// lints read them. A `// lint-no-audit-visible: waived <reason>` comment on the slot's line or on a comment-only
// line directly above turns the row into a WARN that prints the reason; a marker with no reason waives nothing.
package noauditvisible

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-no-audit-visible"

// Spec registers the rule with the argument contract of toolbelt/lint-no-audit-visible.sh.
func Spec() lint.Spec {
	return lint.Spec{
		Rule:      rule{},
		ManyRoots: true,
		Usage:     "usage: lint-no-audit-visible.sh [--strict] <src-root>...",
		Select:    lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

const (
	fix       = "(types/actions.md § 3, types/security.md § 2.4)"
	waiveHint = "waive with // lint-no-audit-visible: waived <reason> "
	actionMsg = "NO_AUDIT on %s: no invocation of it by a person is audited; %s"
	propMsg   = "NO_AUDIT on %s: no write to it is audited, hidden or not; drop NO_AUDIT, or " + waiveHint + fix
)

var waiver = regexp.MustCompile(`lint-no-audit-visible:\s*waived(\s+(\S.*?))?\s*$`)

// Check reports, in line order, each slot that carries NO_AUDIT and is visible (an action) or writable by a user
// (a property).
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	for _, s := range slots(javasrc.Tokens(f.Stripped())) {
		if !s.has("NO_AUDIT") || (s.action && s.has("HIDDEN")) || (!s.action && s.has("READONLY")) {
			continue
		}
		reason, marked := waived(f.Raw, s.line)
		switch {
		case reason != "":
			out = append(out, lint.Finding{Severity: lint.Warn, Line: s.line + 1,
				Msg: fmt.Sprintf("NO_AUDIT on %s is waived: %s", s.label(), reason)})
		case s.action && marked:
			out = append(out, lint.Finding{Line: s.line + 1,
				Msg: fmt.Sprintf(actionMsg, s.label(), "the waiver has no reason: write // lint-no-audit-visible: waived <reason> "+fix)})
		case s.action:
			out = append(out, lint.Finding{Line: s.line + 1,
				Msg: fmt.Sprintf(actionMsg, s.label(), "add Flags.HIDDEN (an internal callback), drop NO_AUDIT, or "+waiveHint+fix)})
		default:
			out = append(out, lint.Finding{Line: s.line + 1, Msg: fmt.Sprintf(propMsg, s.label())})
		}
	}
	return out, nil
}

// waived reads the marker on 0-based line (the slot's own line, then a comment-only line right above): the reason,
// and whether a marker with no reason was seen.
func waived(raw []string, line int) (reason string, bare bool) {
	for _, at := range []int{line, line - 1} {
		if at < 0 || at >= len(raw) || (at != line && !strings.HasPrefix(strings.TrimSpace(raw[at]), "//")) {
			continue
		}
		if m := waiver.FindStringSubmatch(raw[at]); m != nil {
			if m[2] != "" {
				return m[2], false
			}
			bare = true
		}
	}
	return "", bare
}
