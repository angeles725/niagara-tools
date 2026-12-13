package readtools

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

// The candidates of n4_dr_load_report and the repeat window. A candidate is a slot written often in the
// window that is rebuildable: its name does not suggest a setpoint, it has no operator flag, and no link
// writes into it (the source of a link may be an operator write path). A slot that cannot be judged is
// excluded with its reason, never listed.

// drSetpointName is a slot name that suggests a value somebody entered and the station cannot rebuild.
var drSetpointName = regexp.MustCompile(`(?i)set.?point|set.?pt|^sp\d*$|target|limit|fallback|default|override|^min|^max|^enable`)

// drCandidates are the best-ranked groups that pass the rules (each reads one component), and the
// groups left out with the reason.
func (t *Tools) drCandidates(ranked []drGroup) (cands, excluded []any, err error) {
	cands, excluded = []any{}, []any{}
	reads := 0
	for _, g := range ranked {
		why := ""
		name := g.slot[strings.LastIndex(g.slot, "/")+1:]
		switch {
		case g.events < drMinEvents:
			why = fmt.Sprintf("%d events in the window, fewer than %d: not written often", g.events, drMinEvents)
		case drSetpointName.MatchString(name):
			why = "the slot name " + name + " suggests a setpoint: never a candidate"
		case reads >= drMaxReads:
			why = fmt.Sprintf("not read: only the %d best-ranked slots are checked for links", drMaxReads)
		default:
			reads++
			if why, err = t.drLinked(g.slot); err != nil {
				return nil, nil, err
			}
		}
		if why != "" {
			excluded = append(excluded, obj("slot_path", g.slot, "events", g.events, "reason", why))
			continue
		}
		cands = append(cands, obj("slot_path", g.slot, "events", g.events, "bytes", g.bytes(), "why", fmt.Sprintf(
			"%d events in the last window and the slot name does not suggest a setpoint; it has no operator flag and no link writes into it. "+
				"Rebuildable only if its value is calculated: confirm that before flagging it Non-Critical", g.events)))
	}
	return cands, excluded, nil
}

// drLinked reads the component of the slot path (one load) and returns why the slot is not a candidate, "" when it is.
func (t *Tools) drLinked(slot string) (string, error) {
	if !strings.HasPrefix(slot, "slot:/") || strings.HasSuffix(slot, "/") {
		return "the slot path " + slot + " is not a slot: path of a slot, so its component could not be read", nil
	}
	i := strings.LastIndex(slot, "/")
	component, name := slot[:i], slot[i+1:]
	if component == "slot:" {
		component = "slot:/"
	}
	nodes, links, err := t.scanOrd("station:|"+component, 0)
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return "", fatal
		}
		return fmt.Sprintf("the component %s could not be read (%v), so its links were not checked", component, lookup(section, "error")), nil
	}
	for _, l := range links {
		if l.targetPath == strings.TrimPrefix(component, "slot:") && l.targetSlot == name {
			return fmt.Sprintf("a link writes into it from %v: the source may be an operator write path", l.sourceOrd), nil
		}
	}
	if node := box.Node(nodes, name); node != nil {
		if flags, _ := lookup(node, "f").(string); strings.Contains(flags, "o") {
			return "the slot carries the operator flag: a value an operator enters", nil
		}
	}
	return "", nil
}

// The repeat window: the page holds the block monitor while it renders, so a second read inside
// drWindowSeconds of the first is refused, per station session.
const drWindowSeconds = 60.0

var drReads sync.Map // drKey -> the clock of the last read, in seconds

type drKey struct {
	ctx     *session.Context
	station string
}

// drRefuseRepeat marks a read and refuses one that follows another too soon.
func (t *Tools) drRefuseRepeat() error {
	station := ""
	if t.Ctx.Session != nil {
		station = t.Ctx.Session.StationName
	}
	wait, refused := drCheck(drKey{t.Ctx, station}, t.Ctx.Clock())
	if refused {
		return toolError("n4_dr_load_report read the page %s a moment ago: it holds the block monitor while it renders, so it is "+
			"read once per call and never polled; call again in %d s", drPage, int(wait)+1)
	}
	return nil
}

// drCheck records a read of key at now and reports whether it comes inside the window of the last one, and how long is left.
func drCheck(key drKey, now float64) (wait float64, refused bool) {
	if last, ok := drReads.Load(key); ok && now-last.(float64) < drWindowSeconds && now >= last.(float64) {
		return drWindowSeconds - (now - last.(float64)), true
	}
	drReads.Store(key, now)
	return 0, false
}
