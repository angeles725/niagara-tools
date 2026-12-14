package checkbatsskips

import (
	"regexp"
	"strings"
)

// StaticSkip is one `skip "reason"` command found in a bats file without running it. Checked is false
// when the reason is built from a variable or a substitution: the text is not known before the run, so
// the static scan cannot judge it against the allowlist.
type StaticSkip struct {
	Line    int
	Reason  string
	Checked bool
}

// skipCommand finds `skip "..."` or `skip '...'` as a command word (a line start, a blank, or one of ; & | ( {
// before it). The group after the closing quote tells whether more text is glued to the reason.
var skipCommand = regexp.MustCompile(`(?:^|[\s;&|({])skip[ \t]+(?:"((?:[^"\\]|\\.)*)"|'([^']*)')([^\s;&|)}]?)`)

// StaticSkips scans the text of a bats file for skip commands, in line order. A comment line is not read;
// the TAP form `# skip <reason>` has no quote after the word and never matches. This is a scan, not a parse:
// it reads what the file spells, as the CI TAP check reads what a run printed (check-bats-skips).
func StaticSkips(text string) []StaticSkip {
	var out []StaticSkip
	for i, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			continue
		}
		for _, m := range skipCommand.FindAllStringSubmatchIndex(line, -1) {
			double := m[2] >= 0 // group 1 took part: a double-quoted reason, else group 2 (single quotes)
			reason, computed := "", false
			if double {
				raw := line[m[2]:m[3]]
				reason, computed = strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(raw), strings.ContainsAny(raw, "$`")
			} else {
				reason = line[m[4]:m[5]]
			}
			glued := m[7] > m[6] // text stuck to the closing quote: skip "x"$SUFFIX
			out = append(out, StaticSkip{Line: i + 1, Reason: reason, Checked: !glued && !computed})
		}
	}
	return out
}
