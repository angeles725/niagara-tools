// Package trustalltls is lint-trust-all-tls (issue #1237): module code that turns TLS checking off or carries its own
// key store. A station's client socket factory never approves a host by default
// (sources/decompiled/nre-ext/com/tridium/crypto/core/io/CryptoCoreClientSocketFactory.java:36 starts with a
// DefaultExemptionApprover that returns false); the always-true approver is installed only in bootstrap mode
// (niagaraDriver BNiagaraStation.java:549-570, TransientExemptionApprover.java:6-13). A module that brings its own
// trust manager, an always-true hostname verifier or approver, or its own key store gives that up for good
// (corpus B1479 §1479.2, tool proposal K1). toolbelt/lint-trust-all-tls.sh is the wrapper and its header is the
// user-facing contract; the guide is types/security.md § 10.1.
//
// A per-file rule over *.java, srcTest/, a part's own test/ and build/ and every -wb part not read. Java is read as
// javasrc tokens (comments blanked, a literal one token). FAIL rows:
//   - a class that implements X509TrustManager or extends X509ExtendedTrustManager, and `new` of either with a body;
//   - setDefaultHostnameVerifier( or setHostnameVerifier( whose argument is a lambda returning true, an anonymous
//     HostnameVerifier that only returns true, an ALLOW_ALL constant or the name of an always-true verifier the file
//     declares (named.go), and a class implementing HostnameVerifier whose verify() only returns true;
//   - a class that implements ExemptionApprover (or `new` of it with a body), and any setExemptionApprover( call;
//   - KeyStore.getInstance( in a file that also calls .load( with a first argument other than null.
//
// A `// lint-ok: <reason>` comment line directly above the row's line turns it into a WARN that prints the reason.
package trustalltls

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-trust-all-tls"

// Spec registers the rule: [--strict] [--] <src-root>, FAIL rows (exit 1), a waived row a WARN (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-trust-all-tls.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

const (
	guide = "(types/security.md § 10.1)"
	tail  = "; a module takes TLS from the platform (CertManagerFactory.getInstance().getClientSocketFactory(...)) and carries no trust or key store of its own:" +
		` remove it, or put "// lint-ok: <reason>" on the line above ` + guide
	whyTM = "a module-owned trust manager decides which certificates the module accepts in place of the station's trust store"
	whyEA = "it decides which unapproved hosts the station accepts, and the platform installs an always-approving one only in bootstrap mode"
	whyHV = "every host name is accepted"
)

// wbPart is a path inside a -wb part: client-side Workbench code is out of scope (issue #1237).
var wbPart = regexp.MustCompile(`(^|/)[^/]+-wb/`)

// marker is the waiver text of a comment: the word, a colon, then a reason (captured).
var marker = regexp.MustCompile(`lint-ok:[ \t]+(\S.*)$`)

// Check reports every pattern of the package comment, in line order.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	if wbPart.MatchString(f.Path) {
		return nil, nil
	}
	toks := javasrc.Tokens(f.Stripped())
	var rows []row
	rows = append(rows, classRows(toks)...)
	rows = append(rows, anonymousRows(toks)...)
	rows = append(rows, callRows(toks, namedVerifiers(toks, javasrc.Decls(toks)))...)
	rows = append(rows, keyStoreRows(toks)...)
	sortRows(rows)
	out := make([]lint.Finding, 0, len(rows))
	for _, r := range rows {
		if reason, ok := waiver(f, r.line); ok {
			out = append(out, lint.Finding{Severity: lint.Warn, Line: r.line, Msg: "waived (" + reason + "): " + r.what + " " + guide})
			continue
		}
		out = append(out, lint.Finding{Line: r.line, Msg: r.what + tail})
	}
	return out, nil
}

// row is one finding before the waiver is applied: its 1-based line and what it says.
type row struct {
	line int
	what string
}

func sortRows(rows []row) {
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && rows[j].line < rows[j-1].line; j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}

// waiver: the line above 1-based line holds only a // comment that carries a marker with a reason. The comment-only
// test reads the stripped line, so a line inside a text block never counts.
func waiver(f *javasrc.File, line int) (string, bool) {
	if line < 2 {
		return "", false
	}
	above := strings.TrimSpace(f.Raw[line-2])
	if !strings.HasPrefix(above, "//") || strings.TrimSpace(f.Stripped()[line-2]) != "" {
		return "", false
	}
	m := marker.FindStringSubmatch(above)
	if m == nil {
		return "", false
	}
	return strings.TrimSpace(m[1]), true
}
