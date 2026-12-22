// Package ledgercheck is ledger-check: a client's VERSION-LEDGER.md checked against the kit's
// templates/VERSION-LEDGER.md (audit 2026-10-03 A9; the 2026-09-26 version-defect-ledger retro, Δ1). The contract is read
// from the template itself, never restated here: its title, its `##` sections, the Versions table header and the
// Status vocabulary of its "`Status` is one of ..." sentence. Run it through toolbelt/ledger-check.sh, which points
// LEDGER_CHECK_TEMPLATE at the kit's template.
//
//	LC1  the first non-empty line is not a `# VERSION-LEDGER` title                    FAIL
//	LC2  a `##` section of the template is missing                                      FAIL
//	LC3  the Versions table header is not the template's, cell for cell                 FAIL
//	LC4  a Versions row with another cell count, or an empty Module or Version cell     FAIL
//	LC5  a Status outside the template's vocabulary                                     FAIL
//	LC6  a Date that is not a real YYYY-MM-DD date                                      FAIL
//	LC7  a Class that is neither — nor a class of the ledger's Root-cause classes table FAIL
//	LC8  a Defect found with Root cause or Class left —                                 FAIL
//	LC9  a template placeholder left in a Versions row: the template's sample row       WARN
//	     (not checked further), or a cell equal to its placeholder cell (still checked)
//	LC10 a Niagara cell that is not empty, —, a placeholder or a version X.Y.Z[.W]       FAIL
//
// The Niagara column is optional: a ledger whose header is the template's without it is read as before (niagara.go).
//
// The header row (first, or repeated after a blank line) and every separator row of the Versions section are not data
// rows.
//
// Rows: "<FAIL|WARN>  ledger-check  <file>[:<line>]  LC<n>: <reason>". Exit 0 clean or WARN-only, 1 any FAIL, 3
// usage, an unreadable ledger, or a template that cannot be read or holds no Versions table or Status sentence.
package ledgercheck

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

// TemplateEnv names the template path the toolbelt wrapper sets; --template overrides it.
const TemplateEnv = "LEDGER_CHECK_TEMPLATE"

const usage = "usage: ledger-check.sh [--template <VERSION-LEDGER template>] <VERSION-LEDGER.md>\n"

const none = "—"

// Main runs ledger-check.
func Main(args []string, s cli.Stdio) int {
	tpl := s.Env(TemplateEnv)
	var file string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--template" && i+1 < len(args):
			i++
			tpl = args[i]
		case strings.HasPrefix(a, "-") || file != "":
			fmt.Fprint(s.Err, usage)
			return 3
		default:
			file = a
		}
	}
	if file == "" {
		fmt.Fprint(s.Err, usage)
		return 3
	}
	if tpl == "" {
		fmt.Fprintf(s.Err, "ledger-check: no template (set %s or pass --template)\n", TemplateEnv)
		return 3
	}
	c, err := readContract(tpl)
	if err != nil {
		fmt.Fprintf(s.Err, "ledger-check: %v\n", err)
		return 3
	}
	b, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(s.Err, "ledger-check: cannot read %s: %v\n", file, err)
		return 3
	}
	rows := check(c, file, strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"))
	code := 0
	for _, r := range rows {
		fmt.Fprintln(s.Out, r)
		if strings.HasPrefix(r, "FAIL") {
			code = 1
		}
	}
	return code
}

// check is every row of the ledger, in line order (the section rows, which have no line, first).
func check(c contract, file string, lines []string) []string {
	var out []string
	add := func(sev string, line int, msg string) {
		at := file
		if line > 0 {
			at += ":" + strconv.Itoa(line)
		}
		out = append(out, sev+"  ledger-check  "+at+"  "+msg)
	}
	first := 0
	for first < len(lines) && strings.TrimSpace(lines[first]) == "" {
		first++
	}
	// Mutation: LC1-title -- a file with another title is not a version ledger
	if first >= len(lines) || !strings.HasPrefix(lines[first], "# VERSION-LEDGER") {
		add("FAIL", first+1, "LC1: the first line is not a `# VERSION-LEDGER` title")
	}
	have := map[string]bool{}
	for _, l := range lines {
		if strings.HasPrefix(l, "## ") {
			have[strings.TrimSpace(l)] = true
		}
	}
	for _, sec := range c.sections {
		// Mutation: LC2-section -- a ledger without its Open items section loses the per-client aggregate
		if !have[sec] {
			add("FAIL", 0, "LC2: no `"+sec+"` section (templates/VERSION-LEDGER.md)")
		}
	}
	classes := map[string]bool{}
	if at := tableAfter(lines, "## Root-cause classes"); at >= 0 {
		for _, l := range lines[at+1:] {
			if !strings.HasPrefix(strings.TrimSpace(l), "|") {
				break
			}
			if cl := cells(l); !separator(cl) {
				classes[cl[0]] = true
			}
		}
	}
	at := tableAfter(lines, "## Versions")
	if at < 0 {
		return out // LC2 named the missing section; with the heading there and no table, there is no row to read
	}
	// Mutation: LC3-header -- a reordered header reads every row's cells into the wrong columns
	hdr, sample := c.header, c.sample
	if sameCells(cells(lines[at]), c.legacy) {
		hdr, sample = c.legacy, c.legacyS
	}
	if !sameCells(cells(lines[at]), hdr) {
		add("FAIL", at+1, "LC3: the Versions table header differs from the template's (| "+strings.Join(c.header, " | ")+" |)")
		return out
	}
	col := map[string]int{}
	for i, h := range hdr {
		col[h] = i
	}
	for _, i := range versionRows(lines) {
		r := cells(lines[i])
		// Mutation: LC-reheader -- a repeated header row read as data FAILs LC5/LC6 on the column names
		if i == at || separator(r) || sameCells(r, c.header) || sameCells(r, c.legacy) {
			continue // the header (first or repeated after a blank line) and every separator row are not data
		}
		n := i + 1
		if len(r) != len(hdr) {
			add("FAIL", n, fmt.Sprintf("LC4: row has %d cells, want %d", len(r), len(hdr)))
			continue
		}
		checkRow(c, r, sample, col, classes, func(sev, msg string) { add(sev, n, msg) })
	}
	return out
}
