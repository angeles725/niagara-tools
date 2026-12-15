// Package typespec is lint-type-spec (issue #1557): a module:Type that is not in the type registry of the Niagara
// version the module is
// built for. A type name invented in code (by a person or a model) or misspelled was found only when the module ran:
// Sys.getType threw,
// an agent never registered, a bog or palette entry loaded as an unresolved type. The registry is the module.xml of
// every module of the
// install, indexed by toolbelt/type-index.sh (go/internal/typeindex); this rule reads that index, never the install.
// toolbelt/lint-type-spec.sh is the wrapper and its header is the user-facing contract; the guide is
// types/module-wiring.md § 4.7.
//
// A per-file rule over *.java, *.js, *.bog, *.px, *.palette and module-include.xml (srcTest/ and a part's own test/ and
// build/ not
// entered), run alone with --version and, to name another place than the cache, --index-dir. A spec is a whole string
// literal of the form
// module:Type (a Type starts upper-case), or the type of a BQL from clause inside a literal, or, in a .bog, .px or
// palette, the t= and
// media= attributes (the module read through the m="prefix=module" declarations), or the type= of an <on> of
// module-include.xml.
// A spec in a type context (an argument of Sys.getType and the like, an @AgentOn, a BQL from clause, an XML attribute,
// baja.$ in script)
// is judged firmly: a module of the registry and a type it does not have is a FAIL (the nearest type names are given),
// a module the
// registry lacks a WARN. A spec in any other string is a WARN, and only when its module is in the registry (a string
// like "Mode:Auto"
// is no type). A module's own types are the <type name> lines of its module-include.xml files (found beside, above or
// among the
// sources); a spec of the module's own name that none declares is a FAIL, and when no module-include.xml is found
// nothing is judged
// about the own module. A `// type-spec-ok: <reason>` comment line directly above a Java or script line waives it.
//
// Limits: a spec built at run time is not read; a dependency floor is not checked (the index holds the dependencies of
// each module);
// a .px element named by its type (<Label>) is not resolved. No index is exit 4: the lint never passes without one.
package typespec

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// ID is the lint name printed in every row.
const ID = "lint-type-spec"

const files = "*.java, *.js, *.bog, *.px, *.palette or module-include.xml"

const usage = "usage: lint-type-spec.sh [--strict] --version <version> [--index-dir <dir>] <root>"

// selection is what the rule reads under a root.
var selection = lint.Selection{
	Names:      []string{"*.java", "*.js", "*.bog", "*.px", "*.palette", "module-include.xml"},
	Except:     []string{"*.min.js"},
	Prune:      []string{"srcTest", "node_modules", "build", "vendor", "dist"},
	PrunePaths: lint.PartOutputs(),
}

// Spec registers the rule: [--strict] --version <v> [--index-dir <d>] <root>. It takes a module or part root (not a
// source root), so
// n4lint --all leaves it out; it runs by name.
func Spec() lint.Spec {
	return lint.Spec{
		Root: rule{}, Mode: lint.Valued, Options: indexed.Options, ValuedStrict: true, ModuleRoot: true, Usage: usage,
		EmptyError: lint.EmptyRow{Msg: "no " + files + " to scan (K20: wrong path or empty scaffold)"},
	}
}

// rule is the registered rule (no index), or the one Configure builds.
type rule struct {
	x   *typeindex.Index
	own indexed.Own
}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Fail }

// Configure loads the index of --version and reads the module's own types under the root. With no --version it returns
// the rule
// unconfigured: an empty root is still the K20 row, and a root with files is the usage error (CheckRoot).
func (rule) Configure(a lint.Args) (lint.Configured, error) {
	if len(a.Values["--version"]) == 0 {
		return rule{}, nil
	}
	x, err := indexed.Load(ID, usage, a)
	if err != nil {
		return nil, err
	}
	return rule{x: x, own: indexed.ReadOwn(a.Roots[0])}, nil
}

// CheckRoot reads every selected file under root. A file that cannot be read or parsed fails the scan closed (exit 3)
// after the
// others were read.
func (r rule) CheckRoot(root string) ([]lint.Finding, error) {
	paths, err := lint.Walk(root, selection)
	if err != nil {
		return nil, errors.New("cannot list every file under " + root + ": " + err.Error())
	}
	if len(paths) == 0 {
		return nil, lint.ErrEmptyRoot
	}
	if r.x == nil {
		return nil, errNone
	}
	var out []lint.Finding
	var first error
	for _, path := range paths {
		fds, err := r.file(path)
		for _, fd := range fds {
			fd.Path = path
			out = append(out, fd)
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return out, first
}

// file reads one file and returns its findings.
func (r rule) file(path string) ([]lint.Finding, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot scan " + path + ": " + err.Error())
	}
	lines, _ := javasrc.Lines(bytes.NewReader(data))
	return r.check(javasrc.NewFile(path, lines))
}

var (
	marker  = regexp.MustCompile(`type-spec-ok:[ \t]+\S`)
	specRe  = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*):([A-Z][A-Za-z0-9_]*)$`)
	fromRe  = regexp.MustCompile(`(?i)\bfrom\s+([A-Za-z][A-Za-z0-9_]*):([A-Z][A-Za-z0-9_]*)`)
	guide   = " (types/module-wiring.md § 4.7)"
	errNone = errors.New("no --version <version>: the type index is per Niagara version\n" + usage)
)

// check reports each unknown spec of a file.
func (r rule) check(f *javasrc.File) ([]lint.Finding, error) {
	switch filepath.Ext(f.Path) {
	case ".java":
		return r.java(f), nil
	case ".js":
		return r.script(f), nil
	}
	return r.xml(f)
}

// judge is the finding for module:typ, or false when it is fine or not judged. strong is a type context.
func (r rule) judge(module, typ string, strong bool, line int) (lint.Finding, bool) {
	spec := module + ":" + typ
	if _, ok := r.x.Class(spec); ok || r.own.Types[module][typ] {
		return lint.Finding{}, false
	}
	fd := lint.Finding{Line: line, Severity: lint.Warn}
	switch {
	case r.own.Found && r.own.Types[module] != nil:
		fd.Msg = spec + " is not declared in this module's module-include.xml"
		fd.Severity = severity(strong)
	case r.x.HasModule(module):
		fd.Msg = spec + " is not a type of module " + module + " in the " + r.x.Version + " registry" +
			r.suggest(module, typ)
		fd.Severity = severity(strong)
	case strong:
		fd.Msg = spec + ": module " + module + " is not in the " + r.x.Version +
			" registry (not installed, or a misspelled module name)"
	default:
		return lint.Finding{}, false
	}
	fd.Msg += guide
	return fd, true
}

func severity(strong bool) lint.Severity {
	if strong {
		return lint.Fail
	}
	return lint.Warn
}

// suggest names the types of module nearest to typ: "; did you mean a, b or c?".
func (r rule) suggest(module, typ string) string {
	names := nearest(typ, r.x.Types, module+":")
	if len(names) == 0 {
		return ""
	}
	if len(names) == 1 {
		return "; did you mean " + names[0] + "?"
	}
	return "; did you mean " + strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1] + "?"
}
