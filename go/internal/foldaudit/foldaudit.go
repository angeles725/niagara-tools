// Package foldaudit audits folded retros for [ev: retro] citation coverage: every folded row of
// retros/INDEX.md must be cited somewhere in the kit corpus, and (with --deltas-since) every Δk of
// a folded row dated on or after the cutoff must be cited or deferred. It is the Go port of
// build-n4-module-kit/toolbelt/sweep-fold-audit.sh (r8 T17); stdout, stderr and the exit code are
// byte-identical to the bash tool under the C.UTF-8 locale the repository and CI run in, except
// four fail-open cases it fixes: a leading-zero deltas cell is decimal (bash read it as octal, and
// 08/09 skipped the Δ check), an unterminated last INDEX row is audited, and an unreadable INDEX
// exits 3. It also reports retro aliases (#419): a tag token that is not an exact stem but a
// segment-aligned part of one, advisory by default and a FAIL row with exact-stem credit under
// --exact-stems.
// VCS-free by design (kit-links L2).
package foldaudit

import (
	"bytes"
	"sort"
	"strings"
	"unicode/utf8"
)

func init() { fileRe.Longest() } // grep -o is leftmost-longest

// add harvests one corpus file. A file holding a NUL byte is binary to grep, which then prints no
// matching text (only a "binary file matches" notice on stderr, discarded by the bash tool).
func (h *harvest) add(path string, b []byte) {
	if bytes.IndexByte(b, 0) >= 0 {
		return
	}
	line, from, seen := 1, 0, map[string]bool{}
	for _, m := range citeRe.FindAllSubmatchIndex(b, -1) {
		if n := bytes.Count(b[from:m[0]], []byte("\n")); n > 0 {
			line, seen = line+n, map[string]bool{}
		}
		from = m[0]
		if tok := string(b[m[2]:m[3]]); !seen[tok] {
			seen[tok] = true
			h.cites = append(h.cites, cite{path, line, tok})
		}
	}
	for _, m := range tokenRe.FindAllSubmatch(b, -1) {
		h.tokens[string(m[1])] = true
	}
	if h.withDelt {
		for _, m := range deltaRe.FindAllSubmatch(b, -1) {
			h.deltas[string(m[1])] = true
		}
	}
}

// sortedTokens is `sort -u` of the stem tokens (bytewise, as under C.UTF-8); nil when empty.
func (h *harvest) sortedTokens() []string {
	var out []string
	for t := range h.tokens {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// datedRow reports whether line holds a YYYY-MM-DD date followed, within one cell, by ".md".
// grep runs in a UTF-8 locale, where [^|] never matches an invalid byte, so each run of valid
// UTF-8 is matched on its own.
func datedRow(line string) bool {
	for _, run := range validRuns(line) {
		if datedRe.MatchString(run) {
			return true
		}
	}
	return false
}

func validRuns(s string) []string {
	var runs []string
	start := 0
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			runs = append(runs, s[start:i])
			start = i + 1
		}
		i += n
	}
	return append(runs, s[start:])
}

// rowFile is the row's retro filename: the first [A-Za-z0-9._-]+.md token that is not INDEX.md.
func rowFile(line string) string {
	for _, m := range fileRe.FindAllString(line, -1) {
		if m != "INDEX.md" {
			return m
		}
	}
	return ""
}

// cells splits a row on "|" as awk -F'|' does.
func cells(line string) []string { return strings.Split(line, "|") }

func trimSpaces(s string) string { return strings.Trim(s, " ") }

// rowStatus is the first cell, trimmed of spaces, that reads "pending" or "folded" ("" if none).
func rowStatus(line string) string {
	for _, c := range cells(line) {
		if c = trimSpaces(c); c == "pending" || c == "folded" {
			return c
		}
	}
	return ""
}

func stem(file string) string {
	return stemRe.ReplaceAllString(strings.TrimSuffix(file, ".md"), "")
}

// citedBy returns the tokens (already sorted) that credit stem: a token T credits it when "-T-"
// is a hyphen-segment-aligned part of "-stem-" and T has at least minToken characters; with exact,
// only T == stem credits (--exact-stems).
func citedBy(stem string, tokens []string, exact bool) []string {
	var hits []string
	for _, t := range tokens {
		// Mutation: F19 -- keeping segment credit under --exact-stems lets an alias credit a fold.
		if exact && t != stem {
			continue
		}
		if segmentOf(t, stem) {
			hits = append(hits, t)
		}
	}
	return hits
}

// segmentOf reports whether token t (at least minToken characters) is a hyphen-segment-aligned part
// of stem: "-t-" inside "-stem-".
func segmentOf(t, stem string) bool {
	return len(t) >= minToken && strings.Contains("-"+stem+"-", "-"+t+"-")
}

// aliasOf returns the stems (sorted) that token t aliases: none when t is itself a stem or is no
// segment-aligned part of any stem.
func aliasOf(t string, stems map[string]bool, sorted []string) []string {
	if stems[t] {
		return nil
	}
	var out []string
	for _, s := range sorted {
		if segmentOf(t, s) {
			out = append(out, s)
		}
	}
	return out
}
