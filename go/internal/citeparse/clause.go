package citeparse

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	blockList = regexp.MustCompile(`^(B\d+(?:/B\d+)*)\b\s*(.*)$`)
	bareID    = regexp.MustCompile(`^(?:[A-Z]{2,5}-G?\d+|Δ\d+(?:\s+\S+)?)$`)
	deltaTok  = regexp.MustCompile(`^Δ(\d+)$`)
	slugRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	claimRe   = regexp.MustCompile(`^C\d+$`)
	kindWords = map[string]bool{"retro": true, "corpus": true, "code": true, "devguide": true, "guide": true,
		"mem": true, "memory": true, "niagara-help": true, "vineflower": true, "javap": true, "course": true,
		"bitácora": true, "bitacora": true, "kit": true}
)

// Clauses parses the text of one tag (without `[ev:` and `]`) into pointers (Line unset).
func Clauses(body string, aliases map[string]string) []Pointer {
	var out []Pointer
	for _, c := range splitClauses(body) {
		out = append(out, clause(c, aliases)...)
	}
	return out
}

// splitClauses splits on `;`, then on `, ` where the next part opens with a kind word.
func splitClauses(body string) []string {
	var out []string
	for _, semi := range strings.Split(body, ";") {
		parts := strings.Split(semi, ", ")
		cur := parts[0]
		for _, p := range parts[1:] {
			if kindWords[firstWord(p)] {
				out, cur = append(out, cur), p
			} else {
				cur += ", " + p
			}
		}
		out = append(out, cur)
	}
	var clean []string
	for _, c := range out {
		if c = strings.Trim(strings.TrimSpace(c), "`"); c != "" {
			clean = append(clean, c)
		}
	}
	return clean
}

func firstWord(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

func clause(c string, aliases map[string]string) []Pointer {
	word, rest, _ := strings.Cut(c, " ")
	rest = strings.TrimSpace(rest)
	switch {
	case word == "retro":
		return retroClause(c, rest)
	case word == "corpus":
		return corpusClause(c, rest)
	case blockList.MatchString(c):
		return corpusClause(c, c)
	case bareID.MatchString(c):
		return []Pointer{{Kind: Bare, Target: c, Raw: c}}
	case (word == "code" || word == "course") && zipEntry.MatchString(rest):
		return archiveClause(c, rest)
	case word == "course":
		return courseClause(c, rest)
	case word == "bitácora" || word == "bitacora":
		return bitacoraClause(c, rest)
	case word == "kit" && rest != "":
		return kitClause(c, rest, aliases)
	case word == "external" && firstWord(rest) == "retro":
		return externalRetro(c, strings.TrimSpace(strings.TrimPrefix(rest, "retro")))
	case strings.HasSuffix(c, " memory") && len(strings.Fields(c)) == 2:
		return []Pointer{{Kind: Mem, Target: strings.TrimSuffix(word, ".md"), Raw: c}}
	}
	if ps, ok := moduleRef(c, word, rest, aliases); ok {
		return ps
	}
	return sourceClause(c, word, rest, aliases)
}

func unparsed(c, why string) []Pointer {
	return []Pointer{{Kind: Unparsed, Target: c, Raw: c, Notes: []string{why}}}
}

// retroClause reads `retro <slug>[ Δn[, Δm]…][ note…]`.
func retroClause(c, rest string) []Pointer {
	f := strings.Fields(rest)
	var lines []Range
	if len(f) > 0 {
		f[0], lines = splitLines(f[0])
	}
	if len(f) == 0 || !slugRe.MatchString(strings.TrimSuffix(f[0], ".md")) {
		if len(f) > 0 && bareID.MatchString(rest) {
			return []Pointer{{Kind: Bare, Target: rest, Raw: c}}
		}
		return unparsed(c, "retro slug not readable")
	}
	base := Pointer{Kind: Retro, Target: strings.TrimSuffix(f[0], ".md"), Lines: lines, Raw: c}
	var deltas []int
	for _, w := range strings.FieldsFunc(strings.Join(f[1:], " "), func(r rune) bool { return r == ' ' || r == ',' || r == '/' }) {
		if m := deltaTok.FindStringSubmatch(w); m != nil {
			n, _ := strconv.Atoi(m[1])
			deltas = append(deltas, n)
		} else {
			base.Notes = append(base.Notes, w)
		}
	}
	if len(deltas) == 0 {
		return []Pointer{base}
	}
	out := make([]Pointer, len(deltas))
	for i, d := range deltas {
		out[i] = base
		out[i].Delta = d
	}
	return out
}
