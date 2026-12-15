package nonexistentapi

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

// rulesFS holds the API rows as data (issue #1576): rules/common.tsv for every target, rules/<version>.tsv for a
// target whose Niagara version starts with <version>. A new wrong-API finding is one row plus one golden case.
//
//go:embed rules/*.tsv
var rulesFS embed.FS

// VersionEnv names the target Niagara version (for example 4.15.6.20) whose <version>.tsv rows also apply.
const VersionEnv = "N4LINT_TARGET_VERSION"

var kinds = map[string]bool{"nonexistent": true, "renamed": true, "removed": true, "deprecated": true}

type apiRow struct {
	pattern  string
	toks     []string
	kind     string
	msg      string
	evidence string
	sev      lint.Severity
	where    string // file:line, for error messages and tests
}

// loadRows reads rules/common.tsv and every rules/<v>.tsv whose v prefixes version. A malformed row is an error
// naming its file and line: a data mistake never turns into a silent pass.
func loadRows(fsys fs.FS, version string) ([]apiRow, error) {
	names, err := fs.Glob(fsys, "rules/*.tsv")
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var rows []apiRow
	for _, name := range names {
		v := strings.TrimSuffix(path.Base(name), ".tsv")
		if v != "common" && (version == "" || !strings.HasPrefix(version, v)) {
			continue
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
				continue
			}
			r, err := parseRow(line)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %v", name, i+1, err)
			}
			r.where = fmt.Sprintf("%s:%d", name, i+1)
			rows = append(rows, r)
		}
	}
	return rows, nil
}

func parseRow(line string) (apiRow, error) {
	c := strings.Split(line, "\t")
	if len(c) != 5 {
		return apiRow{}, fmt.Errorf("%d columns, want 5 (pattern, kind, message, evidence, severity)", len(c))
	}
	r := apiRow{pattern: c[0], toks: strings.Fields(c[0]), kind: c[1], msg: c[2], evidence: c[3]}
	switch {
	case len(r.toks) == 0:
		return r, fmt.Errorf("empty pattern")
	case !kinds[r.kind]:
		return r, fmt.Errorf("kind %q, want nonexistent, renamed, removed or deprecated", r.kind)
	case strings.TrimSpace(r.msg) == "":
		return r, fmt.Errorf("empty message")
	case !strings.Contains(r.evidence, "[ev: "):
		return r, fmt.Errorf("evidence %q has no [ev: ...] citation", r.evidence)
	}
	switch c[4] {
	case "FAIL":
		r.sev = lint.Fail
	case "WARN":
		r.sev = lint.Warn
	default:
		return r, fmt.Errorf("severity %q, want FAIL or WARN", c[4])
	}
	return r, nil
}

// targetRows loads the embedded rows for the version in VersionEnv.
func targetRows() ([]apiRow, error) { return loadRows(rulesFS, os.Getenv(VersionEnv)) }

// matchRows reports each line where a row's tokens appear in order, starting at an identifier: one row per line.
func matchRows(toks []javasrc.Token, rows []apiRow) []lint.Finding {
	var out []lint.Finding
	seen := map[string]bool{}
	for k, t := range toks {
		if t.Kind != javasrc.TokIdent {
			continue
		}
		for _, r := range rows {
			key := fmt.Sprint(t.Line, r.where)
			if at(toks, k, r.toks) && !seen[key] {
				seen[key] = true
				out = append(out, lint.Finding{Line: t.Line + 1, Severity: r.sev, Msg: r.msg})
			}
		}
	}
	return out
}

func at(toks []javasrc.Token, k int, want []string) bool {
	if k+len(want) > len(toks) {
		return false
	}
	for i, w := range want {
		if toks[k+i].Text != w {
			return false
		}
	}
	return true
}
