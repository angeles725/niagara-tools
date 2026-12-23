package readtools

import (
	"fmt"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// expiry_state of n4_override_audit (#1286): each override's expiry read against the station's own
// clock (the SystemService systemTime, never this machine's) and the point's maxOverrideDuration.
// A timed override arms a timer of its duration and stores the expiry as wall time; at a start the
// timer is re-armed from that stored time (WritableSupport, control-rt :75-94, :225-243), so after a
// boot with a wrong date an override can keep an expiry that has passed, or one decades away. Both
// readings are the audit's to show; the cause is not: a clock step moves the shown time too.

// The states of expiry_state. A timed override whose expiry or the station's clock could not be
// read has a null state and counts under oaUnread.
const (
	oaPast, oaBeyond, oaOK, oaNone, oaUnread = "past", "beyond_max", "ok", "none", "unread"

	// oaDefaultMargin is past_margin's default; the margin and the 366-day limit are this tool's own
	// figures: no platform source gives either.
	oaDefaultMargin = "5m"
	oaDefaultLimit  = 366 * 24 * time.Hour

	oaSrcFacet = "the point's maxOverrideDuration facet"
	oaSrcOurs  = "366 days (this tool's own figure, not the platform's: the point has no maxOverrideDuration)"

	oaBadMargin = "past_margin must be a span such as 5m, 1h or 1d, got %s"
	oaNoClock   = "the station's systemTime could not be read as a whole timestamp (%s): no expiry state is given, never a guess against this machine's clock"
	oaNoExpiry  = "the override's overrideExpiration was not read as a time (the slot load failed, was not made, or holds no time): no expiry state"

	oaExpiryNote = "expiry_state compares each expiry with the station's own clock: past means the expiry is more than past_margin " +
		"behind it (the timer should have fired), beyond_max that it is further ahead than the point's maxOverrideDuration (or 366 days, " +
		"this tool's own figure, when the point has none), ok a timed override inside those limits, none a permanent one. " +
		"past and beyond_max can mean an override re-armed after a boot with a wrong date (the platform arms the timer from the stored wall " +
		"time), but a clock step moves the shown time too, so a past reading within the step is not yet a stuck override."
)

// oaExpiry is what the override's own load gave: the expiry as a time and the point's limit.
type oaExpiry struct {
	at       time.Time
	atOK     bool
	limit    int64 // maxOverrideDuration in ms, when the facet is set and above 0
	limitSet bool
}

// readExpirySlots reads overrideExpiration and the facets from a writable's loaded nodes.
func readExpirySlots(nodes *pyjson.Object) *oaExpiry {
	e := &oaExpiry{}
	e.at, e.atOK = bql.ParseAbsTime(box.TextOf(nodes, "overrideExpiration"))
	if ms, found, ok := box.FacetMs(box.TextOf(nodes, "facets"), limitFacet); found && ok && ms > 0 {
		e.limit, e.limitSet = ms, true
	}
	return e
}

// oaMargin is past_margin as a span.
func oaMargin(args *pyjson.Object) (time.Duration, string, error) {
	text := strArg(args, "past_margin", oaDefaultMargin)
	d, ok := bql.ParseSpan(text)
	if !ok {
		return 0, "", toolError(oaBadMargin, pyjson.StrRepr(text))
	}
	return d, text, nil
}

// stationNow is the station's own time, from the SystemService; why says why not.
func (t *Tools) stationNow() (time.Time, string, error) {
	system, err := t.healthSystem()
	if err != nil {
		return time.Time{}, "", err
	}
	if text, failed := lookup(system, "error").(string); failed {
		return time.Time{}, text, nil
	}
	text, _ := lookup(system, systemTimeSlot).(string)
	now, perr := time.Parse(time.RFC3339Nano, text)
	if perr != nil {
		return time.Time{}, fmt.Sprintf("%s is %s", systemTimeSlot, pyjson.StrRepr(text)), nil
	}
	return now, "", nil
}

// classify sets the expiry state of each override. The station is read for its time only when an
// override has an expiry.
func (r *oaRun) classify(over []oaWritable, margin time.Duration) error {
	var now time.Time
	var why string
	for _, w := range over {
		if w.expires != nil {
			var err error
			if now, why, err = r.t.stationNow(); err != nil {
				return err
			}
			if why != "" {
				r.notes = append(r.notes, fmt.Sprintf(oaNoClock, why))
			}
			break
		}
	}
	for i := range over {
		w := &over[i]
		switch {
		case w.expires == nil:
			w.state = oaNone
		case why != "":
			w.state, w.stateNote = oaUnread, fmt.Sprintf(oaNoClock, why)
		case w.exp == nil || !w.exp.atOK:
			w.state, w.stateNote = oaUnread, oaNoExpiry
		default:
			w.state, w.limitMs, w.limitSrc = oaStateOf(w.exp, now, margin)
		}
	}
	return nil
}

// oaStateOf is the state of an expiry at, with the limit it was held to and where that came from.
func oaStateOf(e *oaExpiry, now time.Time, margin time.Duration) (state string, limitMs any, source string) {
	limit, source := oaDefaultLimit, oaSrcOurs
	if e.limitSet {
		limit, source = time.Duration(e.limit)*time.Millisecond, oaSrcFacet
	}
	limitMs = limit.Milliseconds()
	switch {
	case e.at.Before(now.Add(-margin)):
		return oaPast, limitMs, source
	case e.at.Sub(now) > limit:
		return oaBeyond, limitMs, source
	}
	return oaOK, limitMs, source
}

// expiryKeys adds the expiry keys of w to its reply entry.
func (w oaWritable) expiryKeys(entry *pyjson.Object) {
	var state any
	if w.state != oaUnread {
		state = w.state
	}
	entry.Set("expiry_state", state)
	if w.expires == nil {
		return
	}
	entry.Set("expiry_limit_ms", w.limitMs)
	entry.Set("expiry_limit_source", nilIfEmpty(w.limitSrc))
	if w.stateNote != "" {
		entry.Set("expiry_note", w.stateNote)
	}
}

// expiryCounts is counts.expiry_states: how many overrides hold each state.
func expiryCounts(over []oaWritable) *pyjson.Object {
	n := map[string]int{}
	for _, w := range over {
		n[w.state]++
	}
	return obj(oaPast, n[oaPast], oaBeyond, n[oaBeyond], oaOK, n[oaOK], oaNone, n[oaNone], oaUnread, n[oaUnread])
}
