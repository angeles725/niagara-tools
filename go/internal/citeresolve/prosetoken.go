package citeresolve

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/citeparse"
)

// TokenAbsent is the status of a `file:line` cite whose own sentence assigns a variable (`GARGS=(…)`) that is
// not on the cited lines (#1500): the line exists, so the cite read RESOLVED, but it does not say what the prose
// claims there. Like STALE_LAUNCHER it is a finding on live doctrine and HISTORICAL_DRIFT on a history card.
const TokenAbsent Status = "TOKEN_ABSENT"

var (
	// codeSpan is a backticked span of prose.
	codeSpan = regexp.MustCompile("`([^`]+)`")
	// assigns is what follows a name that is set: `=` that is not `==` or `=>`.
	assigns = `\s*=(?:[^=>]|$)`
	// codeToken is the name a span assigns: an ALL-CAPS identifier followed by `=` (`GARGS=(…)`, `MAX_RETRIES = 5`),
	// which is a claim that the cited line sets it. A bare constant (`ASYNC`) or a quoted word names a concept the
	// sentence may explain elsewhere, so it is not read (a sweep of the kit found only such false positives).
	codeToken = regexp.MustCompile(`^([A-Z][A-Z0-9_]{2,})` + assigns)
	// camelToken is a camelCase identifier followed by `=` (`retryLimit = 5`): a lowercase word (`gargs=1`) is no claim.
	camelToken = regexp.MustCompile(`^([a-z][a-z0-9]*[A-Z][A-Za-z0-9]*)` + assigns)
	// declToken is a Java/Kotlin declaration: modifiers (`private static final`, `const val`), an optional type
	// (`int`, `Map<String, Integer>`), the name, an optional Kotlin `: Type`, then `=`. A name of under 3 letters
	// (`i`, `n`) is on any line, so it is no claim.
	declToken = regexp.MustCompile(`^(?:(?:public|private|protected|internal|static|final|const|val|var|lateinit|` +
		`volatile|transient)\s+)+(?:[A-Za-z_][\w.<>,\[\]?\s]*?\s+)?([A-Za-z_]\w{2,})(?:\s*:\s*[\w.<>,\[\]?]+)?` + assigns)
)

// sentenceEnd are the separators that bound the sentence a cite belongs to.
var sentenceEnd = []string{". ", "; "}

// proseTokens returns the identifiers (an ALL-CAPS constant, a camelCase name or a Java/Kotlin declaration) the
// backticked spans of the sentence of the cite assign: the text of line around raw, from the previous separator
// to the next one.
func proseTokens(line, raw string) []string {
	at := strings.Index(line, raw)
	if raw == "" || at < 0 {
		return nil
	}
	before, after := line[:at], line[at+len(raw):]
	for _, sep := range sentenceEnd {
		if i := strings.LastIndex(before, sep); i >= 0 {
			before = before[i+len(sep):]
		}
		if i := strings.Index(after, sep); i >= 0 {
			after = after[:i]
		}
	}
	var out []string
	for _, m := range codeSpan.FindAllStringSubmatch(before+" "+after, -1) {
		span := strings.TrimSpace(m[1])
		for _, re := range []*regexp.Regexp{codeToken, camelToken, declToken} {
			if t := re.FindStringSubmatch(span); t != nil {
				out = append(out, t[1])
				break
			}
		}
	}
	return out
}

// checkProseToken turns a RESOLVED `file:line` result into TOKEN_ABSENT when a token the sentence of the cite
// names is on none of the cited lines, give or take the anchor window. card holds the lines of the card text.
func (e *Engine) checkProseToken(res Result, p citeparse.Pointer, card []string) Result {
	if res.Status != Resolved || res.File == "" || len(p.Lines) == 0 || p.Line < 1 || p.Line > len(card) {
		return res
	}
	tokens := proseTokens(card[p.Line-1], p.Raw)
	if len(tokens) == 0 {
		return res
	}
	lines, err := e.fs.lines(res.File)
	if err != nil {
		return res
	}
	for _, t := range tokens {
		if !onCitedLines(lines, p.Lines, t) {
			return Result{Status: TokenAbsent, File: res.File, Detail: fmt.Sprintf("the sentence says it sets %s, which is not on %s:%s (give or take %d lines): cite the line that holds it, or drop the line",
				t, filepath.Base(res.File), citeparse.FormatRanges(p.Lines), anchorWindow)}
		}
	}
	return res
}

// onCitedLines reports whether token is in one of rs of lines, widened by anchorWindow on each side.
func onCitedLines(lines []string, rs []citeparse.Range, token string) bool {
	for i, l := range lines {
		if near(rs, i+1) && strings.Contains(l, token) {
			return true
		}
	}
	return false
}
