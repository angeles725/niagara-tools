// Package deprecatedapi is lint-deprecated-api (issue #1255, module-api-conformance-2026-11-30 §2, §6 K1): a module that uses an
// API deprecated in the Niagara version it is built for, or that will be after the next one. Each version has a bajadoc
// deprecated list (4.13.2.18: 189 entries, 4.14.0.162: 208, 4.15.6.20: 1,224, 923 of the new ones under javax.baja.bacnet) and
// nothing told a module author; a review of two production modules had to write its own parser to learn that both were clean.
// toolbelt/gen-deprecated-api.sh rebuilds data/deprecated-api/<version>.tsv from the bajadoc copies; toolbelt/lint-deprecated-api.sh
// is the wrapper and its header is the user-facing contract; the guide is types/module-wiring.md § Deprecated API.
//
// A RootRule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. --version names the
// build's target (a registered version, or its major.minor: 4.14), --next the version after it. FAIL: an import of a deprecated
// type, and a use whose receiver resolves to the class of a deprecated member (scan.go) with the same arity: a static call or
// field through an imported class (explicit, or a wildcard whose package holds an entry), an instance call on a name the file
// declares with such a class, an unqualified, this. or super. call in a class that extends one, a constructor, an in-file
// subclass followed to its imported superclass. WARN, with --next: the same for an entry that the next list adds. The first row is
// an ADVISORY row naming the lists used. A receiver that does not resolve is not judged (a name-only match is noise: 24 such
// pairs in the research probe were all false). The row prints the page's deprecation text.
//
// A call whose argument for a Collection parameter is a class literal or an array is another overload (args.go); when the
// file does not show the argument's type the row is a WARN that says so.
//
// Limits: a regex-level resolver, not a compiler: a name that is a field of a superclass in another file, a lambda parameter, an
// overload that differs only by parameter types and a deprecated member reached through a call chain are not resolved.
package deprecatedapi

import (
	"errors"
	"os"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-deprecated-api"

const usage = "usage: lint-deprecated-api.sh [--strict] --version <version> [--next <version>] [--data <dir>] <src-root>"

// Spec registers the rule: --version <v> [--next <w>] [--data <dir>] [--strict] <src-root>; a root with no *.java is clean (report-module
// runs it on every artifact).
func Spec() lint.Spec {
	// ModuleRoot only keeps it out of n4lint --all: it needs --version, which --all cannot give; it runs by name.
	return lint.Spec{Root: rule{}, Mode: lint.Valued, Options: []string{"--data", "--version", "--next"}, ValuedStrict: true, EmptyOK: true,
		ModuleRoot: true, BarePathRow: true, Usage: usage}
}

// rule is the registered rule (no lists), or the one Configure builds from the options.
type rule struct{ cur, next *list }

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

func last(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return vals[len(vals)-1]
}

// Configure loads the lists of --version and --next from --data.
func (rule) Configure(a lint.Args) (lint.Configured, error) {
	dir, v, w := last(a.Values["--data"]), last(a.Values["--version"]), last(a.Values["--next"])
	if v == "" { // a root with no *.java is clean without it (report-module runs the rule on every artifact): CheckRoot says it is missing
		return rule{}, nil
	}
	if dir == "" {
		return nil, errors.New("lint-deprecated-api: no --data <dir> (toolbelt/lint-deprecated-api.sh passes the kit's data/deprecated-api)\n")
	}
	r := rule{}
	for _, c := range []struct {
		name string
		to   **list
	}{{v, &r.cur}, {w, &r.next}} {
		if c.name == "" {
			continue
		}
		full, err := resolve(dir, c.name)
		if err != nil {
			return nil, err
		}
		if *c.to, err = load(dir, full); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// NextVersion returns the exact release selected by Configure, including for a major.minor alias.
// An inventory must use that same release for its page list, not resolve the directory a second time.
func NextVersion(c lint.Configured) string {
	r, ok := c.(rule)
	if !ok || r.next == nil {
		return ""
	}
	return r.next.version
}

// CheckRoot checks every Java file under root against the lists.
func (r rule) CheckRoot(root string) ([]lint.Finding, error) {
	files, err := lint.Walk(root, lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()})
	if err != nil {
		return nil, errors.New("cannot list every file under " + root + ": " + err.Error())
	}
	if len(files) == 0 {
		return nil, nil
	}
	if r.cur == nil {
		return nil, errors.New("no --version: " + usage)
	}
	out := []lint.Finding{{Severity: lint.Advisory, Path: root, Msg: "checked against the deprecated list of Niagara " + r.cur.version + " (" +
		strconv.Itoa(r.cur.n) + " entries)" + nextNote(r.next)}}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return out, errors.New("cannot scan " + path + ": " + err.Error())
		}
		lines, _ := javasrc.Lines(bytesReader(data))
		f := javasrc.NewFile(path, lines)
		for _, u := range scan(f, r.cur) {
			out = append(out, finding(path, u, lint.Fail, "deprecated in Niagara "+r.cur.version))
		}
		if r.next == nil {
			continue
		}
		for _, u := range scan(f, r.next) {
			if !r.cur.byKey[u.e.kind+"\t"+u.e.member] {
				out = append(out, finding(path, u, lint.Warn,
					"deprecated in the next version, Niagara "+r.next.version+" (the build targets "+r.cur.version+")"))
			}
		}
	}
	return out, nil
}

func nextNote(n *list) string {
	if n == nil {
		return ""
	}
	return "; next Niagara " + n.version + " (" + strconv.Itoa(n.n) + " entries)"
}

// finding is the row of a use: sev, or a WARN that says why when another overload may be the one called.
func finding(path string, u use, sev lint.Severity, when string) lint.Finding {
	note := u.e.note
	if note == "" {
		note = "no replacement given"
	}
	msg := u.e.member + " is " + when + ": " + note + " (types/module-wiring.md § Deprecated API)"
	if u.unsure {
		sev, msg = lint.Warn, "the argument's type is not known from this file, so another overload may be the one called: "+msg
	}
	return lint.Finding{Severity: sev, Path: path, Line: u.line + 1, Msg: msg}
}
