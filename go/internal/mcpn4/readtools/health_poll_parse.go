package readtools

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Reading the strings a poll scheduler writes. Nothing here guesses: text that is not a figure
// is not one (ok false), and the caller reports null. A duration is read by parseDuration (the
// audit override reader): a bare number is milliseconds, "5s" and "1 min 30 sec" are read.

var busyPercentRE = regexp.MustCompile(`^\s*(\d+)\s*%`)

// durationMs is a duration text in milliseconds, as a number for comparing and reporting; the
// "permanent" word parseDuration also reads is no duration of a rate.
func durationMs(text string) (float64, bool) {
	if strings.EqualFold(strings.TrimSpace(text), durationPermanent) {
		return 0, false
	}
	ms, ok := parseDuration(text)
	return float64(ms), ok
}

// busyPercent is the leading percent of a busyTime text ("80% (8000ms/10000ms)"); "-" is none.
func busyPercent(text string) (int, bool) {
	m := busyPercentRE.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

// cycleMs is the figure of a cycle time text ("average = 900ms"); "-" is none.
func cycleMs(text string) (float64, bool) {
	if _, after, found := strings.Cut(text, "="); found {
		text = after
	}
	return durationMs(text)
}

var currentCountRE = regexp.MustCompile(`^\s*current=(\d+)\b`)

// currentCount is the number of points in a bucket now, from its count text ("current=3 average=3"); "-" is none.
func currentCount(text string) (int, bool) {
	m := currentCountRE.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

// numOut is a millisecond figure as an integer when whole, else as is.
func numOut(v float64) any {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return int64(v)
	}
	return v
}

// msText is a millisecond figure for a sentence.
func msText(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// dashOrNull is a cell's text, or null for no text, NULL and the "-" a scheduler writes before
// its first poll.
func dashOrNull(cell string) any {
	if s := strings.TrimSpace(cell); s == "-" {
		return nil
	}
	return textOrNull(cell)
}
