package triageconsole

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

func summaryLevel(level string) string {
	switch normLevel(level) {
	case "INFO", "INFORMACIÓN":
		return "info"
	case "WARNING", "WARN":
		return "warning"
	case "SEVERE", "ERROR", "FATAL":
		return "error"
	}
	if isLevel(level) {
		return "fine"
	}
	return ""
}

// After control rejection Python's Unicode \s is tab, NEL and separators.
const whitespace = `\t\x{85}\pZ`

var (
	summaryHeader = regexp.MustCompile(`^(?:[^\[\]]{1,64}\]\[([^\[\]` + whitespace + `]{1,128})|nre)\](?: (.*))?$`)
	frameLine     = regexp.MustCompile(`^(?:[` + whitespace + `]+at [^` + whitespace + `()]+|at [\pL\pN_$.<>/]+)\(.*\)[` + whitespace + `]*$`)
	causeLine     = regexp.MustCompile(`^[` + whitespace + `]*(?:Caused by|Suppressed): [^` + whitespace + `].*$`)
	moreLine      = regexp.MustCompile(`^[` + whitespace + `]*\.\.\. \p{Nd}+ (?:more|common frames omitted)[` + whitespace + `]*$`)
	throwableLine = regexp.MustCompile(`^[` + whitespace + `]*[A-Za-z_$][\pL\pN_$]*(?:\.[A-Za-z_$][\pL\pN_$]*)+(?:Exception|Error|Throwable)(?::.*)?$`)

	signatureWarning = regexp.MustCompile(`(?i)could not validate certificate path|\bunsigned\b|\bnot signed\b|\bsignature\b.*\b(?:invalid|missing|failed|not (?:valid|verified|trusted))\b`)
	bacnetTimeout    = regexp.MustCompile(`(?i)\btimed out\b|\btimeout\b`)
	lifecycleMarkers = map[string]struct{ start, stop *regexp.Regexp }{
		"station": {
			regexp.MustCompile(`(?i)\bstation started\b`),
			regexp.MustCompile(`(?i)\b(?:station stopped|stopping station|station shutdown|shutting down)\b`),
		},
		"workbench": {
			regexp.MustCompile(`(?i)\bworkbench (?:started|ready)\b`),
			regexp.MustCompile(`(?i)\b(?:workbench (?:exiting|closing|stopped)|shutting down)\b`),
		},
	}
)

// Go's \b is ASCII-only. Preserve Python's word boundaries around ASCII
// markers, including the four extra letters matched by Python's (?i)[a-z].
func markerRune(r rune) rune {
	if r < utf8.RuneSelf {
		return r
	}
	switch r {
	case 'İ', 'ı':
		return 'i'
	case 'ſ':
		return 's'
	case 'K':
		return 'k'
	}
	if unicode.IsLetter(r) || unicode.IsNumber(r) {
		return '_'
	}
	return r
}

type captureEncoding struct{ utf, cp bool }

func (e captureEncoding) name() string {
	if e.cp && e.utf {
		return "mixed"
	}
	if e.cp {
		return "cp1252"
	}
	return "utf-8"
}

// CP1252 differs from Latin-1 only at 80..9f. Zero denotes an undefined byte.
var cp1252 = [32]rune{
	'€', 0, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0, 'Ž', 0,
	0, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0, 'ž', 'Ÿ',
}

func (e *captureEncoding) decode(raw []byte) (string, string) {
	if len(raw) > maxLine {
		return "", "line too long"
	}
	var line string
	if utf8.Valid(raw) {
		line = string(raw)
		e.utf = e.utf || utf8.RuneCount(raw) < len(raw)
	} else {
		var b strings.Builder
		for _, c := range raw {
			r := rune(c)
			if c >= 0x80 && c <= 0x9f {
				r = cp1252[c-0x80]
				if r == 0 {
					return "", "undecodable"
				}
			}
			b.WriteRune(r)
		}
		line = b.String()
		e.cp = true
	}
	for _, r := range line {
		if r < ' ' && r != '\t' || r == 0x7f {
			return "", "control character"
		}
	}
	return line, ""
}
