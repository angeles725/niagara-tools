package readtools

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The counting of n4_log_summary: records per severity and per logger, in memory, from one
// fixed read of severity, logger and time.

// logSeverity is the level name of a severity cell: the java.util.logging int (a locale may group
// its digits as 1,000), or the BSeverity tag. ok is false for any other text.
func logSeverity(cell string) (string, bool) {
	text := strings.ToLower(strings.TrimSpace(cell))
	digits := strings.NewReplacer(",", "", ".", "", " ", "", "\u00a0", "", "\u202f", "").Replace(text)
	for _, l := range logLevels {
		if text == l.name || digits == strconv.Itoa(l.ordinal) {
			return l.name, true
		}
	}
	return "", false
}

// logTally is one logger's counts.
type logTally struct {
	name        string
	count       int
	by          map[string]int
	first, last time.Time
	firstS      any
	lastS       any
}

// logCounts is what the records add up to.
type logCounts struct {
	by      map[string]int
	other   int
	unknown []string
	loggers map[string]*logTally
}

func newLogCounts() *logCounts {
	return &logCounts{by: map[string]int{}, loggers: map[string]*logTally{}}
}

// add counts one record by position: severity, logger, time.
func (c *logCounts) add(row *pyjson.Object) {
	level, ok := logSeverity(cellText(row, "severity"))
	if ok {
		c.by[level]++
	} else {
		c.other++
		if raw := cellText(row, "severity"); len(c.unknown) < 20 && !slices.Contains(c.unknown, raw) {
			c.unknown = append(c.unknown, raw)
		}
		level = "other"
	}
	name := cellText(row, "logger")
	l := c.loggers[name]
	if l == nil {
		l = &logTally{name: name, by: map[string]int{}}
		c.loggers[name] = l
	}
	l.count++
	l.by[level]++
	text := strings.TrimSpace(cellText(row, "time"))
	if at, ok := bql.ParseAbsTime(text); ok {
		if l.firstS == nil || at.Before(l.first) {
			l.first, l.firstS = at, text
		}
		if l.lastS == nil || at.After(l.last) {
			l.last, l.lastS = at, text
		}
	}
}

// perLevel is a count per level as the reply shows it: every level, zeros included, and other.
func perLevel(by map[string]int, other int) *pyjson.Object {
	out := pyjson.NewObject()
	for _, l := range logLevels {
		out.Set(l.name, by[l.name])
	}
	out.Set("other", other)
	return out
}

// top is the n busiest loggers, most records first, equal counts by name.
func (c *logCounts) top(n int) []any {
	all := make([]*logTally, 0, len(c.loggers))
	for _, l := range c.loggers {
		all = append(all, l)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].count != all[j].count {
			return all[i].count > all[j].count
		}
		return all[i].name < all[j].name
	})
	if len(all) > n {
		all = all[:n]
	}
	out := make([]any, 0, len(all))
	for _, l := range all {
		out = append(out, obj("logger", l.name, "count", l.count, "severities", perLevel(l.by, l.by["other"]),
			"first", l.firstS, "last", l.lastS))
	}
	return out
}
