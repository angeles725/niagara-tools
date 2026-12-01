package spy

import "strings"

// The names of the rules that refuse a path as a state change (PathError.Rule).
const (
	RuleToken  = "tokened_link"
	RuleAction = "action_page"
)

// tokenMarker is what a 4.14 station writes between an action's name and the session's CSRF
// token in the name of the link that runs the action (the slot-escaped "?token="): a path
// holding it, in any letter case, is a state change and never a page.
const tokenMarker = "$3ftoken$3d"

// segMatch says whether one path segment fits a position of an action rule.
type segMatch func(seg string) bool

// lit fits the given names, without case; anySeg fits every name; withPrefix fits a name that
// starts with prefix and goes on, without case.
func lit(names ...string) segMatch {
	return func(seg string) bool {
		for _, n := range names {
			if strings.EqualFold(seg, n) {
				return true
			}
		}
		return false
	}
}

func anySeg(string) bool { return true }

func withPrefix(prefix string) segMatch {
	return func(seg string) bool {
		return len(seg) > len(prefix) && strings.EqualFold(seg[:len(prefix)], prefix)
	}
}

// logLevels are the level words of the logSetup page's links (DEFAULT resets a log).
var logLevels = []string{"OFF", "SEVERE", "WARNING", "INFO", "CONFIG", "FINE", "FINER", "FINEST", "ALL", "DEFAULT"}

// logSetupChild fits a level word, with or without "-<log>".
func logSetupChild(seg string) bool {
	level, log, dashed := strings.Cut(seg, "-")
	return lit(logLevels...)(level) && (!dashed || log != "")
}

// actionRules are the pages that change the station when read, as the whole path from the spy
// root (a position per segment, so a component a user named "Reset" under nav/ is a page).
// They are the 13 groups of the census of a 4.14 station, where an action is a plain link, not a
// POST form; a link with a CSRF token in its name is refused by tokenMarker, whichever the page.
var actionRules = []struct {
	group string
	path  []segMatch
}{
	{"util", []segMatch{lit("util"), lit("gc", "forceThreadDump")}},
	{"engineManager", []segMatch{lit("sysManagers"), lit("engineManager"), lit("resetHogs", "resetPeakScanTime")}},
	{"logSetup", []segMatch{lit("logSetup"), logSetupChild}},
	{"networkInterfaceManager", []segMatch{lit("sysManagers"), lit("networkInterfaceManager"), lit("refresh")}},
	{"schemaManager", []segMatch{lit("sysManagers"), lit("schemaManager"), lit("clear")}},
	{"diagnosticManager", []segMatch{lit("sysManagers"), lit("diagnosticManager"), anySeg}},
	{"scheduleManager", []segMatch{lit("sysManagers"), lit("scheduleManager"), anySeg}},
	{"orionSessionManager", []segMatch{lit("sysManagers"), lit("orionSessionManager"), anySeg}},
	{"orionCursorManager", []segMatch{lit("sysManagers"), lit("orionCursorManager"), anySeg}},
	{"reachableStations", []segMatch{lit("niagaraNetwork"), lit("reachableStations"), anySeg}},
	{"webFileCache", []segMatch{lit("webFileCache"), anySeg, lit("clearCache")}},
	{"unauthenticatedCache", []segMatch{lit("unauthenticatedCache"), lit("clearCache")}},
	{"webDevSetup", []segMatch{lit("webDevSetup"), func(seg string) bool {
		return lit("save", "enableAll", "disableAll")(seg) || withPrefix("enable-")(seg) || withPrefix("disable-")(seg)
	}}},
}

// actionGroup is the group of the census that the clean path belongs to, or "".
func actionGroup(clean string) string {
	segs := strings.Split(clean, "/")
rules:
	for _, rule := range actionRules {
		if len(segs) != len(rule.path) {
			continue
		}
		for i, match := range rule.path {
			if !match(segs[i]) {
				continue rules
			}
		}
		return rule.group
	}
	return ""
}

// tokenAt is where seg holds the marker, compared as ASCII without case, or -1.
func tokenAt(seg string) int {
	for i := 0; i+len(tokenMarker) <= len(seg); i++ {
		if strings.EqualFold(seg[i:i+len(tokenMarker)], tokenMarker) && isASCII(seg[i:i+len(tokenMarker)]) {
			return i
		}
	}
	return -1
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// hasToken reports whether a segment of path holds the marker of a tokened link name.
func hasToken(path string) bool { return tokenAt(path) >= 0 }

// withoutToken is path with every segment cut at its token marker: the clean name of an action
// without the token's value, which a reply never carries.
func withoutToken(path string) string {
	segs := strings.Split(path, "/")
	for i, seg := range segs {
		if at := tokenAt(seg); at >= 0 {
			segs[i] = seg[:at]
		}
	}
	return strings.Join(segs, "/")
}
