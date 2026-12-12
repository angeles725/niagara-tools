package readtools

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The text of the engine manager's summary page as numbers (pure functions).

// engineRow is one name/value row of the page and the title row above it.
type engineRow struct{ section, name, value string }

// engineRows lists the two-cell rows of every table in page order, each with the last title
// (a one-cell row) before it.
func engineRows(page *spy.Page) []engineRow {
	var rows []engineRow
	for _, tb := range page.Tables {
		section := tb.Title
		for _, r := range tb.Rows {
			switch len(r) {
			case 1:
				section = r[0]
			case 2:
				rows = append(rows, engineRow{section, strings.TrimSpace(r[0]), strings.TrimSpace(r[1])})
			}
		}
	}
	return rows
}

// engineValue is the value of the first row named name, within a section starting with prefix
// ("" for any).
func engineValue(rows []engineRow, prefix, name string) (string, bool) {
	for _, r := range rows {
		if r.name == name && strings.HasPrefix(r.section, prefix) {
			return r.value, true
		}
	}
	return "", false
}

var (
	peakText  = regexp.MustCompile(`^(-?\d+)ms \[[^\]]*\](?: @ (.+))?$`)
	queueText = regexp.MustCompile(`^(\d+) \(Peak (\d+)\)$`)
)

// engineMillis reads a Java double followed by "ms" ("0.0525ms", "1.0E-4ms"); NaN and infinity
// are not measurements.
func engineMillis(text string) (float64, bool) {
	digits, ok := strings.CutSuffix(strings.TrimSpace(text), "ms")
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseFloat(digits, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
}

// enginePeak reads "<ticks>ms [<span>] @ <time>": the milliseconds and the time as the station
// wrote it. none is true for the placeholder of a peak not recorded (-1 ms).
func enginePeak(text string) (ms int, at string, none, ok bool) {
	m := peakText.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return 0, "", false, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, "", false, false
	}
	return n, m[2], n == engNoPeakTicks, true
}

// engineQueue reads "<size> (Peak <n>)".
func engineQueue(text string) (size, peak int, ok bool) {
	m := queueText.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return 0, 0, false
	}
	size, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, 0, false
	}
	peak, err = strconv.Atoi(m[2])
	return size, peak, err == nil
}
