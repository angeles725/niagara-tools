// Package silentprotection is lint-silent-protection: a protection trip that forces an output off or
// sheds a stage with no operator surface (no SUMMARY/OPERATOR status-or-reason slot written on its path,
// no console alarm). Port of the awk in toolbelt/lint-silent-protection.sh; the wrapper keeps the
// user-facing contract and its header documents the rule and its mutation pins.
//
// It is a lint.TreeRule although its rows are ordered by file: every file's check reads four indexes
// built from the whole tree first (surface slots, effect slots, fields written to a surface slot, alarm
// classes), so no file can be reported before every file was read. Matching keeps gawk's POSIX
// leftmost-longest semantics (regexp Longest) and C-locale bytes.
package silentprotection

import (
	"regexp"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// ID is the lint name printed in every row.
const ID = "lint-silent-protection"

// Spec registers the rule with the argument contract of toolbelt/lint-silent-protection.sh: a root
// with no .java file is the K20 ERROR row. The walk stops on an unreadable directory (scan_files_or_exit).
func Spec() lint.Spec {
	return lint.Spec{
		Tree:       rule{},
		Usage:      "usage: lint-silent-protection.sh [--strict] <java-src-dir>",
		Select:     lint.Selection{Names: []string{"*.java"}},
		EmptyError: lint.EmptyRow{Msg: "no Java sources found (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

func rx(s string) *regexp.Regexp { re := regexp.MustCompile(s); re.Longest(); return re }

// space is awk's [[:space:]] in the C locale.
const space = " \t\n\v\f\r"

var (
	ident     = rx(`^[A-Za-z_][A-Za-z0-9_]*`)
	identOnly = rx(`^[A-Za-z_][A-Za-z0-9_]*$`)
	dotIdent  = rx(`\.[A-Za-z_][A-Za-z0-9_]*$`)
	propName  = rx(`name[[:space:]]*=[[:space:]]*"([^"]*)"`)
	propFlags = rx(`flags[[:space:]]*=[[:space:]]*`)
	flagsVal  = rx(`^[^,)]*`)
	className = rx(`class[[:space:]]+([A-Za-z_][A-Za-z0-9_]*)`)
)

// CheckTree builds the tree-wide indexes, then checks every file in walk order and keeps the first row
// of each trip site.
func (rule) CheckTree(files []*javasrc.File) ([]lint.Finding, error) {
	ix := buildIndex(files)
	var out []lint.Finding
	seen := map[string]bool{}
	for _, f := range files {
		for _, fd := range ix.check(f) {
			fd.Path = f.Path
			if k := dedupeKey(fd); !seen[k] {
				seen[k] = true
				out = append(out, fd)
			}
		}
	}
	return out, nil
}

// dedupeKey is the trip site "<file>:<line>": one row per site (several *Inhibited methods returning
// the same private field report its declaration line once).
func dedupeKey(fd lint.Finding) string { return fd.Path + ":" + strconv.Itoa(fd.Line) }
