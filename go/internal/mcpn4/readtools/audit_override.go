package readtools

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The duration the station could apply to an override row of n4_read_audit (#1219). The record keeps the
// argument as sent, so a duration of 0 reads "permanent" even when the station cut it to the point's
// maxOverrideDuration (WritableSupport.override, control-rt :223-233: a request of 0 or above the limit
// becomes the limit when that is above 0). The limit is read now: the point's own facet, else the station's
// sysInfo facet, as the n4_invoke_action dry run does (#1186); the facet at the time of the record is not
// stored, so the field says "as configured now". One load per distinct target of the page, and one of the
// station root when a point has no facet of its own.

// msgAuditNever is the fixed note of every n4_read_audit reply; the registry description and the README say
// the same text.
const msgAuditNever = "changes made by links, schedules, timers, programs, driver reads, an override that expires, and ping write no audit record"

const (
	limitFacet       = "maxOverrideDuration"
	srcPoint         = "the point's facets"
	srcStation       = "the station's sysInfo facets"
	srcNone          = "none"
	srcNotRead       = "not read"
	basisNow         = "as configured now"
	msgNoDuration    = "the value %q is not a duration this tool reads"
	msgTargetUnread  = "the target %s could not be read now (%s): its limit is unknown"
	msgStationUnread = "the maxOverrideDuration limit could not be read (the point has no facet of its own and the station's sysInfo facets did not load: %s)"
)

// overrideSlots are the actions whose record holds an override argument.
var overrideSlots = map[string]bool{"active": true, "inactive": true, "override": true}

// limitRead is the limit of one target: its ms, where it came from, or why it is unknown.
type limitRead struct {
	ms     int64
	source string
	failed string // the target could not be read
	unread string // the limit could not be read
}

// auditOverrides adds override to each Invoked active, inactive or override row whose value holds a duration.
func (t *Tools) auditOverrides(rows []*pyjson.Object) error {
	limits := map[string]*limitRead{}
	var station *limitRead // the station root's limit, read once
	for _, row := range rows {
		value := pyjson.Str(cell(row, "value"))
		if cell(row, "operation") != "Invoked" || !overrideSlots[pyjson.Str(cell(row, "slot"))] || strings.TrimSpace(value) == "" {
			continue
		}
		requested, number, ok := parseOverrideValue(value)
		if !ok {
			row.Set("override", nil)
			row.Set("override_note", fmt.Sprintf(msgNoDuration, value))
			continue
		}
		target := pyjson.Str(cell(row, "target"))
		l := limits[target]
		if l == nil {
			var err error
			if l, err = t.pointLimit(target, &station); err != nil {
				return err
			}
			limits[target] = l
		}
		setOverride(row, requested, l, target)
		if number != "" { // a numeric override: the value held, as the station printed it
			setAfter(row, "requested", "requested_value", number)
		}
	}
	return nil
}

// pointLimit reads target's facets, then the station's when the point has none (read once, into station).
func (t *Tools) pointLimit(target string, station **limitRead) (*limitRead, error) {
	nodes, err := t.Ctx.Session.Client.(Client).LoadTree(bql.StationSlot+target, 1, box.LoadOptions{})
	if err != nil {
		if isAuth(err) {
			return nil, err
		}
		return &limitRead{failed: err.Error()}, nil
	}
	if ms, found, ok := facetMs(facetText(nodes, "facets"), limitFacet); found {
		return &limitRead{ms: ms, source: srcPoint, unread: unreadIf(!ok, "the point's maxOverrideDuration is not a duration")}, nil
	}
	if *station == nil {
		*station = &limitRead{source: srcStation}
		root, err := t.Ctx.Session.Client.(Client).LoadTree(RootOrd, 1, box.LoadOptions{})
		switch {
		case err != nil && isAuth(err):
			return nil, err
		case err != nil:
			(*station).unread = err.Error()
		default:
			ms, found, ok := facetMs(facetText(root, "sysInfo"), limitFacet)
			(*station).ms = ms
			if !found {
				(*station).source = srcNone
			} else if !ok {
				(*station).unread = "the station's maxOverrideDuration is not a duration"
			}
		}
	}
	return *station, nil
}

func unreadIf(cond bool, why string) string {
	if cond {
		return why
	}
	return ""
}

func isAuth(err error) bool {
	var be *box.Error
	return errors.As(err, &be) && be.IsAuth()
}

// setOverride puts override (and override_note when the limit is unknown) on row.
func setOverride(row *pyjson.Object, requested int64, l *limitRead, target string) {
	switch {
	case l.failed != "":
		row.Set("override", nil)
		row.Set("override_note", fmt.Sprintf(msgTargetUnread, target, l.failed))
		return
	case l.unread != "":
		row.Set("override", obj("requested", asDuration(requested), "max_override_duration", nil, "applied_duration", nil,
			"source", srcNotRead, "basis", basisNow))
		row.Set("override_note", fmt.Sprintf(msgStationUnread, l.unread))
		return
	}
	var max any
	applied := asDuration(requested)
	if l.source != srcNone {
		max = l.ms
		if l.ms > 0 && (requested == 0 || requested > l.ms) {
			applied = l.ms
		}
	}
	row.Set("override", obj("requested", asDuration(requested), "max_override_duration", max, "applied_duration", applied,
		"source", l.source, "basis", basisNow))
}

// asDuration is ms as the reply shows it: permanent for 0.
func asDuration(ms int64) any {
	if ms == 0 {
		return durationPermanent
	}
	return ms
}

// facetText is the Facets text of slot name of the loaded nodes ("" when the slot is not sent).
func facetText(nodes *pyjson.Object, name string) string {
	if n := box.Node(nodes, name); n != nil {
		v, _ := n.Get("v")
		s, _ := v.(string)
		return s
	}
	return ""
}

// facetMs is the RelTime facet key holds in a Facets text such as "a=s:x|maxOverrideDuration=r:60000":
// found is false when the key is absent, ok when its value is a whole number of ms.
func facetMs(facets, key string) (ms int64, found, ok bool) {
	for _, part := range strings.Split(facets, "|") {
		k, v, has := strings.Cut(part, "=")
		if !has || k != key {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimPrefix(v, "r:"), 10, 64)
		return n, true, err == nil && strings.HasPrefix(v, "r:") && n >= 0
	}
	return 0, false, false
}

// setAfter puts key=value in the override object of row, right after the key after.
func setAfter(row *pyjson.Object, after, key string, value any) {
	o, _ := row.Get("override")
	old, ok := o.(*pyjson.Object)
	if !ok {
		return
	}
	next := pyjson.NewObject()
	for _, k := range old.Keys() {
		v, _ := old.Get(k)
		next.Set(k, v)
		if k == after {
			next.Set(key, value)
		}
	}
	row.Set("override", next)
}
