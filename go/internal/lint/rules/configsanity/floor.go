package configsanity

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
)

var (
	// CS4
	numPrefix   = rx(`^[[:space:]]*(BInteger|BDouble|BFloat|BLong)\.make\([[:space:]]*`)
	numSuffix   = rx(`[[:space:]]*\)[[:space:]]*$`)
	numType     = rx(`[dDfFlL]$`)
	numLiteral  = rx(`^-?[0-9]+(\.[0-9]*)?$`)
	floorName   = rx(`(^min|Min)(Stages)?On([A-Z0-9]|$)`)
	cutoutName  = rx(`(^lowLimit|LowLimit|^cutout|Cutout)([A-Z0-9]|$)`)
	timerSuffix = rx(`(Time|Delay|Secs?|Seconds|Ms|Millis|Mins?|Minutes)[0-9]*$`)
	// a cutout status / counter slot is not a cutout floor (cutoutCount, cutoutActive, lowLimitReached);
	// Trip / Alarm / Fault are NOT here: they also name cutout setpoints (lpCutoutTrip, lowLimitAlarm)
	statusSuffix = rx(`(Count|Counter|Cnt|Total|Active|Reached|Tripped|State|Status|Flag|Event|Events|Log)[0-9]*$`)
)

// floor is one nonzero permanent-minimum default.
type floor struct {
	name, val string
	line      int
}

// floorPass is CS4: every nonzero permanent-minimum floor default beside every LowLimit / Cutout default
// of 0 in the same file WARNs, floor-major.
func floorPass(raw []string) []lint.Finding {
	var floors []floor
	var cutouts []string
	javasrc.NiagaraProperties(raw, func(text string, line int) {
		pname, _ := attr(nameAttr, text)
		dv := ""
		if d, ok := attr(defaultAttr, text); ok {
			dv = num(d)
		}
		if pname == "" || dv == "" {
			return
		}
		// camelCase word boundaries, not substrings: adminOnline, minOnTime and cutoutDelay are not
		// matched; lpCutoutPsi and lowLimitBar are; a non-numeric default never reaches here
		if floorName.MatchString(pname) && !timerSuffix.MatchString(pname) &&
			!strings.Contains(text, "BRelTime") && awkNum(dv) != 0 {
			floors = append(floors, floor{pname, dv, line})
		}
		if cutoutName.MatchString(pname) && !timerSuffix.MatchString(pname) &&
			!statusSuffix.MatchString(pname) && awkNum(dv) == 0 {
			cutouts = append(cutouts, pname)
		}
	})
	var out []lint.Finding
	for _, fl := range floors {
		for _, c := range cutouts {
			out = append(out, lint.Finding{Severity: lint.Warn, Line: fl.line, Msg: "CS4: floor \"" + fl.name + "\"=" + fl.val +
				" with LP cutout \"" + c + "\"=0 (disabled) -- a permanent minimum needs an enabled cutout that overrides it"})
		}
	}
	return out
}

// num is the numeric literal inside a defaultValue string (BInteger/BDouble/BFloat/BLong.make(...) or a
// bare literal, a type suffix dropped), or "" when it is not numeric.
func num(s string) string {
	s = numPrefix.ReplaceAllLiteralString(s, "")
	if loc := numSuffix.FindStringIndex(s); loc != nil {
		s = s[:loc[0]] + s[loc[1]:]
	}
	if loc := numType.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	if numLiteral.MatchString(s) {
		return s
	}
	return ""
}
