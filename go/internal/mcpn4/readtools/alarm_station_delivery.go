package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The delivery state of a Station recipient (#1212). A BStationRecipient has no delivery slot
// of its own (it declares transitions, routeAcks and remoteStation); the state sits on the alarms
// extension (BNiagaraAlarmDeviceExt) of the NiagaraStation the recipient names. One BQL over
// niagaraDriver:NiagaraStation, sent only when an audited station has a Station recipient, gives
// every station with that extension's four slots. A read that fails leaves delivery null.

const (
	stationRecipientType = "alarm:StationRecipient"
	// niagaraStationsQuery's columns are read by position. The time columns are encodeToString text.
	niagaraStationsQuery = "select slotPath, name, enabled, status, alarms.workerState, alarms.lastSendTime.encodeToString, " +
		"alarms.lastSendFailureTime.encodeToString, alarms.lastSendFailureCause from niagaraDriver:NiagaraStation"
)

var niagaraStationFields = []string{"path", "name", "enabled", "status", "worker_state", "last_send", "last_send_failure", "cause"}

// Problems and notes of the delivery check, as data.
const (
	probStationNotFound = "station_not_found: remoteStation %q names no NiagaraStation"
	probStationDisabled = "station_disabled: the NiagaraStation %q is disabled, so no alarm is sent to it"
	probStationFault    = "station_fault: the NiagaraStation %q is in fault (status %s)"
	probSendFailing     = "send_failing: the last send failed at %s, after the last send at %s: %s"
	probSendFailingNone = "send_failing: the last send failed at %s and none has succeeded: %s"
	probDeliveryUnread  = "delivery_unread: the delivery state of the recipient was not read"
	noteStationsUnread  = "the NiagaraStation list was not read (%s): delivery is not known"
	noteNoRemote        = "remoteStation is empty: there is no station to read"
	noteAmbiguous       = "%d NiagaraStations are named %q: delivery is not read from any of them"
	noteStationsCut     = "the NiagaraStation list was cut at the row limit: a station named %q may be missing from it"
)

// addDeliveryAudit adds delivery (and delivery_note and a problem when it is null) to each
// Station recipient of entries; the stations are read once, and not at all without a Station recipient.
func (t *Tools) addDeliveryAudit(entries []any, timeout int) {
	var mine []*pyjson.Object
	for _, e := range entries {
		if r := e.(*pyjson.Object); get(r, "type") == stationRecipientType {
			mine = append(mine, r)
		}
	}
	if len(mine) == 0 {
		return
	}
	columns, rows, capped, _, err := t.query(RootOrd, niagaraStationsQuery, bql.DefaultMaxRows, timeout)
	var stations []*pyjson.Object
	if err == nil {
		stations, err = bql.ByPosition(columns, rows, niagaraStationFields)
	}
	for _, r := range mine {
		remote := ""
		if s, _ := get(r, "settings").(*pyjson.Object); s != nil {
			remote = strings.TrimSpace(pyjson.Str(get(s, "remoteStation")))
		}
		switch {
		case remote == "":
			unread(r, noteNoRemote, false) // probNoStation already names it
		case err != nil:
			unread(r, fmt.Sprintf(noteStationsUnread, err), true)
		default:
			deliveryOf(r, remote, stations, capped)
		}
	}
}

// deliveryOf sets delivery of recipient r from the stations named remote.
func deliveryOf(r *pyjson.Object, remote string, stations []*pyjson.Object, capped bool) {
	var found []*pyjson.Object
	for _, s := range stations {
		if pyjson.Str(get(s, "name")) == remote || lastSegment(slotPathOf(get(s, "path"))) == remote {
			found = append(found, s)
		}
	}
	switch {
	case len(found) > 1:
		unread(r, fmt.Sprintf(noteAmbiguous, len(found), remote), true)
	case len(found) == 0 && capped:
		unread(r, fmt.Sprintf(noteStationsCut, remote), true)
	case len(found) == 0:
		r.Set("delivery", obj("station_exists", false, "station", remote, "enabled", nil, "status", nil, "last_send", nil,
			"last_send_failure", nil, "last_send_failure_cause", nil, "worker_state", nil))
		addProblem(r, fmt.Sprintf(probStationNotFound, remote))
	default:
		s := found[0]
		enabled := map[string]any{"true": true, "false": false}[strings.ToLower(strings.TrimSpace(pyjson.Str(get(s, "enabled"))))]
		status := strings.TrimSpace(pyjson.Str(get(s, "status")))
		send, failed := bql.IsoOrNull(cell(s, "last_send")), bql.IsoOrNull(cell(s, "last_send_failure"))
		cause := any(nil)
		if c := strings.TrimSpace(pyjson.Str(get(s, "cause"))); c != "" && failed != nil {
			cause = cutSetting(c)
		}
		r.Set("delivery", obj("station_exists", true, "station", remote, "enabled", enabled, "status", status,
			"last_send", send, "last_send_failure", failed, "last_send_failure_cause", cause,
			"worker_state", strings.TrimSpace(pyjson.Str(get(s, "worker_state")))))
		if enabled == false || hasFlag(status, "disabled") {
			addProblem(r, fmt.Sprintf(probStationDisabled, remote))
		}
		if hasFlag(status, "fault") {
			addProblem(r, fmt.Sprintf(probStationFault, remote, status))
		}
		if p := sendFailing(send, failed, cause); p != "" {
			addProblem(r, p)
		}
	}
}

// sendFailing is the send_failing problem when the failure time is later than the send time (or
// a failure is recorded and no send ever succeeded), else "".
func sendFailing(send, failed, cause any) string {
	f, ok := failed.(string)
	if !ok || f == "" {
		return ""
	}
	text := "no cause was given"
	if c, ok := cause.(string); ok {
		text = c
	}
	s, hasSend := send.(string)
	if !hasSend {
		return fmt.Sprintf(probSendFailingNone, f, text)
	}
	tf, errF := time.Parse(time.RFC3339, f)
	ts, errS := time.Parse(time.RFC3339, s)
	if errF != nil || errS != nil || !tf.After(ts) {
		return ""
	}
	return fmt.Sprintf(probSendFailing, f, s, text)
}

// unread sets delivery null with its note; notClean adds the problem that keeps the recipient out
// of the clean count.
func unread(r *pyjson.Object, note string, notClean bool) {
	r.Set("delivery", nil)
	r.Set("delivery_note", note)
	if notClean {
		addProblem(r, probDeliveryUnread)
	}
}

func addProblem(r *pyjson.Object, p string) {
	list, _ := get(r, "problems").([]any)
	r.Set("problems", append(list, p))
}

// hasFlag is whether the BStatus text ({down,alarm}) names flag.
func hasFlag(status, flag string) bool {
	for _, f := range strings.Split(strings.Trim(status, "{} "), ",") {
		if strings.EqualFold(strings.TrimSpace(f), flag) {
			return true
		}
	}
	return false
}
