package bogaudit

import (
	"strconv"
	"strings"
)

// value is the saved value of a slot of c: a direct slot, or a nested one ("historyConfig/capacity"); ok false when the file has no such
// slot, which Niagara reads as the code default.
func (c *comp) value(name string) (string, bool) {
	if s, ok := c.slots.get(name); ok && s.hasV {
		return s.value, true
	}
	if s, ok := c.nested.get(name); ok {
		return s.value, true
	}
	return "", false
}

// isZero reports whether a saved number reads as 0; an absent slot is the code default 0 and a value that is no number is not judged.
func isZero(v string, saved bool) bool {
	if !saved {
		return true
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	return err == nil && f == 0
}

// historyVolume is CHECK21 (issue #1211, corpus B1474 §1474.4 row 11): a numeric COV history whose changeTolerance is 0 (the default,
// BNumericCovHistoryExt.java:99) records every change; with --controller, a history whose capacity is unlimited ("0:<max>") is not capped
// before the flash is. Reads the bog only; a WARN row per extension, in document order, never a FAIL.
func (a *audit) historyVolume() {
	for _, h := range a.g.comps.keys {
		c := a.g.comp(h)
		if !strings.HasSuffix(c.simpleType(), "HistoryExt") {
			continue
		}
		if tol, saved := c.value("changeTolerance"); c.simpleType() == "NumericCovHistoryExt" && isZero(tol, saved) {
			a.emit("CHECK21", "WARN", c.path, "numeric COV history with changeTolerance 0 (every change is a record): set a tolerance")
		}
		if capacity, ok := c.value("historyConfig/capacity"); a.controller && ok && strings.HasPrefix(capacity, "0:") {
			a.emit("CHECK21", "WARN", c.path, "history with unlimited capacity (capacity "+capacity+") on a controller: "+
				"nothing caps it before the flash does, set a record count")
		}
	}
}
