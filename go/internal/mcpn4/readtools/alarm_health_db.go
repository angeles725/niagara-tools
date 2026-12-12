package readtools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The alarm database head-room of n4_alarm_health (#1191): the capacity slot of the alarm
// service's database configuration (one slot load) and one select count(*) over alarm:. The
// file database keeps 500 records by default, at most 250 000, and trims the oldest records
// when full (BFileAlarmDbConfig.java:39-46, 4.14.0.162; block 1474 §1474.5, block 1189 §1189.2).

const (
	// alarmDbConfigOrd is Services/AlarmService/alarmDbConfig, whose capacity slot is read.
	alarmDbConfigOrd = "station:|slot:/Services/AlarmService/alarmDbConfig"
	// alarmDbFileType names the file database configuration; its capacity declares the default 500.
	alarmDbFileType        = "FileAlarmDbConfig"
	alarmDbDefaultCapacity = 500
	// alarmDbWarn is the fraction of the capacity from which the reply warns.
	alarmDbWarn = 0.9
)

// Messages of the alarm database read, as data.
const (
	msgDbSlot     = "slot"
	msgDbDefault  = "declared default (the load left the capacity slot out, as it does for a slot at its default)"
	msgDbNoCap    = "the alarm database capacity could not be read (%s): db is null"
	msgDbOmitted  = "the capacity slot is not in the load of %s and its type %q is not the file database, whose declared default is 500: the capacity is not known, db is null"
	msgDbNoCount  = "the alarm records could not be counted (%s): db is null; capacity is %d"
	msgDbWarning  = "the alarm database holds %d of %d records (%.0f%%): when it is full the oldest alarm records are trimmed"
	msgDbBadValue = "the capacity slot holds %q, not a whole number: db is null"
)

// alarmDbCapacity is the capacity of the alarm database and where it came from, or why neither.
func (t *Tools) alarmDbCapacity() (capacity int, source, note string, err error) {
	nodes, _, err := t.timedLoad(alarmDbConfigOrd, 1)
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return 0, "", "", fatal
		}
		return 0, "", fmt.Sprintf(msgDbNoCap, lookup(section, "error")), nil
	}
	if node := box.Node(box.Children(nodes, ""), "capacity"); node != nil {
		text := strings.TrimSpace(pyjson.Str(lookup(node, "v")))
		n, convErr := strconv.Atoi(text)
		if convErr != nil || n <= 0 {
			return 0, "", fmt.Sprintf(msgDbBadValue, text), nil
		}
		return n, msgDbSlot, "", nil
	}
	kind := ""
	if root := box.Node(nodes, ""); root != nil {
		kind, _ = lookup(root, "t").(string)
	}
	if strings.Contains(kind, alarmDbFileType) {
		return alarmDbDefaultCapacity, msgDbDefault, "", nil
	}
	return 0, "", fmt.Sprintf(msgDbOmitted, alarmDbConfigOrd, kind), nil
}

// alarmDb sets db, db_note and warning on out; ms is the time of the count read. A value the
// station did not give leaves db null with a note, never a guess.
func (t *Tools) alarmDb(out *pyjson.Object, timeout int) (ms int, err error) {
	capacity, source, note, err := t.alarmDbCapacity()
	if err != nil {
		return 0, err
	}
	records, countNote, ms := t.countRows(bql.ComposeAlarmOrd(bql.AlarmCountQuery, "", ""), timeout)
	n, counted := records.(int)
	out.Set("db", nil)
	switch {
	case note != "":
		out.Set("db_note", note)
	case !counted:
		out.Set("db_note", fmt.Sprintf(msgDbNoCount, countNote, capacity))
	default:
		fraction := float64(n) / float64(capacity)
		out.Set("db", obj("records", n, "capacity", capacity, "fraction", math.Round(fraction*1000)/1000, "capacity_source", source))
		if fraction >= alarmDbWarn {
			out.Set("warning", fmt.Sprintf(msgDbWarning, n, capacity, fraction*100))
		}
	}
	return ms, nil
}
