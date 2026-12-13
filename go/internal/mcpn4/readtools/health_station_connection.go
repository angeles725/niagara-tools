package readtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The client connection of a down NiagaraStation (device_detail, #1224). A station-to-station link with
// a certificate problem fails silently: the device says down and the cause is only on the station's
// client connection, which has its last failure cause, when it tries again and whether it uses foxs.
// One query over the fox:FoxClientConnection rows, joined to the bad station by the parent path, sent
// only when a bad NiagaraStation is listed (so at most one more request, whatever the network count).
// Slot names are those of BFoxClientConnection (fox-rt sys/BFoxClientConnection.java:114-119); the
// query was not run on a station (the README says so). A value the station did not give is null.
const (
	niagaraStationType = "niagaraDriver:NiagaraStation"
	stationConnQuery   = "select slotPath, useFoxs, port, lastFailureTime, lastFailureCause, retryPeriod, " +
		"nextAttemptTime from fox:FoxClientConnection"
	stationConnFailed = "the client connection query failed (%s): client_connection and cause_class are null"
	stationConnNone   = "no client connection row answered for %s: client_connection and cause_class are null"
)

var stationConnColumns = []string{"Slot Path", "UseFoxs", "Port", "LastFailureTime", "LastFailureCause", "RetryPeriod",
	"NextAttemptTime"}

// causeClasses is the table of words that class a connection failure text, checked in order, each word
// matched in lower case anywhere in the text. The words are taken from the 4.14.0.162 code
// (CoreClientTrustManager refusals, the fox client's connect and authentication failures) and are not
// exhaustive: a text none of them matches is "other", and the raw text is always returned beside the class.
var causeClasses = []struct {
	class string
	words []string
}{
	{"certificate", []string{"certificate", "host name", "exemption", "tls", "ssl", "handshake"}},
	{"authentication", []string{"authentication failed"}},
	{"unreachable", []string{"refused", "timeout", "timed out", "no route", "unreachable", "unknown host"}},
}

// causeClass is the class of a failure text: nil for no text, else the first class whose word it holds, else other.
func causeClass(cause any) any {
	text, ok := cause.(string)
	if !ok {
		return nil
	}
	lower := strings.ToLower(text)
	for _, c := range causeClasses {
		for _, w := range c.words {
			if strings.Contains(lower, w) {
				return c.class
			}
		}
	}
	return "other"
}

// addStationConnections adds client_connection and cause_class to each bad NiagaraStation of bad.
func (t *Tools) addStationConnections(bad map[string]*pyjson.Object, devices []*pyjson.Object, base string, maxRows,
	timeout int, notes *[]string) error {
	var stations []string
	for _, row := range devices {
		path := cellText(row, "Slot Path")
		if bad[path] != nil && cellText(row, "Type") == niagaraStationType {
			stations = append(stations, path)
		}
	}
	if len(stations) == 0 {
		return nil
	}
	conns, err := t.stationConnections(base, maxRows, timeout, notes)
	if err != nil {
		return err
	}
	for _, path := range stations {
		conn := conns[path]
		if conn == nil { // an untyped nil: a typed nil *pyjson.Object in a reply crashes the encoder
			bad[path].Set("client_connection", nil)
			bad[path].Set("cause_class", nil)
			if conns != nil {
				*notes = append(*notes, fmt.Sprintf(stationConnNone, path))
			}
			continue
		}
		bad[path].Set("client_connection", conn)
		bad[path].Set("cause_class", causeClass(lookup(conn, "last_failure_cause")))
	}
	return nil
}

// stationConnections is the connection facts by station path; nil (and a note) when the query failed.
func (t *Tools) stationConnections(base string, maxRows, timeout int, notes *[]string) (map[string]*pyjson.Object, error) {
	columns, raw, _, _, err := t.query(base, stationConnQuery, maxRows, timeout)
	var rows []*pyjson.Object
	if err == nil {
		rows, err = bql.ByPosition(columns, raw, stationConnColumns)
	}
	if err != nil {
		section, err := t.sectionError(err)
		if err == nil {
			*notes = append(*notes, fmt.Sprintf(stationConnFailed, cellText(section, "error")))
		}
		return nil, err
	}
	out := map[string]*pyjson.Object{}
	for _, row := range rows {
		out[parentPath(cellText(row, "Slot Path"))] = obj("use_foxs", boolOrNull(cellText(row, "UseFoxs")),
			"port", intOrNull(cellText(row, "Port")), "last_failure_time", textOrNull(cellText(row, "LastFailureTime")),
			"last_failure_cause", textOrNull(cellText(row, "LastFailureCause")),
			"retry_period", textOrNull(cellText(row, "RetryPeriod")),
			"next_attempt_time", textOrNull(cellText(row, "NextAttemptTime")))
	}
	if len(out) == 0 {
		out = map[string]*pyjson.Object{} // answered, no row: not a failed query
	}
	return out, nil
}

// boolOrNull is a cell as a boolean, null for any other text.
func boolOrNull(cell string) any {
	if b := enabledCell(cell); b != nil {
		return b
	}
	return nil
}

// intOrNull is a cell as a whole number, null for any other text.
func intOrNull(cell string) any {
	if n, err := strconv.Atoi(strings.TrimSpace(cell)); err == nil {
		return n
	}
	return nil
}
