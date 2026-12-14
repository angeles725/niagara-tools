package readtools

import (
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reads of n4_restart_forensics. A source the station cannot answer is a section with
// status not_checked (or the typed spy status) and its reason, never an omitted field.

const (
	rfManagerPage = "sysManagers/stationManager"
	rfSaveRow     = "lastSuccessfulSaveTime"
)

// rfSource is one timed source: its section of the reply and the time it gave (ok false when none).
type rfSource struct {
	section *pyjson.Object
	at      time.Time
	ok      bool
}

// notChecked is the section of a source that was not read.
func notCheckedSection(reason string) *pyjson.Object {
	return obj("status", notChecked, "reason", reason)
}

// failed is a section for a read that failed: an authentication failure fails the call, anything
// else is the reason the source is not checked.
func (t *Tools) failed(err error) (*pyjson.Object, error) {
	section, fatal := t.sectionError(err)
	if fatal != nil {
		return nil, fatal
	}
	return notCheckedSection(pyjson.Str(lookup(section, "error"))), nil
}

// rfPrinted reads the time the station manager prints, "13 dic 2026 23:11 CST" on a 4.15.6.20 station: localized text
// with the zone name and no seconds (read as the start of the minute), in the offset of the station's own clock, which
// is zone when it is known. The ISO form a station may also write is read as it is.
func rfPrinted(text string, zone *time.Location) (time.Time, bool) {
	if at, ok := bql.ParseAbsTime(text); ok {
		return at, true
	}
	p, ok := parsePrinted(text)
	if !ok || zone == nil {
		return time.Time{}, false
	}
	w := p.at
	return time.Date(w.Year(), w.Month(), w.Day(), w.Hour(), w.Minute(), w.Second(), 0, zone), true
}

// rfLastSave reads lastSuccessfulSaveTime from the station manager's spy page; zone is the offset of the station's
// clock (nil when it was not read), in which a localized time is read.
func (t *Tools) rfLastSave(timeout int, zone *time.Location) (*rfSource, error) {
	out, page, err := t.runtimeSpy(rfManagerPage, timeout)
	if err != nil {
		return nil, err
	}
	src := &rfSource{section: out}
	if page == nil {
		return src, nil
	}
	for _, tb := range page.Tables {
		for _, row := range tb.Rows {
			if len(row) != 2 || strings.TrimSpace(row[0]) != rfSaveRow {
				continue
			}
			text := strings.TrimSpace(row[1])
			out.Set("raw", text)
			if at, ok := rfPrinted(text, zone); ok {
				src.at, src.ok = at, true
				out.Set("time", rfAt(at))
			} else {
				out.Set("time", nil)
				out.Set("note", "the station wrote the time in a form this tool does not read as a time")
			}
			return src, nil
		}
	}
	out.Set("status", runtimeUnrecognized)
	out.Set("hint", "the page has no "+rfSaveRow+" row")
	return src, nil
}

// rfRecordBefore is the newest record time of the history id with a timestamp at or before the
// boot; ok false when the history holds none.
func (t *Tools) rfRecordBefore(id string, boot time.Time, timeout int) (time.Time, bool, error) {
	params, err := bql.HistoryParams("", "", rfAt(boot))
	if err != nil {
		return time.Time{}, false, toolError("%s", err.Error())
	}
	ord, err := bql.ComposeFilteredHistoryOrd(id, params, "select timestamp.encodeToString", "", bql.AuditOrder)
	if err != nil {
		return time.Time{}, false, toolError("%s", err.Error())
	}
	columns, raw, _, _, err := t.fetchHistory(ord, 1, timeout)
	if err != nil {
		return time.Time{}, false, err
	}
	rows, err := bql.ByPosition(columns, raw, []string{"timestamp"})
	if err != nil || len(rows) == 0 {
		return time.Time{}, false, err
	}
	at, ok := bql.ParseAbsTime(strings.TrimSpace(cellText(rows[0], "timestamp")))
	return at, ok, nil
}

// rfLastAudit is the last record of the AuditHistory before the boot: the last thing the previous
// run audited.
func (t *Tools) rfLastAudit(boot time.Time, timeout int) (*rfSource, error) {
	if boot.IsZero() {
		return &rfSource{section: notCheckedSection("the boot time is not known")}, nil
	}
	id, err := bql.ResolveHistoryId(bql.AuditHistoryName, t.Ctx.Session.StationName)
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	at, ok, err := t.rfRecordBefore(id, boot, timeout)
	if err != nil {
		section, err := t.failed(err)
		return &rfSource{section: section}, err
	}
	if !ok {
		return &rfSource{section: obj("status", spyOK, "time", nil, "note", "the AuditHistory holds no record before the boot")}, nil
	}
	return &rfSource{section: obj("status", spyOK, "time", rfAt(at)), at: at, ok: true}, nil
}

// rfLossWindow sets loss_window: the time between the last save and the last record the previous run
// audited, which is the span whose audited changes the station could not have saved. Null with a note
// when either time is unknown or no audited change follows the save.
func rfLossWindow(out *pyjson.Object, save, audit *rfSource) {
	switch {
	case !save.ok || !audit.ok:
		setItem(out, "loss_window", nil, "needs the last save time and the last audit record before the boot, and one of them was not read")
	case !audit.at.After(save.at):
		setItem(out, "loss_window", nil, "no audit record follows the last save before the boot: no audited change is at risk (changes that are not audited are not seen)")
	default:
		out.Set("loss_window", obj("from", rfAt(save.at), "to", rfAt(audit.at), "seconds", audit.at.Sub(save.at).Seconds(),
			"note", "the audited changes inside this span are the ones the previous run had not saved; it does not count a history or alarm record"))
	}
}
