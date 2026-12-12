package readtools

import (
	"strconv"
	"strings"
	"unicode"
)

// The requested duration of an override as the audit record prints it (#1219): the record's value is the
// argument's text as sent (ComponentSlotMap.java:1366); BOverride prints "permanent" for a duration of zero
// (control-rt BOverride.java:131-136). Any other duration is read from "<number> <unit>" parts
// ("30 seconds", "1 hour 5 minutes") or a bare whole number of milliseconds (a RelTime's encoding). A text
// that is neither is not read: a caller then says so, it never guesses a duration.

const durationPermanent = "permanent"

// durationUnits are the unit words read, in milliseconds. The station prints them in its language: a
// word not listed here is a text this tool does not read.
var durationUnits = map[string]int64{
	"ms": 1, "millisecond": 1, "milliseconds": 1,
	"s": 1000, "sec": 1000, "secs": 1000, "second": 1000, "seconds": 1000,
	"m": 60000, "min": 60000, "mins": 60000, "minute": 60000, "minutes": 60000,
	"h": 3600000, "hr": 3600000, "hrs": 3600000, "hour": 3600000, "hours": 3600000,
	"d": 86400000, "day": 86400000, "days": 86400000,
}

// A NumericOverride's value is the number in the station's locale, " : ", then the duration text (live on
// 4.15.6.20: "12,0 : 30 seconds"); the duration is the text after the last " : " and the number before it
// is kept as text. "12,0 : permanent" follows from BOverride printing "permanent" for 0, not seen live.
const valueSeparator = " : "

// parseOverrideValue is the requested duration in ms (0 = permanent) of an audit value and, for a numeric
// override, the value text before the separator; ok is false when the duration is not one this tool reads.
func parseOverrideValue(text string) (ms int64, value string, ok bool) {
	if i := strings.LastIndex(text, valueSeparator); i >= 0 {
		value, text = strings.TrimSpace(text[:i]), text[i+len(valueSeparator):]
	}
	ms, ok = parseDuration(text)
	return ms, value, ok
}

// parseDuration is the duration in ms (0 = permanent) of a duration text; ok is false when it is not one.
func parseDuration(text string) (ms int64, ok bool) {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == durationPermanent {
		return 0, true
	}
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		return n, n >= 0
	}
	parts := strings.FieldsFunc(text, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	var total int64
	for i := 0; i < len(parts); {
		num, unit := parts[i], ""
		if j := strings.IndexFunc(num, unicode.IsLetter); j > 0 { // "30s": the unit is glued to the number
			num, unit = num[:j], num[j:]
			i++
		} else if i+1 < len(parts) {
			unit = parts[i+1]
			i += 2
		} else {
			return 0, false
		}
		n, err := strconv.ParseInt(num, 10, 64)
		scale, known := durationUnits[unit]
		if err != nil || n < 0 || !known {
			return 0, false
		}
		total += n * scale
	}
	return total, len(parts) > 0
}
