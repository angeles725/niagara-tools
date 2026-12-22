package citeparse

import (
	"regexp"
	"strings"
)

// secNum is a section number or a range of two (`11.1-11.3`, `2.4a`, `12.3-§12.5`); secList and secListLoose
// are lists of them after one § or after §§.
const (
	secNum       = `\d+(?:\.\d+)*(?:\.?[a-z])?(?:[–-]§?\d+(?:\.\d+)*)?`
	secList      = secNum + `(?:\s*,\s*§\s*` + secNum + `)*`
	secListLoose = secNum + `(?:\s*,\s*§?\s*` + secNum + `)*`
)

var (
	fileExt    = regexp.MustCompile(`\.[A-Za-z][A-Za-z0-9]{0,9}$`)
	identRe    = regexp.MustCompile(`^[A-Za-z][\w.-]*$`)
	versionSeg = regexp.MustCompile(`^[\d.]+$`)
	sectionNum = regexp.MustCompile(secNum)
	plainWord  = regexp.MustCompile(`^[A-Za-z][a-z]*$`)
	// sectionList is a list of section numbers, each after the first opening with §; sectionListLoose
	// (after §§) also takes a bare number after a comma.
	sectionList      = regexp.MustCompile(`^` + secList)
	sectionListLoose = regexp.MustCompile(`^` + secListLoose)
)

// splitLines cuts `path:ranges` into the path and its ranges (nil when the suffix is no range list).
func splitLines(s string) (string, []Range) {
	if i := strings.LastIndexByte(s, ':'); i > 0 {
		if rs, ok := ParseRanges(s[i+1:]); ok {
			return s[:i], rs
		}
	}
	return s, nil
}

func looksPath(w string) bool {
	p, _ := splitLines(w)
	return strings.Contains(p, "/") || fileExt.MatchString(p)
}

// inTarget moves the path p read into File and names target as what holds it.
func inTarget(target string, p Pointer) Pointer {
	p.Target, p.File = target, p.Target
	return p
}

// pathPointer reads `<path>[:ranges][ § heading | token…]`.
func pathPointer(k Kind, text string, aliases map[string]string, raw string) Pointer {
	f := strings.Fields(text)
	path, lines := splitLines(strings.Trim(f[0], "`,;"))
	p := Pointer{Kind: k, Target: expand(path, aliases), Lines: lines, Raw: raw}
	extra := f[1:]
	if len(extra) > 0 && strings.HasPrefix(extra[0], "§") {
		h := strings.TrimPrefix(strings.Join(extra, " "), "§")
		p.Sections = sections(strings.TrimLeft(h, "§ "), strings.HasPrefix(h, "§"))
		return p
	}
	for len(extra) > 0 && strings.HasPrefix(extra[0], ":") {
		rs, ok := ParseRanges(strings.Trim(extra[0], ":`,;"))
		if !ok {
			break
		}
		p.Lines, extra = append(p.Lines, rs...), extra[1:]
	}
	if len(extra) >= 2 && p.Lines == nil && (extra[0] == "line" || extra[0] == "lines") {
		if rs, ok := ParseRanges(extra[1]); ok {
			p.Lines, extra = rs, extra[2:]
		}
	}
	if p.Lines != nil {
		p.Anchor, extra = anchor(extra)
	}
	prose := p.Lines != nil
	for _, w := range extra {
		// A plain word (`list`, `Model`) opens prose: it and every word after it are notes.
		prose = prose || plainWord.MatchString(w)
		if prose || !identRe.MatchString(w) {
			p.Notes = append(p.Notes, w)
		} else {
			p.Tokens = append(p.Tokens, w)
		}
	}
	return p
}

// anchor reads a quoted phrase that opens words (`"Absolute Logoff" read` → Absolute Logoff) and returns
// the words after it; words that open no closed quote are returned as they are.
func anchor(words []string) (string, []string) {
	text := strings.Join(words, " ")
	rest, ok := strings.CutPrefix(text, `"`)
	if !ok {
		return "", words
	}
	phrase, after, closed := strings.Cut(rest, `"`)
	if !closed || strings.TrimSpace(phrase) == "" {
		return "", words
	}
	return strings.TrimSpace(phrase), strings.Fields(after)
}

// sections reads a § reference: a list of section numbers (any title after them dropped; a bare number
// after a comma only under §§, many), each range as its two ends, or one title, unquoted.
func sections(h string, many bool) []string {
	list := sectionList
	if many {
		list = sectionListLoose
	}
	l := list.FindString(h)
	if l == "" {
		if t := strings.TrimSpace(strings.Trim(h, "\"`")); t != "" {
			return []string{t}
		}
		return nil
	}
	var out []string
	for _, n := range sectionNum.FindAllString(l, -1) {
		out = append(out, sectionRange(n)...)
	}
	return out
}

// notAPath says why a path-like word is not one file: a glob, or a list of version numbers.
func notAPath(w string) string {
	if strings.ContainsAny(w, "*?") {
		return "glob, not one file"
	}
	for _, seg := range strings.Split(w, "/") {
		if !versionSeg.MatchString(seg) {
			return ""
		}
	}
	return "version list, not a path"
}
