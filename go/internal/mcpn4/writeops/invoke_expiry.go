package writeops

import (
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// What the read-back holds overrideExpiration to (#1186): nothing (the emergency actions start no
// timer), null (auto clears it, WritableSupport.auto), or the planned duration (override sets it to the
// station's time plus the effective duration, :235-243).
const (
	expiryNone = iota
	expiryAbsent
	expiryPlanned
)

// expiryTolerance is the slack between the station's overrideExpiration and our clock plus the
// effective duration: the read follows the invoke by a moment, and the two clocks are not synchronised.
const expiryTolerance = 5 * time.Second

// stateNow is the clock the read-back compares overrideExpiration with.
var stateNow = time.Now

// msgAuditNote is the one note of an override reply: what the station's audit trail shows.
const msgAuditNote = "the station's audit record keeps the duration as sent (permanent for 0) and the automatic release " +
	"at expiry writes no audit record"

// withDuration is d with the dry run's duration plan: what the read-back checks the expiration against.
func (d stateExpect) withDuration(dp *durationPlan) stateExpect {
	if dp != nil {
		d.dur = dp
	}
	return d
}

// expiryReading is overrideExpiration as read: the text (nil for the null time, or when the slot is not
// sent, as a default slot is not), its time, and unreadable when the text is no BAbsTime.
type expiryReading struct {
	text       any
	at         time.Time
	unreadable bool
}

func readExpiry(nodes *pyjson.Object) expiryReading {
	var text string
	if n := box.Node(nodes, "overrideExpiration"); n != nil {
		v, _ := n.Get("v")
		text, _ = v.(string)
	}
	if bql.IsoOrNull(text) == nil {
		return expiryReading{}
	}
	at, ok := bql.ParseAbsTime(text)
	return expiryReading{text: text, at: at, unreadable: !ok}
}

// expiryVerdict narrows a verified out reading by the expiration: unverified when it cannot be read,
// mismatch when it disagrees with what the action sets; an unknown effective duration is not checked.
func expiryVerdict(d stateExpect, verdict string, e expiryReading) string {
	if verdict != "verified" || d.expiry == expiryNone {
		return verdict
	}
	if e.unreadable {
		return "unverified"
	}
	switch {
	case d.expiry == expiryAbsent:
		if e.text != nil {
			return "mismatch"
		}
	case d.dur != nil && d.dur.known && d.dur.effective == 0:
		if e.text != nil {
			return "mismatch"
		}
	case d.dur != nil && d.dur.known:
		want := stateNow().Add(time.Duration(d.dur.effective) * time.Millisecond)
		if e.text == nil || e.at.Before(want.Add(-expiryTolerance)) || e.at.After(want.Add(expiryTolerance)) {
			return "mismatch"
		}
	}
	return verdict
}

// annotate adds expires (the station's overrideExpiration, nil when none) to the observed out and, for
// an override, the effective duration (nil when the limit was unreadable) and the audit note.
func (d stateExpect) annotate(observed any, e expiryReading) {
	o, ok := observed.(*pyjson.Object)
	if !ok || d.expiry == expiryNone {
		return
	}
	if d.expiry == expiryPlanned {
		var eff any
		if d.dur != nil && d.dur.known {
			eff = d.dur.effective
		}
		o.Set("effective_duration", eff)
	}
	o.Set("expires", e.text)
	if d.expiry == expiryPlanned {
		o.Set("audit_note", msgAuditNote)
	}
}
