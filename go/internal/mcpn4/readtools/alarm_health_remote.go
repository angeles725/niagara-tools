package readtools

import (
	"fmt"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// remote=true of n4_alarm_health (#1217). When the link to a Supervisor is down a station does not queue
// alarms for it on disk: on reconnect it replays from its own alarm database every record of the
// classes routed to it whose lastUpdate is later than the lastSendTime mark of its NiagaraStation
// (ND/BNiagaraAlarmDeviceExt.java:352-368, :411, :478-484), and the file alarm database trims the record
// with the oldest alarm time on every append over capacity without looking at whether it was sent
// (AD/AlarmStore.java:680-690). So an alarm can be evicted before the link returns. The stations are those
// a Station recipient names, joined as n4_list_alarm_classes audit does (alarm_station_delivery.go); the
// capacity is the read of #1191 (alarm_health_db.go). Read-only: the recipient scan, one read of the
// stations and their marks, and per station with a mark the reads of alarm_health_replay.go.

const remoteNote = "records below the mark that were never sent cannot be detected this way: a disabled window, a " +
	"restart or a failed batch after a newer one succeeded leaves a record unsent below lastSendTime, and no query finds it"

// Why a station's pending_replay is not a count.
const (
	remoteNoClasses = "no alarm class is routed to a Station recipient of this station, so there is nothing to count"
	remoteNeverSent = "lastSendTime is null: the station was never sent an alarm, so every alarm of its classes waits for " +
		"its first connection and none is counted here"
	remoteUnread = "the recipient scan could not be read (%s): remote is null"
)

// remoteStation is one NiagaraStation named by Station recipients: the recipients, the classes routed to
// them and the delivery the audit read of the station (nil when it could not be joined).
type remoteStation struct {
	name       string
	recipients []any
	classes    []string
	delivery   *pyjson.Object
	note       string // why delivery is nil
}

// alarmRemote is remote of n4_alarm_health; db is the head-room the db read left (db nil: not known,
// with its db_note). ms is the elapsed time of the replay reads.
func (t *Tools) alarmRemote(db any, dbNote any, timeout int) (any, string, int, error) {
	routes, err := t.remoteRoutes(timeout)
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, "", 0, fatal
		}
		return nil, fmt.Sprintf(remoteUnread, lookup(section, "error")), 0, nil
	}
	stations, ms := []any{}, 0
	for _, s := range remoteStations(routes.recipients) {
		entry, took := t.remoteEntry(s, db, dbNote, timeout)
		stations, ms = append(stations, entry), ms+took
	}
	return obj("stations", stations, "recipients_truncated", routes.truncated, "note", remoteNote), "", ms, nil
}

// remoteRoutes is the recipient scan of n4_list_alarm_classes audit: classes, recipients, the links
// between them, and each Station recipient's delivery.
func (t *Tools) remoteRoutes(timeout int) (*alarmRouting, error) {
	classes, err := t.selectKeyed(alarmClassesQuery, alarmClassFields, timeout)
	if err != nil {
		return nil, err
	}
	recipients, err := t.selectKeyed(alarmRecipientsQuery, alarmRecipientFields, timeout)
	if err != nil {
		return nil, err
	}
	for _, c := range classes {
		c.Set("path", slotPathOf(get(c, "path")))
		c.Set("recipients", []any{})
	}
	return t.alarmRoutes(classes, recipients, timeout, true)
}

// remoteStations groups the Station recipients by the station each names, in the order found.
func remoteStations(recipients []any) []*remoteStation {
	var out []*remoteStation
	for _, e := range recipients {
		r := e.(*pyjson.Object)
		if get(r, "type") != stationRecipientType {
			continue
		}
		name := ""
		if s, _ := get(r, "settings").(*pyjson.Object); s != nil {
			name = strings.TrimSpace(pyjson.Str(get(s, "remoteStation")))
		}
		var found *remoteStation
		for _, s := range out {
			if s.name == name {
				found = s
			}
		}
		if found == nil {
			found = &remoteStation{name: name}
			out = append(out, found)
		}
		found.recipients = append(found.recipients, get(r, "path"))
		for _, c := range get(r, "classes").([]any) {
			if n := pyjson.Str(c); !containsString(found.classes, n) {
				found.classes = append(found.classes, n)
			}
		}
		if d, _ := get(r, "delivery").(*pyjson.Object); d != nil {
			found.delivery = d
		} else if found.note == "" {
			found.note = pyjson.Str(get(r, "delivery_note"))
		}
	}
	return out
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
