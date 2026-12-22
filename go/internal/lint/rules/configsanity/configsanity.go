// Package configsanity is the lint-config-sanity rule: four unsafe @NiagaraProperty default patterns
// (CS1 interval <= duration, CS2 zero OPERATOR setpoint, CS3 comment-only flag rule, CS4 permanent floor
// beside a disabled cutout). Port of the four gawk passes of toolbelt/lint-config-sanity.sh (the wrapper
// keeps the user-facing contract and its header documents the checks and their mutation pins). Per-file
// rule: CS1, CS3 and CS4 read the RAW lines of one file (an annotation's text keeps its comments, as in the
// awk; javasrc.Annotations finds it in code only), CS2 reads the stripped lines, and
// a file's rows come pass by pass: CS1 unreadable WARNs, CS1 FAILs, CS2, CS3, CS4.
//
// The matching keeps gawk's semantics: POSIX leftmost-longest matches in the C locale, "." matching any
// byte, and the `for (k in a)` order of the CS1 pairs (awkorder.Order).
package configsanity

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

const id = "lint-config-sanity"

// Spec registers the rule with the argument contract of toolbelt/lint-config-sanity.sh: no --strict, and an incomplete walk stops the lint (scan_files_or_exit).
func Spec() lint.Spec {
	return lint.Spec{
		Rule:     rule{},
		NoStrict: true,
		Usage:    "usage: lint-config-sanity.sh <java-src-dir>",
		Select:   lint.Selection{Names: []string{"*.java"}},
	}
}

type rule struct{}

func (rule) ID() string              { return id }
func (rule) Severity() lint.Severity { return lint.Fail }

// rx compiles a gawk regular expression: leftmost-longest, "." matching a newline.
func rx(pattern string) *regexp.Regexp {
	re := regexp.MustCompile("(?s)" + pattern)
	re.Longest()
	return re
}

var (
	nameAttr    = rx(`name[[:space:]]*=[[:space:]]*"([^"]+)"`)
	defaultAttr = rx(`defaultValue[[:space:]]*=[[:space:]]*"([^"]*)"`)
	spaceRun    = rx(`[[:space:]]`)

	// CS2
	zeroDouble = rx(`BDouble\.make\([[:space:]]*0[.0]*[[:space:]]*\)`)
	minFacet   = rx(`BFacets\.MIN[^)]*BDouble\.make\([[:space:]]*([0-9]+\.?[0-9]*)[[:space:]]*\)`)
	minArg     = rx(`BDouble\.make\([[:space:]]*[0-9]`)
	closeRest  = rx(`\).*`)

	// CS3
	leadSpace  = rx(`^[[:space:]]+`)
	onlyPhrase = rx(`[Oo]nly (when|valid|if)`)
)

// Check never fails: a file it cannot read is the runner's "cannot scan" error.
func (rule) Check(f *javasrc.File) ([]lint.Finding, error) {
	var out []lint.Finding
	out = append(out, intervalPass(f.Raw)...)
	out = append(out, setpointPass(f.Stripped())...)
	out = append(out, commentPass(f.Raw)...)
	out = append(out, floorPass(f.Raw)...)
	return out, nil
}

// attr is the first group of re's leftmost match in s, or "" when there is none.
func attr(re *regexp.Regexp, s string) (string, bool) {
	m := re.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// awkNum is gawk's string-to-number conversion of s: the longest decimal prefix strtod reads (digits, an
// optional fraction and exponent), 0 when there is none. Hex is not read (gawk without
// --non-decimal-data), which the prefix rule gives too: "0x5" reads as 0.
func awkNum(s string) float64 {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i, digits = i+1, digits+1
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i, digits = i+1, digits+1
		}
	}
	if digits == 0 {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			i = j
		}
	}
	v, _ := strconv.ParseFloat(s[:i], 64) // an out-of-range value is ±Inf, as strtod gives
	return v
}

// setpointPass is CS2: an OPERATOR *Setpoint / *Set slot whose default is BDouble.make(0) with no
// BFacets.MIN of a positive BDouble FAILs. It reads the comment-stripped lines (literals kept): a comment
// inside the annotation that mentions OPERATOR ("never OPERATOR-writable") flags nothing (issue #459).
func setpointPass(code []string) []lint.Finding {
	var out []lint.Finding
	javasrc.NiagaraProperties(code, func(text string, line int) {
		pname, _ := attr(nameAttr, text)
		if !setpointName.MatchString(pname) || !strings.Contains(text, "OPERATOR") {
			return
		}
		if zeroDouble.MatchString(text) && !positiveMin(text) {
			out = append(out, lint.Finding{Line: line, Msg: "CS2: zero-default setpoint \"" + pname + "\" with OPERATOR flag and no min>0 facet"})
		}
	})
	return out
}

// positiveMin reads the min facet as the awk did: from the start of the BFacets.MIN ... BDouble.make(n)
// match, the argument of the first BDouble.make( followed by a digit, up to its ")", spaces removed.
func positiveMin(text string) bool {
	loc := minFacet.FindStringIndex(text)
	if loc == nil {
		return false
	}
	seg := text[loc[0]:]
	a := minArg.FindStringIndex(seg)
	arg := strings.TrimPrefix(seg[a[0]:], "BDouble.make(")
	arg = spaceRun.ReplaceAllLiteralString(closeRest.ReplaceAllLiteralString(arg, ""), "")
	return awkNum(arg) > 0
}

// commentPass is CS3: a "//" comment line saying "only when / valid / if" right before a line holding
// @NiagaraProperty WARNs (a heuristic: the rule lives only in the comment).
func commentPass(raw []string) []lint.Finding {
	var out []lint.Finding
	prev := ""
	for i, ln := range raw {
		stripped := ln
		if loc := leadSpace.FindStringIndex(ln); loc != nil {
			stripped = ln[loc[1]:]
		}
		isComment := strings.HasPrefix(stripped, "//") && onlyPhrase.MatchString(stripped)
		switch {
		case strings.Contains(stripped, "@NiagaraProperty") && prev != "":
			out = append(out, lint.Finding{Severity: lint.Warn, Line: i + 1, Msg: "CS3: flag combo enforced only in comment: " + prev})
			prev = ""
		case isComment:
			prev = stripped
		default:
			prev = ""
		}
	}
	return out
}
