// Package contextunused is lint-context-unused (issue #1240): a method that is handed the caller's Context and writes
// another component without it. A set is checked for permission and audited only when its Context is not null and has
// a user (baja com/tridium/sys/schema/ComplexSlotMap.java:662), and a generated one-argument setter passes a null
// Context; a job is submitted with the caller's Context and BSimpleJob hands the same one to run(cx), so what the job
// changes is audited only where its code passes cx on (docSource baja javax/baja/job/BJobService.java:164-184,
// BJob.java:431-446, BSimpleJob.java:48-52, :87-105). lint-null-context-write sees a literal null only; lint-niagara-rpc
// says a generated setter "is not seen" (corpus B1477 §1477.4, §1477.6 rule 2, tool proposals K3 and K6).
// toolbelt/lint-context-unused.sh is the wrapper and its header is the user-facing contract; the guide is
// types/security.md § 1.1.
//
// A per-file rule over *.java, srcTest/ and a part's own test/ and build/ not entered, read as javasrc tokens. A method
// is judged when it has a Context parameter and is one of: do<Name>(..., Context); a method annotated @NiagaraRpc; a
// non-private, non-static method of a class that implements BIServerSideCallHandler; run(Context) of a class that
// extends BSimpleJob (or a same-file subclass). It is a row when its body (a) calls a one-argument setter .setXxx(v) or
// a two-argument .set(prop, v) on a receiver other than this, and (b) never names its Context parameter. One method is
// one row, at the method name, naming the first write. A `// context-ok: <reason>` line above the method (annotation
// lines between are skipped) turns the row into an ADVISORY row that prints the reason.
//
// A -wb part is not read (Workbench client code: its setters write widgets, and the session carries the user).
//
// A method with no such write of its own is judged on the private methods of its class that it calls (one level): a
// write there is a row that names both. A helper's write on an object it has just created with new is not counted.
//
// Limits: one call deep, no data flow into helpers; the argument count is the top-level commas of the call, so a
// generic type argument list inside an argument can miscount; a few JDK and servlet setters are not counted.
package contextunused

import (
	"regexp"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-context-unused"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Usage:      "usage: lint-context-unused.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const guide = "(types/security.md § 1.1)"

// wbPart is a path inside a -wb part: Workbench client code, whose setters write widgets and whose session carries the user.
var wbPart = regexp.MustCompile(`(^|/)[^/]+-wb/`)

var (
	doName = regexp.MustCompile(`^do[A-Z]`)
	setter = regexp.MustCompile(`^set[A-Z]`)
	marker = regexp.MustCompile(`context-ok:[ \t]+(\S.*)$`)
)

// notComponent are one-argument setters of the JDK and the servlet API that are no component write.
var notComponent = map[string]bool{"setHeader": true, "setStatus": true, "setContentType": true, "setCharacterEncoding": true,
	"setContentLength": true, "setAttribute": true, "setLength": true, "setDaemon": true, "setPriority": true, "setLevel": true,
	"setSeed": true, "setTimeout": true, "setSoTimeout": true, "setRequestMethod": true, "setDoOutput": true,
	"setConnectTimeout": true, "setReadTimeout": true, "setName": true}

// Check reports each judged method that writes another component and never names its Context.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if wbPart.MatchString(f.Path) {
		return nil, nil
	}
	toks := javasrc.Tokens(f.Stripped())
	classes := javasrc.Classes(toks)
	jobs := javasrc.Descendants(classes, "BSimpleJob")
	handlers := map[string]bool{}
	for _, c := range classes {
		for _, name := range javasrc.Implemented(toks, c) {
			if name == "BIServerSideCallHandler" {
				handlers[c.Name] = true
			}
		}
	}
	rpc := rpcMethods(toks)
	judged := func(d javasrc.Decl) bool {
		return doName.MatchString(d.Name) || rpc[d.Line] ||
			handlers[d.Class] && !d.Private && !d.Static && d.Name != d.Class ||
			d.Name == "run" && len(d.Params) == 1 && (jobs[d.Class] || d.Anonymous && d.Class == "BSimpleJob")
	}
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for di, d := range decls {
		if !judged(d) {
			continue
		}
		cx := contextParam(toks, d)
		if cx == "" {
			continue
		}
		body := toks[d.Body[0]:d.Body[1]]
		if names(body, cx) {
			continue
		}
		what, line, ok := firstWrite(body, nil)
		where := ""
		for _, h := range linescan.Helpers(toks, decls, di) {
			// a helper that is judged and was handed a Context has a row of its own
			if e := decls[h.Decl]; !ok && !(judged(e) && contextParam(toks, e) != "") {
				b := toks[e.Body[0]:e.Body[1]]
				what, line, ok = firstWrite(b, created(b))
				where = ", in " + e.Name + "()"
			}
		}
		if !ok {
			continue
		}
		head := d.Class + "." + d.Name + "(Context " + cx + ") writes another component with " + what + " (line " + itoa(line) + where + ") and never uses " + cx
		if reason, ok := linescan.ReasonAbove(f, d.Line, marker, true); ok {
			out = append(out, lint.Finding{Severity: lint.Advisory, Line: d.Line + 1, Msg: "waived (" + reason + "): " + head + " " + guide})
			continue
		}
		out = append(out, lint.Finding{Line: d.Line + 1, Msg: head + ": the write has no Context, so no permission check on that slot and no audit record;" +
			" pass it, set(prop, value, " + cx + ") " + guide})
	}
	return out, nil
}

func itoa(n int) string {
	var b [20]byte
	i := len(b)
	for ; n > 0 || i == len(b); n /= 10 {
		i--
		b[i] = byte('0' + n%10)
	}
	return string(b[i:])
}
