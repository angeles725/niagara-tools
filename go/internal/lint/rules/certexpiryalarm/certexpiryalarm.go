// Package certexpiryalarm is lint-cert-expiry-alarm (issue #1244): a station file whose certificate has an expiry point
// with no alarm extension. A station creates one expiry point per certificate its services use and puts no alarm on it
// (nss BCertificateInfo.java:63: the expiry property defaults to a bare BCertificateExpiryPoint); the palette's
// ExpiryAlarmExt alarms under 30 days and faults under 0 (nss module.palette:12-36), and adding it is a manual step
// (StationSecurity/SettingUpAlarmingForCertificateExpi guide, lines 7 and 21-23). The lab station's default certificate
// had expired 73 days with no alarm (live checks of 2026-11-30, rows 16 and 17). Corpus B1479 §1479.5, tool proposal
// K2. toolbelt/lint-cert-expiry-alarm.sh is the wrapper and its header is the user-facing contract; the guide is
// types/security.md § 10.1.
//
// It is a lint.TreeRule over each station directory, as lint-mqtt-tls-port is: every *.bog under it, read through
// xmlsrc (a zipped bog through its file.xml member). Types are resolved through the m="prefix=module" declarations of the
// bog, never by a fixed prefix: a certificate is a <p> of type CertificateInfo of module nss and its alarm extension a
// child of type AlarmSourceExt of module alarm. One WARN per certificate whose expiry point (the child slot "expiry") has
// no such child, or has no expiry slot at all; one WARN at the Services slot when the bog has a Services container and
// no nss:SecurityService anywhere.
package certexpiryalarm

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/xmlsrc"
)

// ID is the lint name n4lint accepts and every row prints in its check column.
const ID = "lint-cert-expiry-alarm"

// Spec registers the rule: [--strict] [--] <station-dir>... (each on its own), WARN rows (exit 1 under --strict), left
// out of n4lint --all (its roots are station directories, not source roots).
func Spec() lint.Spec {
	return lint.Spec{Tree: rule{}, Mode: lint.Each, ModuleRoot: true, Usage: "usage: lint-cert-expiry-alarm.sh [--strict] <station-dir>...",
		Select:     lint.Selection{Names: []string{"*.bog"}},
		EmptyError: lint.EmptyRow{Msg: "no *.bog under the root (wrong path: pass a station directory)"}}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

const (
	secModule   = "nss"
	alarmModule = "alarm"
	guide       = "(types/security.md § 10.1)"
	step        = "in Workbench drag the nss palette's CertificateAlarms/ExpiryAlarmExt onto the certificate's Expiry slot " + guide
)

// CheckTree reads each bog; a malformed or unreadable one fails the scan (exit 3) after the other bogs' rows.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	var bad error
	for _, f := range files {
		doc, err := xmlsrc.Open(f.Path)
		if err != nil {
			bad = err
			continue
		}
		for _, w := range lint.XMLWarnings(doc) {
			w.Path = f.Path
			out = append(out, w)
		}
		out = append(out, check(f.Path, doc)...)
	}
	return out, bad
}

// moduleOf resolves the prefix of a type "prefix:Name" through the bog's declarations: the module and the type name.
func moduleOf(modules map[string]string, t string) (module, name string) {
	prefix, name, ok := strings.Cut(t, ":")
	if !ok {
		return "", ""
	}
	return modules[prefix], name
}

func check(path string, doc *xmlsrc.Doc) []lint.Finding {
	elems := doc.Elements()
	modules := map[string]string{} // prefix -> module
	for _, e := range elems {
		if m, ok := e.Attr("m"); ok {
			for _, decl := range strings.Fields(m) {
				if p, mod, ok := strings.Cut(decl, "="); ok {
					modules[p] = mod
				}
			}
		}
	}
	var out []lint.Finding
	services, haveSecurity := -1, false
	for i, e := range elems {
		if e.Name != "p" {
			continue
		}
		if n, _ := e.Attr("n"); n == "Services" && services < 0 {
			services = i
		}
		t, _ := e.Attr("t")
		switch mod, name := moduleOf(modules, t); {
		case mod == secModule && name == "SecurityService":
			haveSecurity = true
		case mod == secModule && name == "CertificateInfo":
			if row, ok := certificate(path, doc, modules, i); ok {
				out = append(out, row)
			}
		}
	}
	if services >= 0 && !haveSecurity {
		out = append(out, lint.Finding{Path: path, Line: elems[services].Line,
			Msg: "no nss:SecurityService under Services: the certificate expiry points cannot exist, so nothing warns before a certificate expires; " +
				"add it from the nss palette, then drag the CertificateAlarms/ExpiryAlarmExt onto each certificate's Expiry slot " + guide})
	}
	return out
}

// certificate is the row for the CertificateInfo at index i when its expiry point holds no alarm source extension; the
// row is at the expiry element, or at the certificate when it has no expiry slot.
func certificate(path string, doc *xmlsrc.Doc, modules map[string]string, i int) (lint.Finding, bool) {
	elems := doc.Elements()
	line := elems[i].Line
	for _, c := range doc.Children(i) {
		if n, _ := elems[c].Attr("n"); n != "expiry" || elems[c].Name != "p" {
			continue
		}
		line = elems[c].Line
		for _, k := range doc.Children(c) {
			t, _ := elems[k].Attr("t")
			if mod, name := moduleOf(modules, t); mod == alarmModule && name == "AlarmSourceExt" {
				return lint.Finding{}, false
			}
		}
	}
	alias := doc.SlotValue(i, "alias")
	slot := doc.SlotPath(i)
	if alias == "" {
		alias = slot[strings.LastIndex(slot, "/")+1:]
	}
	return lint.Finding{Path: path, Line: line, Msg: "certificate " + alias + " (" + slot + "): its expiry point has no alarm extension, " +
		"so nothing warns before it expires; " + step}, true
}
