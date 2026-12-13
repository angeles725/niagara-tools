// Package powersafewrite is lint-power-safe-write (issue #1324, corpus B1487 §1487.3 and §1487.4): a module that rewrites a file
// of the station with a plain output stream. A power cut during the write leaves a half-written file and the old copy is gone once
// the stream is open; no part of the platform protects a module file (the DataRecoveryService records only the component, history
// and alarm spaces). The station's own save writes a temp file, syncs and renames (XWriter.java:501-523), and
// BPlatformService.powerSafeSave is the platform's recipe (BPlatformService.java:211-225). toolbelt/lint-power-safe-write.sh is the
// wrapper and its header is the user-facing contract; the guide is types/logic.md § Atomic file replace.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens. The class writes a
// station file when it names a station-file anchor: a string literal holding file:^ or ^^, a getStationHome, BIFile, BFileSpace or
// BDirectory name. A write is new FileOutputStream( or new FileWriter(, Files.write(, Files.writeString( or Files.newOutputStream(,
// or <name>.getOutputStream( on a name the file declares BIFile or BFile (a servlet response's stream is not read). The write is
// safe when the class holds all three of: a temp file (a string literal naming tmp or temp, or createTempFile), a sync (a sync( or
// force( call) and a move (move(, renameTo( or ATOMIC_MOVE); powerSafeSave counts as all three. A row names what is missing, at the
// write. A `persistence:` line in the nearest MODULE-MAP.md, or `// power-safe-ok: <reason>` on the line above the write, waives it.
//
// Limits: one class, no data flow: a temp file, sync and move in another class, and a write whose path is built far from the anchor,
// are not seen or not judged; a path with no anchor in the class (a system temp file) is not a station file.
package powersafewrite

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-power-safe-write"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-power-safe-write.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var marker = regexp.MustCompile(`power-safe-ok:[ \t]+\S`)

const tail = ": a power cut during the write leaves a half-written file and the old copy is gone once the stream is open, and the " +
	"recovery service records no module file -- write <name>.tmp, sync it (getFD().sync() or FileChannel.force), then move it over " +
	"the target, put \"// power-safe-ok: <reason>\" on the line above, or declare persistence: <where> in MODULE-MAP.md " +
	"(types/logic.md § Atomic file replace)"

// Check reports each in-place write of a station file in a class that lacks the temp file, the sync or the move.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	if !linescan.StationFile(toks) {
		return nil, nil
	}
	writes := writeCalls(toks)
	missing := missingSteps(toks)
	if len(writes) == 0 || len(missing) == 0 {
		return nil, nil
	}
	if ok, err := lint.PersistenceAbove(f.Path); err != nil || ok {
		return nil, err
	}
	var out []lint.Finding
	for _, w := range writes {
		if !linescan.WaivedAbove(f, w.line, marker, false) {
			out = append(out, lint.Finding{Line: w.line + 1, Msg: "in-place-write: " + w.call + " writes a station file with no " + sentence(missing) + " in the class" + tail})
		}
	}
	return out, nil
}

// sentence joins the missing steps: "no x", "x and no y" form is built by the caller's "no" prefix on each.
func sentence(missing []string) string {
	if len(missing) == 1 {
		return missing[0]
	}
	return strings.Join(missing[:len(missing)-1], ", no ") + " and no " + missing[len(missing)-1]
}
