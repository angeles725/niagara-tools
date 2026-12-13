package mstpplan

import (
	"fmt"
	"strconv"
	"strings"
)

// Master is one master on the trunk: its MAC and the Max Master it holds. The station's own Max Master is the --max-master value at its own
// MAC (--station-mac, 0 by default); the field masters come from --max-masters mac:max,mac:max.
//
// The rule is vendor text and an inference (issue #1292; corpus B1483 §1483.2): the value that decides whether a device at a high MAC joins the
// ring is the Max Master of a node whose Poll For Master range has to reach that MAC, so a device MAC is refused only when no master below it has a
// Max Master at or above it. The standard's own text is not on disk (gap B1483-G3), and the station's Java link layer compares nothing: it only
// forwards the value to the coprocessor or the native daemon.
type Master struct{ MAC, Max int }

// ParseMasters reads "62:127,40:80" (mac:max, both 0 to 127).
func ParseMasters(s string) ([]Master, error) {
	var out []Master
	for _, part := range strings.Split(s, ",") {
		a, b, ok := strings.Cut(part, ":")
		mac, err1 := strconv.Atoi(a)
		max, err2 := strconv.Atoi(b)
		if !ok || err1 != nil || err2 != nil || mac < 0 || mac > 127 || max < 0 || max > 127 {
			return nil, fmt.Errorf("--max-masters: bad entry %q (want mac:max, both 0 to 127)", part)
		}
		out = append(out, Master{mac, max})
	}
	return out, nil
}

// all is the known masters: the station first, then the listed field masters.
func (o Options) all() []Master { return append([]Master{{o.StationMAC, o.MaxMaster}}, o.Masters...) }

// coveredBy is the MAC of the master nearest below mac whose Max Master reaches mac.
func (o Options) coveredBy(mac int) (int, bool) {
	best, found := 0, false
	for _, m := range o.all() {
		if m.MAC < mac && m.Max >= mac && (!found || m.MAC > best) {
			best, found = m.MAC, true
		}
	}
	return best, found
}

// Warnings are the advice that does not change the exit code: the highest-MAC master holds a Max Master far above the highest MAC on the trunk,
// so every wrap-around scan polls the extra addresses. Only with --max-masters.
func Warnings(o Options, rows []Row) []string {
	if o.Masters == nil {
		return nil
	}
	top, highest := o.all()[0], 0
	for _, m := range o.all() {
		if m.MAC > top.MAC {
			top = m
		}
		highest = max(highest, m.MAC)
	}
	for _, r := range rows {
		highest = max(highest, r.MAC)
	}
	for mac := range o.Existing.MACs {
		highest = max(highest, mac)
	}
	if gap := top.Max - highest; gap > o.MaxGap {
		return []string{fmt.Sprintf("warning: the highest-MAC master (MAC %d) has Max Master %d, %d above the highest MAC %d (--max-gap %d): "+
			"every wrap-around scan polls the extra addresses (a figure of ours: the vendor texts say \"with room\", not how much)", top.MAC, top.Max, gap, highest, o.MaxGap)}
	}
	return nil
}
