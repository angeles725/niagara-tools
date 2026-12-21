package modulemap

import (
	"slices"
	"strconv"
	"strings"
)

// emptyPartKey starts the MODULE-MAP.md header line that declares a part empty on purpose (#1744).
const emptyPartKey = "empty-part:"

var emptyPartProfiles = []string{"rt", "ux", "wb", "se", "doc"}

// EmptyPart is one "empty-part: <profile> — <reason>" header line.
type EmptyPart struct {
	Line    int // 1-based line in MODULE-MAP.md
	Profile string
	Reason  string
	Problem string // why the declaration is refused; "" when it holds
}

// EmptyParts is every declaration of a module map's header: the lines before its first table row, outside ```
// fences, as lint.ReadMapHeader bounds it.
func EmptyParts(lines []string) []EmptyPart {
	var out []EmptyPart
	fenced := false
	for i, raw := range lines {
		l := strings.TrimSpace(raw)
		if strings.HasPrefix(l, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if strings.HasPrefix(l, "|") {
			break
		}
		v, ok := strings.CutPrefix(l, emptyPartKey)
		if !ok {
			continue
		}
		profile, reason, dashed := strings.Cut(v, "—")
		if !dashed {
			profile, _, _ = strings.Cut(strings.TrimSpace(v), " ")
		}
		e := EmptyPart{Line: i + 1, Profile: strings.TrimSpace(profile), Reason: strings.TrimSpace(reason)}
		switch {
		case !slices.Contains(emptyPartProfiles, e.Profile):
			e.Problem = "unknown profile " + strconv.Quote(e.Profile) + " (want rt, ux, wb, se or doc)"
		case e.Reason == "":
			e.Problem = "no reason (want empty-part: <profile> — <reason>)"
		}
		out = append(out, e)
	}
	return out
}

// EmptyPartContent words what a part holds against its declaration, "" when it holds nothing: a declaration on
// a part with classes, rc files or types is stale.
func EmptyPartContent(classes, rcFiles, types int) string {
	if classes+rcFiles+types == 0 {
		return ""
	}
	count := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return strconv.Itoa(n) + " " + many
	}
	return "the part holds " + count(classes, "class", "classes") + ", " + count(rcFiles, "rc file", "rc files") + ", " +
		count(types, "type", "types") + "; remove the empty-part line"
}
