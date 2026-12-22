package triageconsole

import "fmt"

// group is one own row: a grouping key's count, first/last timestamp (by tsKey) and the display of its first hit.
type group struct {
	cnt                        int
	first, firstK, last, lastK string
	level, msg, frame          string
}

// siteGroup is one SITE row: a class + digit-normalized message, with its distinct raw messages counted.
type siteGroup struct {
	group
	cls, tag string
	dist     int
}

var months = map[string]int{
	"Jan": 1, "Feb": 2, "Mar": 3, "Apr": 4, "May": 5, "Jun": 6, "Jul": 7, "Aug": 8, "Sep": 9, "Oct": 10, "Nov": 11, "Dec": 12,
	"Ene": 1, "Abr": 4, "Ago": 8, "Set": 9, "Dic": 12,
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6, "jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
	"ene": 1, "abr": 4, "ago": 8, "set": 9, "dic": 12,
}

// tsKey makes "HH:MM:SS DD-Mon-YY ..." sortable as YYMMDDHHMMSS (an unknown month is 00).
func tsKey(ts string) string {
	return substr(ts, 17, 2) + fmt.Sprintf("%02d", months[substr(ts, 13, 3)]) + substr(ts, 10, 2) +
		substr(ts, 1, 2) + substr(ts, 4, 2) + substr(ts, 7, 2)
}

// at counts one hit of g at ts, keeping the earliest and latest timestamps (ties keep the first seen).
func (g *group) at(ts string) {
	k := tsKey(ts)
	if g.cnt == 0 {
		g.first, g.firstK, g.last, g.lastK = ts, k, ts, k
	}
	g.cnt++
	if k < g.firstK {
		g.first, g.firstK = ts, k
	}
	if k > g.lastK {
		g.last, g.lastK = ts, k
	}
}
