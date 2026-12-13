package readtools

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The step arithmetic of n4_clock_check: (current_time - boot_time) - uptime_s, from the two times the
// sysInfo page prints and the uptime from its ticks. The printed times are localized text.

var clockMonths = map[string]int{"ene": 1, "jan": 1, "feb": 2, "mar": 3, "abr": 4, "apr": 4, "may": 5, "jun": 6, "jul": 7,
	"ago": 8, "aug": 8, "sep": 9, "set": 9, "oct": 10, "nov": 11, "dic": 12, "dec": 12}

var printedTime = regexp.MustCompile(`^(\d{1,2})\s+([A-Za-z]+)\.?\s+(\d{4})\s+(\d{1,2}):(\d{2})(?::(\d{2}))?\s*(\S*)$`)

// printed is a printed time: its wall-clock fields as a time in UTC, its zone name and the resolution
// of the text in seconds (60 without seconds).
type printed struct {
	at   time.Time
	zone string
	res  float64
}

func parsePrinted(text string) (printed, bool) {
	m := printedTime.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return printed{}, false
	}
	month, ok := clockMonths[strings.ToLower(m[2])]
	if !ok {
		return printed{}, false
	}
	n := func(s string) int { v, _ := strconv.Atoi(s); return v }
	res := 60.0
	if m[6] != "" {
		res = 1
	}
	return printed{at: time.Date(n(m[3]), time.Month(month), n(m[1]), n(m[4]), n(m[5]), n(m[6]), 0, time.UTC), zone: m[7], res: res}, true
}

// clockStep is the step section from the uptime section sys (n4_station_runtime's) and its seconds.
// Anything that keeps the arithmetic from being sound is not_checked with the reason, never stepped
// false.
func clockStep(sys *pyjson.Object, upSecs float64, upKnown bool) (*pyjson.Object, *printed) {
	notChecked := func(why string) *pyjson.Object {
		o := obj("status", "not_checked", "stepped", nil, "step_since_boot_s", nil, "reason", why)
		for _, k := range []string{"http_status", "hint"} {
			if v, ok := sys.Get(k); ok {
				o.Set(k, v)
			}
		}
		return o
	}
	bootText, nowText := clockCell(sys, "boot_time"), clockCell(sys, "current_time")
	now, nowOK := parsePrinted(nowText)
	var nowPtr *printed
	if nowOK {
		nowPtr = &now
	}
	if lookup(sys, "status") != runtimeStatusOK || !upKnown {
		return notChecked(fmt.Sprintf("the sysInfo page was not read whole (status %v): no uptime to compare the printed times with", lookup(sys, "status"))), nowPtr
	}
	boot, bootOK := parsePrinted(bootText)
	if !bootOK || !nowOK {
		return notChecked(fmt.Sprintf(clockBadForm, bootText, nowText)), nowPtr
	}
	if boot.zone != now.zone {
		return notChecked(fmt.Sprintf(clockZoneDiffers, boot.zone, now.zone)), nowPtr
	}
	diff := now.at.Sub(boot.at).Seconds() - upSecs
	tolerance := clockEngineSecs + boot.res + now.res
	return obj("status", "ok", "stepped", math.Abs(diff) >= tolerance, "step_since_boot_s", math.Round(diff*1000)/1000,
		"tolerance_s", tolerance, "boot_time", bootText, "current_time", nowText, "uptime_s", upSecs, "note", clockNetNote), nowPtr
}

func clockCell(o *pyjson.Object, k string) string {
	s, _ := lookup(o, k).(string)
	return s
}
