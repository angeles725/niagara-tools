// Package linktargetflags is lint-link-target-flags: flags on linked slots, READONLY on a link-in target
// (LTF1) and TRANSIENT on an operator mode/HOA slot (LTF2). Port of toolbelt/lint-link-target-flags.sh (one
// awk run per file plus an awk harvest of the --wiring-map Table 2); the wrapper keeps the user-facing
// contract and its header documents the rule and its mutation pins.
//
// It is a per-file lint.Rule (comment blocks on raw lines, annotations on code: see Check) and a
// lint.Configurer that reads the --wiring-map file before the walk. The map contract is the layout of
// toolbelt/generate-wiring-map.sh: a "## " section whose heading holds "Table 2", the section's first table
// row as its header (the Source column is the header cell starting with "Source", else the third), and
// backticked first-column slots whose Source cell names a source. Matching is ASCII under LC_ALL=C.
package linktargetflags

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/linescan"
)

// ID is the lint name printed in every row.
const ID = "lint-link-target-flags"

// Spec registers the rule with the argument contract of toolbelt/lint-link-target-flags.sh:
// [--wiring-map <file>] <java-src-dir> in any order, a fail-closed walk, and the K20 ERROR row.
func Spec() lint.Spec {
	return lint.Spec{
		Rule: &rule{}, NoStrict: true,
		Options:    []string{"--wiring-map"},
		Usage:      "usage: lint-link-target-flags.sh [--wiring-map <docs/wiring-map.md>] <java-src-dir>",
		Select:     lint.Selection{Names: []string{"*.java"}},
		EmptyError: lint.EmptyRow{Msg: "no Java sources found (K20: wrong path or empty scaffold)"},
	}
}

// rule holds the Table 2 link-in targets of the --wiring-map file (empty without one).
type rule struct{ targets map[string]bool }

func (*rule) ID() string              { return ID }
func (*rule) Severity() lint.Severity { return lint.Fail }

var (
	comment  = regexp.MustCompile(`^[[:space:]]*(//|/\*|\*)`)
	nameAttr = regexp.MustCompile(`name[[:space:]]*=[[:space:]]*"([^"]+)"`)
	linkText = regexp.MustCompile(`link-in|linked from|commissioning link|written by (a )?blink`)
	modeName = regexp.MustCompile(`(Mode|Hoa|HOA)[0-9]*$`)
	section  = regexp.MustCompile(`^##[[:space:]]`)
	slotCell = regexp.MustCompile("^`[A-Za-z_][A-Za-z0-9_]*`$")
	selfCell = regexp.MustCompile(`^\(?(self|self-set|n/a|none)\)?$`)
	letter   = regexp.MustCompile(`[a-z]`)
	// The class-comment marker (see harvest): a sentence of a comment block, its {@link ...} tags removed, a link
	// keyword (linkText, "link target", or link/links/linked within four words of from/into/to) and the slot
	// names in code formatting (`x` or {@code x}).
	linkTag  = regexp.MustCompile(`\{@link(plain)?[[:space:]][^}]*\}`)
	sentence = regexp.MustCompile(`\.([[:space:]]|$)|;|</?p>`)
	nameKey  = regexp.MustCompile(linkText.String() + `|link target|\blink(s|ed)?[[:space:]]([a-z0-9'_-]+[[:space:]]){0,4}(from|into|to)\b`)
	codeName = regexp.MustCompile("`([A-Za-z_][A-Za-z0-9_]*)`|\\{@code[[:space:]]+([A-Za-z_][A-Za-z0-9_]*)[[:space:]]*\\}")
)

const (
	ltf1 = `LTF1: link-in target "%s" (%s) carries READONLY -- LinkCheck refuses a READONLY target; declare it SUMMARY only and guard writes server-side`
	ltf2 = `LTF2: operator mode/HOA slot "%s" is TRANSIENT -- it reverts to its default on restart and a link re-pushes it; persist it`
)

// Configure reads the --wiring-map file. A path that is not a regular file is the bash lint's error; a
// file that cannot be read is an env error too (the bash awk printed its error and went on with no target).
func (*rule) Configure(a lint.Args) (lint.Configured, error) {
	path := a.Last("--wiring-map")
	if path == "" {
		return &rule{targets: map[string]bool{}}, nil
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: --wiring-map file not found: %s\n", ID, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: cannot read --wiring-map %s: %v\n", ID, path, err)
	}
	return &rule{targets: tableTwo(strings.TrimSuffix(string(data), "\n"))}, nil
}

// tableTwo is the awk harvest: the backticked first-column slots of each Table 2 section whose Source cell,
// lowered, trimmed and with backticks removed, names a source (a letter, and not _(fill)_, self, self-set,
// n/a or none, optionally parenthesised).
func tableTwo(text string) map[string]bool {
	targets := map[string]bool{}
	in2, header, scol := false, false, 3
	for _, ln := range strings.Split(text, "\n") {
		if section.MatchString(ln) {
			in2, header, scol = strings.Contains(ln, "Table 2"), false, 3
			continue
		}
		if !in2 || !strings.HasPrefix(ln, "|") {
			continue
		}
		c := strings.Split(ln, "|") // c[0] is the text before the leading pipe, as awk's c[1]
		if !header {
			header = true
			for k := 1; k < len(c); k++ {
				if strings.HasPrefix(trim(c[k]), "Source") {
					scol = k
				}
			}
			continue
		}
		slot, src := cell(c, 1), lower(cell(c, scol))
		src = trim(strings.ReplaceAll(src, "`", ""))
		if !slotCell.MatchString(slot) || !letter.MatchString(src) || src == "_(fill)_" || selfCell.MatchString(src) {
			continue
		}
		targets[strings.ReplaceAll(slot, "`", "")] = true
	}
	return targets
}

// cell is the trimmed k-th cell (0-based after the text before the leading pipe), "" past the last one.
func cell(c []string, k int) string {
	if k < len(c) {
		return trim(c[k])
	}
	return ""
}

// Check is the awk's line loop: a run of comment lines heads the @NiagaraProperty annotations after it
// (a blank line, code or another annotation ends it); an annotation is read until its parentheses close.
// The comment block is read on the raw lines (its text is the point); the annotation is read on code
// (linescan.Code: comments blanked, literal contents removed) for its marker, its parentheses and its flag
// tokens, and on the stripped lines (literal text kept) for its name. Truth fix 2026-10-24: the awk read the
// raw text, so a commented-out annotation, a flag word in a defaultValue string or in a comment inside the
// annotation, and a parenthesis in a string all counted as code.
func (r *rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	code, named := linescan.Code(f), f.Stripped()
	inProp, prevCmt := false, false
	buf, nbuf, cmt, pline := "", "", "", 0
	marked := map[string]bool{}
	for i, ln := range f.Raw {
		if prevCmt && !inProp && !comment.MatchString(ln) {
			harvest(cmt, marked) // the block ends here, at an annotation such as @NiagaraType too
		}
		switch {
		case inProp:
			buf, nbuf = buf+" "+code[i], nbuf+" "+named[i]
		case strings.Contains(code[i], "@NiagaraProperty"):
			inProp, buf, nbuf, pline = true, code[i], named[i], i+1
		case comment.MatchString(ln):
			if prevCmt {
				cmt += " " + ln
			} else {
				cmt = ln // a comment after a property starts a new block
			}
			prevCmt = true
			continue
		default:
			cmt, prevCmt = "", false
			continue
		}
		if strings.Count(buf, "(")-strings.Count(buf, ")") > 0 || !strings.Contains(buf, "(") {
			continue
		}
		if m := nameAttr.FindStringSubmatch(nbuf); m != nil {
			name := m[1]
			linked, mapped := linkText.MatchString(lower(cmt)), r.targets[name]
			if strings.Contains(buf, "READONLY") && (linked || mapped || marked[name]) {
				why := "wiring-map Table 2" // "(wiring-map Table 2)" is matched by report-module.sh and commissioning-verify.sh
				switch {
				case linked:
					why = "link comment"
				case !mapped:
					why = "class comment"
				}
				out = append(out, lint.Finding{Line: pline, Msg: fmt.Sprintf(ltf1, name, why)})
			}
			if strings.Contains(buf, "TRANSIENT") && strings.Contains(buf, "OPERATOR") &&
				(modeName.MatchString(name) || strings.HasPrefix(name, "hoa")) {
				out = append(out, lint.Finding{Line: pline, Msg: fmt.Sprintf(ltf2, name)})
			}
		}
		inProp, buf, nbuf, pline, prevCmt = false, "", "", 0, false // cmt kept: a block heads its run of properties
	}
	return out, nil
}

// harvest adds to marked the slots a comment block names as link targets, so a class javadoc keeps marking
// them past the @NiagaraType line that ends its block (r10 ltf1-marker-reset). In each sentence that holds a
// link keyword, every keyword marks one slot in code formatting: the last one before a "from" keyword ("`status`
// is linked from ...", "({@code status}) that the integrator links from ..."), else the first one after the
// keyword ("links control points into {@code status}"), else the nearest one before it. A sentence that names
// no slot marks none: a keyword alone never marks every slot of the class.
func harvest(cmt string, marked map[string]bool) {
	for _, s := range sentence.Split(linkTag.ReplaceAllString(cmt, " "), -1) {
		names := codeName.FindAllStringSubmatchIndex(s, -1)
		if len(names) == 0 {
			continue
		}
		low := lower(s)
		for _, k := range nameKey.FindAllStringIndex(low, -1) {
			before, after := -1, -1
			for j, n := range names {
				if n[1] <= k[0] {
					before = j
				} else if n[0] >= k[1] && after < 0 {
					after = j
				}
			}
			pick := after
			if pick < 0 || (before >= 0 && strings.HasSuffix(low[k[0]:k[1]], "from")) {
				pick = before
			}
			if pick >= 0 {
				n := names[pick]
				if n[2] >= 0 {
					marked[s[n[2]:n[3]]] = true
				} else {
					marked[s[n[4]:n[5]]] = true
				}
			}
		}
	}
}

// trim is the awk trim(): leading and trailing [[:space:]] removed.
func trim(s string) string { return strings.Trim(s, " \t\n\v\f\r") }

// lower is tolower under LC_ALL=C: ASCII letters only.
func lower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}
