// Package platformcall is lint-platform-call (issue #1554): module code that reaches the platform from a station with
// nothing between the caller and the host. Two rows. A host call (restartStation, reboot, doRestartStation, doReboot,
// rebootAsync, rebootSync, stopAllStations, restartNiagaraEnvironment on a platform object) or a PlatformDaemon.make(
// in a method that has a caller (a request, an RPC or a do<Action> with a Context) and no permission check before it:
// the convenience methods of BSystemPlatformService invoke with a null Context, so nobody's permission is tested, and
// a daemon session acts as the platform user whose credentials the module holds, and every platform user has full
// equal privileges. And a PlatformDaemon.make( in changed(), started(), stopped(), atSteadyState() or onExecute(): it
// connects before it returns, waits up to niagara.daemonsession.timeout (60 000 ms by default) for each message, and
// one engine thread serves every timer of the station. WARN, never a verdict. toolbelt/lint-platform-call.sh is the
// wrapper and its header is the user-facing contract; the guide is types/platform.md § 6.
//
// A per-file rule over *.java (srcTest/, a part's own test/ and build/ and every -wb part not entered: Workbench is
// the daemon's own client), read as javasrc tokens. A host call counts only in a file that names a platform type
// (BSystemPlatformService, BPlatformService, BPlatformServiceContainer, PlatformDaemon, LocalPlatform or an import of
// javax.baja.platform). The accepted checks are lint-post-permission's. A lambda or anonymous-class body in a callback
// is the hand-off to a worker and is not read. A private method of the class that such a method or callback calls is
// judged the same way (one level), in a row that names both. `// platform-call-ok: <reason>` on the line above, or at the end of the
// line, waives a row.
package platformcall

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/callbacks"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/postpermission"
)

// ID is the lint name printed in every row.
const ID = "lint-platform-call"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Usage:      "usage: lint-platform-call.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const (
	hostMsg = "%s() in %s acts on the host with no permission check before it in this method: the platform service's " +
		"restartStation() and reboot() invoke with a null Context, so nobody's permission is tested, and CONFIRM_REQUIRED " +
		"is only a client prompt; check the caller first (checkInvoke, hasAdminInvoke), or put " +
		"\"// platform-call-ok: <reason>\" on the line above (types/platform.md § 6)"
	daemonMsg = "PlatformDaemon.make() in %s opens a platform session with no permission check before it in this " +
		"method: it acts as the platform user whose credentials the module holds, and every platform user has full " +
		"equal privileges; check the caller first (checkInvoke, hasAdminInvoke), or put " +
		"\"// platform-call-ok: <reason>\" on the line above (types/platform.md § 6)"
	engineMsg = "PlatformDaemon.make() in %s connects to the platform daemon on the thread that runs the callback: " +
		"the session waits up to niagara.daemonsession.timeout (60000 ms by default) for each message, and one engine " +
		"thread serves every timer of the station; make the call from a BSimpleJob or a BWorker, or put " +
		"\"// platform-call-ok: <reason>\" on the line above (types/platform.md § 6)"
)

var (
	marker = regexp.MustCompile(`platform-call-ok:[ \t]+\S`)
	wbPart = regexp.MustCompile(`(^|/)[^/]+-wb/`)
	// hostCalls are the methods that restart or reboot the station or its host, called on a platform object.
	hostCalls = map[string]bool{"restartStation": true, "reboot": true, "doRestartStation": true, "doReboot": true,
		"rebootAsync": true, "rebootSync": true, "stopAllStations": true, "restartNiagaraEnvironment": true}
	platformTypes = map[string]bool{"BSystemPlatformService": true, "BPlatformService": true,
		"BPlatformServiceContainer": true, "PlatformDaemon": true, "LocalPlatform": true}
)

// Check reports each host call and daemon connection that nothing guards, and each connection on the engine thread.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if wbPart.MatchString(f.Path) {
		return nil, nil
	}
	toks := javasrc.Tokens(f.Stripped())
	if !namesPlatform(toks) {
		return nil, nil
	}
	decls := javasrc.Decls(toks)
	var out []lint.Finding
	for k, t := range toks {
		call, daemon := hostCall(toks, k), daemonMake(toks, k)
		if t.Kind != javasrc.TokIdent || !call && !daemon || linescan.Waived(f, t.Line, marker) {
			continue
		}
		di, ok := linescan.Enclosing(decls, k)
		if !ok {
			continue
		}
		d, msg := decls[di], ""
		switch {
		case postpermission.Handler(d, toks) && !guarded(toks, d, k) && daemon:
			msg = fmt.Sprintf(daemonMsg, d.Name+"()")
		case postpermission.Handler(d, toks) && !guarded(toks, d, k):
			msg = fmt.Sprintf(hostMsg, t.Text, d.Name+"()")
		case daemon && callbacks.Lifecycle[d.Name] && !d.Anonymous && !callbacks.In(callbacks.Detached(toks, d.Body), k):
			msg = fmt.Sprintf(engineMsg, d.Name+"()")
		}
		if msg != "" {
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: msg})
		}
	}
	return append(out, helperRows(f, toks, decls)...), nil
}

// helperRows judges the private methods that a handler or a callback calls: one row per site, naming both.
func helperRows(f *javasrc.File, toks []javasrc.Token, decls []javasrc.Decl) []lint.Finding {
	var out []lint.Finding
	seen := map[int]bool{}
	add := func(k int, msg string) {
		if !seen[k] && !linescan.Waived(f, toks[k].Line, marker) {
			seen[k] = true
			out = append(out, lint.Finding{Line: toks[k].Line + 1, Msg: msg})
		}
	}
	guard := func(k int) bool { return postpermission.Guard(toks, k) }
	for di, d := range decls {
		if !postpermission.Handler(d, toks) {
			continue
		}
		for _, h := range linescan.Unchecked(toks, decls, di, guard) {
			e := decls[h.Decl]
			if postpermission.Handler(e, toks) {
				continue
			}
			where := e.Name + "(), called from " + d.Name + "()"
			for k := e.Body[0]; k < e.Body[1]; k++ {
				call, daemon := hostCall(toks, k), daemonMake(toks, k)
				if !call && !daemon || guarded(toks, e, k) {
					continue
				}
				msg := fmt.Sprintf(hostMsg, toks[k].Text, where)
				if daemon {
					msg = fmt.Sprintf(daemonMsg, where)
				}
				add(k, strings.Replace(msg, "in this method", "in either method", 1))
			}
		}
	}
	for di, d := range decls {
		if !callbacks.Lifecycle[d.Name] || d.Anonymous || postpermission.Handler(d, toks) {
			continue
		}
		for _, h := range linescan.Helpers(toks, decls, di) {
			e := decls[h.Decl]
			if callbacks.In(callbacks.Detached(toks, d.Body), h.At) || postpermission.Handler(e, toks) || callbacks.Lifecycle[e.Name] {
				continue
			}
			for k, skip := e.Body[0], callbacks.Detached(toks, e.Body); k < e.Body[1]; k++ {
				if daemonMake(toks, k) && !callbacks.In(skip, k) {
					add(k, fmt.Sprintf(engineMsg, e.Name+"(), called from "+d.Name+"()"))
				}
			}
		}
	}
	return out
}

// namesPlatform: the tokens name a platform type or import javax.baja.platform.
func namesPlatform(toks []javasrc.Token) bool {
	for k, t := range toks {
		if platformTypes[t.Text] || t.Text == "platform" && k >= 2 && toks[k-1].Text == "." && toks[k-2].Text == "baja" {
			return true
		}
	}
	return false
}

// hostCall: toks[k] is a host method called on a receiver.
func hostCall(toks []javasrc.Token, k int) bool {
	return hostCalls[toks[k].Text] && k > 0 && toks[k-1].Text == "." && k+1 < len(toks) && toks[k+1].Text == "("
}

// daemonMake: toks[k] is PlatformDaemon in `PlatformDaemon.make(`.
func daemonMake(toks []javasrc.Token, k int) bool {
	return toks[k].Text == "PlatformDaemon" && k+3 < len(toks) && toks[k+1].Text == "." && toks[k+2].Text == "make" &&
		toks[k+3].Text == "("
}

// guarded: a permission check comes before token k in the body of d.
func guarded(toks []javasrc.Token, d javasrc.Decl, k int) bool {
	for j := d.Body[0]; j < k; j++ {
		if postpermission.Guard(toks, j) {
			return true
		}
	}
	return false
}
