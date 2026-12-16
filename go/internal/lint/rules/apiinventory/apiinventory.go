// Package apiinventory is api-inventory (issue #1266, module-api-conformance-2026-11-30 §1-§3, §6 K10): the Niagara API surface of a
// module, for an upgrade review that used to start from zero. toolbelt/api-inventory.sh is the wrapper and its header the user-facing
// contract; the guide is types/module-wiring.md § Deprecated API.
//
// A RootRule over the module root's *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens, so a name in
// a comment or a string is never one. It prints the imports ranked by package, every com.tridium use (an import or a fully qualified
// name) with whether the module README names it, the uses of an API deprecated in --version (and in --next: the entries that version
// adds), and every reflection use; then one SUMMARY row. Every row is INFO, ADVISORY or SUMMARY: it reads, it fixes nothing, and the
// exit is 0, 3 on a usage or environment error, a root with no *.java included (a wrong path is no empty inventory).
//
// --state-line ends the report with one more row, INFO api-state, whose message is the api_inventory field of the module's BUILD-STATE
// envelope (`api_inventory: <the summary>`): the tool prints it, the author pastes it (the run stays read-only).
//
// --next-pages checks imported javax.baja classes against a local, version-pinned bajadoc class index.
package apiinventory

import (
	"errors"
	"os"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the name n4lint accepts; the check columns of the rows are api-package, api-tridium, api-deprecated, api-reflection and
// api-inventory (the summary).
const ID = "api-inventory"

const usage = "usage: api-inventory.sh [--version <v>] [--next <w>] [--next-pages <file>] [--data <dir>] [--state-line] <module-root>"

// Spec registers the rule: [--version <v>] [--next <w>] [--next-pages <file>] [--data <dir>] <module-root>, left out of n4lint --all (a module root).
func Spec() lint.Spec {
	return lint.Spec{Root: rule{}, Mode: lint.Valued, Options: []string{"--data", "--version", "--next", "--next-pages"}, Flags: []string{"--state-line"}, ModuleRoot: true, Usage: usage,
		EmptyError: lint.EmptyRow{Msg: "no *.java under a part's src/ (wrong path: pass the module root)"}}
}

// rule is the registered rule (no deprecated lists), or the one Configure builds.
type rule struct {
	pages         *pageIndex
	dep           lint.RootRule // lint-deprecated-api configured for --version and --next, nil with no --version
	version, next string
	stateLine     bool // --state-line: end with the api_inventory row (the field of the module's BUILD-STATE envelope)
}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Info }

func last(vals []string) string {
	if len(vals) == 0 {
		return ""
	}
	return vals[len(vals)-1]
}

// Configure reads the options and the flag and configures lint-deprecated-api with them (its errors, an unknown version, are printed
// as they are).
func (rule) Configure(a lint.Args) (lint.Configured, error) {
	r := rule{version: last(a.Values["--version"]), next: last(a.Values["--next"]), stateLine: a.Flags["--state-line"]}
	pages := a.Values["--next-pages"]
	if len(pages) != 0 && r.next == "" {
		return nil, errors.New("api-inventory: --next-pages needs --next\n")
	}
	if r.version == "" {
		if r.next != "" {
			return nil, errors.New("api-inventory: --next needs --version\n")
		}
		return r, nil
	}
	c, err := depRule().(lint.Configurer).Configure(a)
	if err != nil {
		return nil, err
	}
	r.dep = c.(lint.RootRule)
	if len(pages) != 0 {
		r.pages, err = loadPages(last(pages), last(a.Values["--data"]), c)
		if err != nil {
			return nil, err
		}
	}
	return r, nil
}

// CheckRoot reads every Java file under root.
func (r rule) CheckRoot(root string) ([]lint.Finding, error) {
	files, err := lint.Walk(root, lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()})
	if err != nil {
		return nil, errors.New("cannot list every file under " + root + ": " + err.Error())
	}
	if len(files) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	var scans []fileScan
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.New("cannot scan " + path + ": " + err.Error())
		}
		lines, _ := javasrc.Lines(bytesReader(data))
		scans = append(scans, scan(javasrc.NewFile(path, lines), r.pages != nil))
	}
	dep, err := r.deprecated(root)
	if err != nil {
		return nil, err
	}
	return report(root, r, scans, dep), nil
}
