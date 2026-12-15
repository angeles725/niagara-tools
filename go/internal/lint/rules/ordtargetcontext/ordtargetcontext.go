// Package ordtargetcontext is lint-ord-target-context (issue #1257): a permission test on an ORD target that was resolved
// without the caller's Context, and a Context's user read with no null test. OrdTarget.canWrite() is `securityTarget != null ?
// securityTarget.canWrite(this) : true` and the permissions of the target come from the Context the ORD was resolved with
// (OrdTarget.java:268, :286-289), so `ord.resolve(base, null).canWrite()` is a gate that never closes: with no user the target
// answers true. BComponent.getPermissions(cx) returns BPermissions.all for a null Context or one with no user
// (BComponent.java:1976-1980). A call made by a link or a timer reaches changed() and the handlers with a null Context (corpus
// B1470 §1470.4, B1316 §1316.2). toolbelt/lint-ord-target-context.sh is the wrapper and its header is the user-facing
// contract; the guide is types/security.md § 4.4. The first row's reading is shared with lint-servlet-write-guards, which no
// longer counts such a test as the target check of a write (Hits).
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. Row 1: canRead(),
// canWrite() or canInvoke() asked of an OrdTarget resolved with no Context: a variable assigned in the same method from a call
// of resolve or get with no argument, one argument (the base) or two with a null last, or such a call chain itself; one row per
// line, at the test. Row 2: a call on cx.getUser() (a receiver named cx, ctx or context) or on a bare getUser() in a do<Action> or
// changed body with no null test of that Context or of getUser() before it (== or != null, nonNull, isNull, requireNonNull).
// Row 3 (issue #1561) is row 2 in the handler of an ASYNC action of a class with no post() override that queues the Context: the
// run is queued with a null Context (EngineManager.java:310), so the row says that; one row per line.
// A `// ord-context-ok: <reason>` comment line directly above the line turns the row into an ADVISORY row that prints the
// reason (it never counts under --strict); a marker with no reason, one further up and one that trails code do not.
//
// Limits: one method body; a helper that receives the target, a Context from another file and a custom BOrdScheme are not read.
package ordtargetcontext

import (
	"regexp"
	"sort"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-ord-target-context"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-ord-target-context.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`ord-context-ok:[ \t]+(\S.*)$`)

const hint = ` (or put "// ord-context-ok: <reason>" on the line above) (types/security.md § 4.4)`

// Check reports each unwaived row, and each waived one as an ADVISORY row with its reason.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	add := func(line int, msg string) {
		fd := lint.Finding{Line: line + 1, Msg: msg + hint}
		if reason, ok := waiver(f.Raw, line); ok {
			fd.Severity, fd.Msg = lint.Advisory, "waived ("+reason+"): "+fd.Msg
		}
		out = append(out, fd)
	}
	for _, h := range Hits(toks, decls) {
		what := "an ORD target"
		if h.Var != "" {
			what = "OrdTarget " + h.Var
		}
		add(h.Line, what+" resolved with no Context ("+h.How+") is asked "+h.Call+"(): the target answers true with no user; "+
			"resolve with the WebOp or the action's cx")
	}
	for _, u := range userReads(toks, decls) {
		if u.async != "" {
			add(u.line, u.class+"."+u.method+"() reads "+u.expr+" in the handler of ASYNC action \""+u.async+"\", whose class has "+
				"no post() override that queues new Invocation(this, action, arg, cx): a queued run has a null Context, so this "+
				"throws a NullPointerException; keep the Context in post() or read the user before posting")
			continue
		}
		add(u.line, u.class+"."+u.method+"() reads "+u.expr+" with no null test of the Context or of getUser() before it: a link or a "+
			"timer reaches this code with a null Context, or one with no user; test it first")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out, nil
}

// waiver: the line above the 0-based line is a // comment line with a marker and a reason.
func waiver(raw []string, line int) (string, bool) {
	if line < 1 || line > len(raw) {
		return "", false
	}
	above := raw[line-1]
	for i := 0; i < len(above); i++ {
		if above[i] == ' ' || above[i] == '\t' {
			continue
		}
		if len(above) > i+1 && above[i:i+2] == "//" {
			if m := marker.FindStringSubmatch(above[i:]); m != nil {
				return m[1], true
			}
		}
		break
	}
	return "", false
}
