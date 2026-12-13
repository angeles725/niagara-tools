package readtools

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The clock findings of n4_histories_audit (#1285): after a clock step back (or a boot with a wrong
// date) a history extension drops every record until the clock passes the last stored stamp, sits in
// fault with a fixed text and recovers by itself (BHistoryExt.append, block 1482 §1482.3.3: the
// record is refused when stamp <= last stamp + tolerance, the tolerance being 0 for a COV extension
// and the interval divided by 2 for an interval extension). One record stamped in the future blocks
// a history until real time reaches it. Both come from the extension read's status and faultCause
// columns; the future check also reads the station's own time (one SystemService slot load, not
// counted in requests), never this machine's.

const (
	haDefaultFutureMargin = "5m" // ours: no platform source gives a margin
	haClockFaultPrefix    = "Cannot append out-of-order or duplicate record"
	haClockNextMarker     = "Next append can occur after"
	haClockUntilBasis     = "computed: time + half the interval (an interval extension appends once the stamp passes the last stamp + interval / 2)"
	haClockUntilCov       = "computed: a COV extension has tolerance 0, so it appends once the stamp passes the last stamp"
	haClockNoColumns      = "not_checked: the station sent no status and faultCause columns (%s)"
	haClockNoTime         = "not_checked: the station's own time could not be read (%s); this machine's clock is never used"
	haClockNoColumnsWhy   = "it answered fewer than 12 columns"
	haClockRefusedWhy     = "it refused the extension select with them and was asked the 9-column select, counted in requests"
	haClockNote           = "a stale history that is in blocked_by_clock is not a poll or wiring fault: after a clock step back its " +
		"extension drops records until the clock passes the last stored stamp, and recovers by itself; a history in " +
		"future_last_record will not, until real time reaches its last record. The text understates the wait of an " +
		"interval extension by half an interval (blocked_until is computed). The time is the station's, from the " +
		"SystemService systemTime (one slot load, not counted in requests)"
)

// haClock is the clock findings of one audit.
type haClock struct {
	margin     time.Duration
	marginText string
	read       bool // the station sent the status and faultCause columns
	blocked    []*pyjson.Object
	future     []*pyjson.Object
	futureWhy  string // why future_last_record was not checked, "" when it was
}

// clockArgs reads future_margin.
func (r *haRun) clockArgs(args *pyjson.Object) error {
	text := strArg(args, "future_margin", haDefaultFutureMargin)
	d, ok := bql.ParseSpan(text)
	if !ok {
		return toolError(haBadSpan, "future_margin", pyjson.StrRepr(text))
	}
	r.clock.margin, r.clock.marginText = d, text
	return nil
}

// readClock keeps the status and faultCause cells of each extension row, when the station sent them.
func (r *haRun) readClock(columns []string, rows []*pyjson.Object, exts []histExt) {
	if r.clock.read = len(columns) > haFaultColumn; !r.clock.read {
		return
	}
	for i := range exts {
		exts[i].status = strings.TrimSpace(cellText(rows[i], columns[haStatusColumn]))
		exts[i].fault = strings.TrimSpace(cellText(rows[i], columns[haFaultColumn]))
	}
}

// haSystem is the SystemService load of one audit.
type haSystem struct {
	nodes *pyjson.Object
	err   error
	done  bool
}

// systemLoad is the one slot load of the SystemService the audit makes at most (the host model and
// the station's time share it), not counted in requests.
func (r *haRun) systemLoad() (*pyjson.Object, error) {
	if !r.sys.done {
		r.sys.nodes, _, r.sys.err = r.t.timedLoad(systemServiceOrd, 1)
		r.sys.done = true
	}
	return r.sys.nodes, r.sys.err
}

// stationTime is the station's own time from the shared SystemService load; why says why not.
func (r *haRun) stationTime() (time.Time, string, error) {
	nodes, err := r.systemLoad()
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return time.Time{}, "", fatal
		}
		return time.Time{}, fmt.Sprintf("the SystemService could not be read: %s", lookup(section, "error")), nil
	}
	slots := pyjson.NewObject()
	if systemSlotsFrom(nodes, slots, []string{systemTimeSlot}) != nil || slots.Len() == 0 {
		return time.Time{}, "the SystemService answered no systemTime", nil
	}
	text, _ := slots.Get(systemTimeSlot)
	at, perr := time.Parse(time.RFC3339Nano, pyjson.Str(text))
	if perr != nil {
		return time.Time{}, fmt.Sprintf("systemTime is %s", pyjson.StrRepr(pyjson.Str(text))), nil
	}
	return at, "", nil
}

var haClockStamp = regexp.MustCompile(haClockNextMarker + `\s+(.*?)\.?\s*$`)

// clockCheck fills blocked_by_clock from the fault texts and future_last_record from the last
// records against the station's time; the station is read for its time only when an enabled
// extension has a last record that reads as a time.
func (r *haRun) clockCheck(exts []histExt) error {
	c := &r.clock
	if !c.read {
		return nil
	}
	var recorded []histExt
	for _, e := range exts {
		if e.enabled == false {
			continue
		}
		if strings.HasPrefix(e.fault, haClockFaultPrefix) {
			c.blocked = append(c.blocked, blockedByClock(e))
		}
		if e.id != "" {
			if _, ok := bql.ParseAbsTime(strings.TrimSpace(e.last)); ok {
				recorded = append(recorded, e)
			}
		}
	}
	if len(recorded) == 0 {
		return nil
	}
	now, why, err := r.stationTime()
	if err != nil {
		return err
	}
	if why != "" {
		c.futureWhy = fmt.Sprintf(haClockNoTime, why)
		return nil
	}
	for _, e := range recorded {
		at, _ := bql.ParseAbsTime(strings.TrimSpace(e.last))
		if ahead := at.Sub(now); ahead > c.margin {
			c.future = append(c.future, obj("history_id", e.id, "ext", e.path, "last_record", strings.TrimSpace(e.last),
				"ahead_s", int(ahead.Seconds())))
		}
	}
	return nil
}
