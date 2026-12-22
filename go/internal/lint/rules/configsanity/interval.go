package configsanity

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/javasrc"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/awkorder"
)

var (
	// CS1: the BRelTime factories and constants of javax/baja/sys/BRelTime.java:34-48, :56-83
	factory      = rx(`BRelTime\.(make[A-Za-z]*\([^()]*\)|DEFAULT|SECOND|MINUTE|HOUR|DAY)`)
	makeMs       = rx(`^BRelTime\.make\(([0-9]+)[Ll]?\)$`)
	makeDHMS     = rx(`^BRelTime\.make\(([0-9]+),([0-9]+),([0-9]+),([0-9]+)\)$`)
	makeUnit     = rx(`^BRelTime\.make(Seconds|Minutes|Hours|Days)\(([0-9]+)\)$`)
	unitMs       = map[string]float64{"Seconds": 1000, "Minutes": 60000, "Hours": 3600000, "Days": 86400000}
	constMs      = map[string]float64{"BRelTime.DEFAULT": 0, "BRelTime.SECOND": 1000, "BRelTime.MINUTE": 60000, "BRelTime.HOUR": 3600000, "BRelTime.DAY": 86400000}
	setpointName = rx(`(Setpoint|Set)$`)
)

// slot is one *Interval or *Duration default, the last one declared under its name.
type slot struct {
	ms   float64
	line int
}

// intervalPass is CS1: an *Interval default <= a *Duration default of the same file FAILs (unless both
// are 0), and a BRelTime default it cannot read on such a slot WARNs.
func intervalPass(raw []string) []lint.Finding {
	var out []lint.Finding
	var inames, dnames []string // in the order gawk first inserted them
	ivals, dvals := map[string]slot{}, map[string]slot{}
	put := func(keys *[]string, m map[string]slot, name string, s slot) {
		if _, ok := m[name]; !ok {
			*keys = append(*keys, name)
		}
		m[name] = s
	}
	javasrc.NiagaraProperties(raw, func(text string, line int) {
		pname, _ := attr(nameAttr, text)
		dexpr, _ := attr(defaultAttr, text)
		dexpr = spaceRun.ReplaceAllLiteralString(dexpr, "")
		ms := -1.0
		if strings.Contains(dexpr, "BRelTime") {
			ms = reltimeMs(oneFactory(dexpr))
		}
		switch {
		case pname != "" && ms >= 0:
			if strings.Contains(pname, "Interval") {
				put(&inames, ivals, pname, slot{ms, line})
			}
			if strings.Contains(pname, "Duration") {
				put(&dnames, dvals, pname, slot{ms, line})
			}
		case pname != "" && strings.Contains(dexpr, "BRelTime") &&
			(strings.Contains(pname, "Interval") || strings.Contains(pname, "Duration")):
			out = append(out, lint.Finding{Severity: lint.Warn, Line: line, Msg: "CS1: unreadable BRelTime default for " +
				pname + " (" + dexpr + ") -- interval/duration not compared; use a literal factory"})
		}
	})
	dorder := awkorder.Order(dnames)
	for _, in := range awkorder.Order(inames) {
		iv := ivals[in]
		for _, dn := range dorder {
			dv := dvals[dn]
			if iv.ms == 0 && dv.ms == 0 {
				continue // a DEFAULT pair on a display mirror is unset, not a contradiction
			}
			if iv.ms <= dv.ms {
				out = append(out, lint.Finding{Line: iv.line, Msg: fmt.Sprintf("CS1: interval<=duration: %s(%s) <= %s(%s)",
					in, human(iv.ms), dn, human(dv.ms))})
			}
		}
	}
	return out
}

// oneFactory is the single BRelTime factory call or constant inside e (a wrapper such as
// make(BRelTime.class, BRelTime.makeSeconds(300)) is allowed), or "" when there is none or more than one.
func oneFactory(e string) string {
	all := factory.FindAllString(e, 2)
	if len(all) != 1 {
		return ""
	}
	return all[0]
}

// reltimeMs is e in milliseconds, or -1 when e is not one literal BRelTime factory or constant.
func reltimeMs(e string) float64 {
	if m := makeMs.FindStringSubmatch(e); m != nil {
		return awkNum(m[1])
	}
	if m := makeUnit.FindStringSubmatch(e); m != nil {
		return awkNum(m[2]) * unitMs[m[1]]
	}
	if m := makeDHMS.FindStringSubmatch(e); m != nil {
		d, h, mi, s := awkNum(m[1]), awkNum(m[2]), awkNum(m[3]), awkNum(m[4])
		return ((d*24+h)*60+mi)*60000 + s*1000
	}
	if ms, ok := constMs[e]; ok {
		return ms
	}
	return -1
}

// human is the awk's duration text: whole hours, minutes or seconds, else milliseconds.
func human(ms float64) string {
	switch {
	case math.Mod(ms, 3600000) == 0 && ms > 0:
		return awkStr(ms/3600000) + "h"
	case math.Mod(ms, 60000) == 0 && ms > 0:
		return awkStr(ms/60000) + "m"
	case math.Mod(ms, 1000) == 0:
		return awkStr(ms/1000) + "s"
	}
	return awkStr(ms) + "ms"
}

// awkStr is gawk's number-to-string conversion: an integral value prints as an integer, any other one
// with CONVFMT (%.6g).
func awkStr(v float64) string {
	if v == math.Trunc(v) && !math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return fmt.Sprintf("%.6g", v)
}
