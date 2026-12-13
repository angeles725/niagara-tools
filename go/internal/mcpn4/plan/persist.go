package plan

import (
	"fmt"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// A BOX write changes the running component only (#1337): the station writes config.bog at its next
// save, or when the auto-save loop finds that more than its period has passed since the last save
// attempt (StationManager wakes every 60 s; BSystemPlatformService: auto-save on and one hour by
// default, one minute at least). Every executing write reply says persisted false and when the auto-save
// would put the change on disk. The period is one load of the SystemService, never kept across calls.
const (
	systemServiceOrd = "station:|slot:/Services/PlatformServices/SystemService"
	autoSaveSlot     = "isStationAutoSaveEnabled"
	autoSavePeriod   = "stationAutoSaveFrequency"

	msgNotPersisted = "live now; on disk after the next station save"
	msgSaveLoop     = " (the period: the auto-save runs when more than that has passed since its last save attempt, " +
		"checked every 60 s)"
)

// noPersistNote lists the write tools whose reply does not carry persisted: n4_save_station is the save
// itself; n4_make_station_template writes a file; the alarm and discover tools change no component slot.
var noPersistNote = map[string]bool{"n4_save_station": true, "n4_make_station_template": true, "n4_ack_alarm": true,
	"n4_alarm_note": true, "n4_alarm_force_clear": true, "n4_discover_devices": true, "n4_discover_points": true,
	"n4_global_discover_run": true}

// addPersistence sets persisted, persist_note and auto_save_minutes (the period, null when not known) on
// the reply of an executed write. The write already happened: nothing here fails it.
func (e *Engine) addPersistence(name string, c Client, out *pyjson.Object) {
	if out == nil || noPersistNote[name] {
		return
	}
	type period struct {
		minutes float64
		off     bool
		why     string
	}
	got, err := jsonrpc.Recover(func() (period, error) {
		m, off, why := autoSaveMinutes(c)
		return period{m, off, why}, nil
	})
	minutes, off, why := got.minutes, got.off, got.why
	if err != nil {
		why = "reading it failed: " + PyStr(err)
	}
	note := msgNotPersisted
	var value any
	switch {
	case off:
		note += ": auto-save is off (" + autoSaveSlot + " is false)"
	case why != "":
		note += "; the auto-save period could not be read (" + e.Ctx.Scrub(why) + ")"
	default:
		value = minutes
		note += " or the auto-save in " + minuteText(minutes) + msgSaveLoop
	}
	set(out, "persisted", false, "persist_note", note, "auto_save_minutes", value)
}

func minuteText(m float64) string {
	unit := " minutes"
	if m == 1 {
		unit = " minute"
	}
	return strconv.FormatFloat(m, 'f', -1, 64) + unit
}

// autoSaveMinutes is the auto-save period in minutes, off when the station has auto-save off, else why
// it is not known. One load of the SystemService; a period the load left out is at its declared default,
// which the station's type registry gives (a client that cannot read it leaves the period unknown).
func autoSaveMinutes(c Client) (minutes float64, off bool, why string) {
	nodes, err := c.LoadTree(systemServiceOrd, 2, box.LoadOptions{})
	if err != nil {
		return 0, false, "the SystemService could not be loaded: " + errText(err)
	}
	kids := box.Children(nodes, "")
	if n := box.Node(kids, autoSaveSlot); n != nil {
		if v, _ := n.Get("v"); v == "false" {
			return 0, true, ""
		}
	}
	var text any
	if n := box.Node(kids, autoSavePeriod); n != nil {
		text, _ = n.Get("v")
	} else if tl, ok := c.(TypeLoader); ok {
		rootType, _ := box.Node(nodes, "").Get("t")
		spec, _ := rootType.(string)
		def, err := DeclaredDefault(tl, spec, autoSavePeriod)
		if err != nil || def == nil {
			return 0, false, "the load did not send " + autoSavePeriod + " and the type registry gives no default for it"
		}
		text, _ = def.Get("v")
	} else {
		return 0, false, "the load did not send " + autoSavePeriod + ", a slot at its default"
	}
	ms, err := strconv.ParseInt(fmt.Sprint(text), 10, 64)
	if err != nil || ms <= 0 {
		return 0, false, autoSavePeriod + " is " + pyjson.Repr(text) + ", not a number of milliseconds"
	}
	return float64(ms) / 60000, false, ""
}

func errText(err error) string {
	if be, ok := err.(*box.Error); ok {
		return be.Msg
	}
	return err.Error()
}
