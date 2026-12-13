// Package backupexcluded is lint-backup-excluded-names (issue #1306, corpus B1486 §1486.2): module code that writes a file into the
// station folder under a name the online backup leaves out, so a restore loses it. The default exclude lists are
// *.hdb;*.adb;*.lock;*backup*;console.*;config.bog.b*;config_backup* and the folders history, alarm and webFileCache, plus
// dataRecovery when a DataRecoveryService exists; each pattern is a whole-name glob where * matches any run of characters
// (BBackupService.java:129-158, :241-262, name test :1002-1008; PatternFilter.java:56-99). A module's run-backup.json or mybackup.csv is
// missing from every file. toolbelt/lint-backup-excluded-names.sh is the wrapper and its header is the user-facing contract; the guide
// is types/logic-authoring.md § A module that keeps data must survive a restore.
//
// A per-file rule over *.java (srcTest/ and a part's own test/ and build/ not entered), read as javasrc tokens, in a class that names a
// station-file anchor (linescan.StationFile). excluded-name: a string literal that is a plausible file name or path (letters, digits, . _ - + and
// path separators, ending in an extension) whose last segment contains backup (any case: the filter's case sensitivity was not read),
// ends in .hdb, .adb or .lock, starts with console. or starts with config.bog.b. excluded-folder: a literal under file:^^ and one of the
// folders history, alarm, webFileCache or dataRecovery, or, with getStationHome in the class, a relative path whose first segment is one
// of them. file:^ is the shared folder, so file:^history is no row. A `// backup-excluded-ok: <reason>` comment line directly above the line
// waives it; a marker with no reason, a trailing one and one further up do not. One row per literal, at its line.
//
// Limits: literal names only, one class, no data flow: a name built at run time is not judged, and a text that looks like a file name
// (a lexicon key such as backup.ok) is a false positive the marker covers. A write that exports the file is not detected.
package backupexcluded

import (
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-backup-excluded-names"

// Spec registers the rule: [--strict] [--] <src-root>, WARN rows (exit 1 under --strict).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:       rule{},
		Mode:       lint.One,
		Usage:      "usage: lint-backup-excluded-names.sh [--strict] <src-root>",
		Select:     lint.Selection{Names: []string{"*.java"}, Prune: []string{"srcTest"}, PrunePaths: lint.PartOutputs()},
		EmptyError: lint.EmptyRow{Msg: "no *.java to scan (K20: wrong path or empty scaffold)"},
	}
}

type rule struct{}

func (rule) ID() string              { return ID }
func (rule) Severity() lint.Severity { return lint.Warn }

var (
	marker   = regexp.MustCompile(`backup-excluded-ok:[ \t]+\S`)
	fileLike = regexp.MustCompile(`^[A-Za-z0-9._+/\\:^-]*[A-Za-z0-9_-]\.[A-Za-z0-9]{1,6}$`)
)

const guide = "(types/logic-authoring.md § A module that keeps data must survive a restore)"

// Check reports each literal of a station-file class that names an excluded file or folder.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	toks := javasrc.Tokens(f.Stripped())
	if !linescan.StationFile(toks) {
		return nil, nil
	}
	home := false
	for _, t := range toks {
		home = home || t.Text == "getStationHome"
	}
	var out []lint.Finding
	for _, t := range toks {
		if t.Kind != javasrc.TokLiteral || !strings.HasPrefix(t.Text, `"`) {
			continue
		}
		text := strings.Trim(t.Text, `"`)
		msg := ""
		if folder := excludedFolder(text, home); folder != "" {
			msg = "excluded-folder: " + t.Text + " is under the station's " + folder + " folder and is left out of every online backup, so it is missing " +
				"after a restore (BBackupService.java:129-158): write it outside history, alarm, webFileCache and dataRecovery, put " +
				"\"// backup-excluded-ok: <reason>\" on the line above, or export it " + guide
		} else if pattern := excludedName(text); pattern != "" {
			msg = "excluded-name: " + t.Text + " matches the online backup's exclude pattern " + pattern + ": a file with that name in the station folder is " +
				"left out of every online backup, so it is missing after a restore (BBackupService.java:129-158): name it so no default exclude " +
				"matches, put \"// backup-excluded-ok: <reason>\" on the line above, or export it " + guide
		}
		if msg != "" && !linescan.WaivedAbove(f, t.Line, marker, false) {
			out = append(out, lint.Finding{Line: t.Line + 1, Msg: msg})
		}
	}
	return out, nil
}

var folders = map[string]bool{"history": true, "alarm": true, "webFileCache": true, "dataRecovery": true}

// excludedFolder is the excluded folder a path literal sits under, or "".
func excludedFolder(text string, home bool) string {
	rest, ok := strings.CutPrefix(text, "file:^^")
	if !ok {
		if !home || !strings.Contains(text, "/") {
			return ""
		}
		rest = text
	}
	first, _, _ := strings.Cut(rest, "/")
	if folders[first] && (ok || strings.Contains(rest, "/")) {
		return first
	}
	return ""
}

// excludedName is the default exclude pattern the last segment of a file-name literal matches, or "".
func excludedName(text string) string {
	if !fileLike.MatchString(text) {
		return ""
	}
	leaf := text[strings.LastIndexAny(text, `/\:^`)+1:]
	lower := strings.ToLower(leaf)
	switch {
	case strings.Contains(lower, "backup"):
		return "*backup*"
	case strings.HasSuffix(lower, ".hdb"):
		return "*.hdb"
	case strings.HasSuffix(lower, ".adb"):
		return "*.adb"
	case strings.HasSuffix(lower, ".lock"):
		return "*.lock"
	case strings.HasPrefix(lower, "console."):
		return "console.*"
	case strings.HasPrefix(lower, "config.bog.b"):
		return "config.bog.b*"
	}
	return ""
}
