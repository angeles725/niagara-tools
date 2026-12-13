package readtools

// What n4_clock_check says (data only). The engine announces a step of 1 s or more with a WARNING
// "System clock modified: <n>ms" on the logger sys.engine (EngineManager.java:241-291, 4.14.0.162); a
// BACnet Time Synchronization is the one path that also leaves an audit record (TimeSyncHandler.java:
// AuditEvent "Changed", "Station", "Time Synch" or "UTC Time Synch"). Slot names are from the sources;
// none is confirmed on a live station.

const (
	clockPlatformOrd = "station:|slot:/Services/PlatformServices"
	clockSystemName  = "SystemService"
	clockLogger      = "sys.engine"
	clockLogLike     = "message like 'System clock modified*'"
	clockAuditWhere  = "(slotName = 'Time Synch' or slotName = 'UTC Time Synch')"
	clockLogQuery    = "select timestamp.encodeToString, message"
	clockFloorYear   = 2015
	clockWindow      = "30d"
	clockMaxEvents   = 50
	clockEngineSecs  = 1.0 // the engine announces a step of 1 s or more
)

var clockLogFields = []string{"timestamp", "message"}

const (
	clockNote = "the station cannot say who changed its clock; a step under 1 s is not announced; a daylight-saving change and " +
		"a zone change move neither the epoch milliseconds nor the ticks, so they are never steps (DST); an absent event line is " +
		"not proof that no step happened, because the log history keeps only what its service keeps"
	clockNetNote = "the net step since boot: a step forward and a step back cancel (the printed times have the resolution " +
		"shown in tolerance_s)"
	clockFloorNote = "current_time is before 2015-01-01: a licence file is read only at start and tested once, against that date " +
		"and its own dates, and nothing loads it again after the clock is corrected, so a boot with such a date needs a restart " +
		"once the date is right"
	clockZoneDiffers = "the two printed times carry different zone names (%q and %q): a daylight-saving change between them moves " +
		"the printed time and not the clock, so the step cannot be read from them"
	clockBadForm = "the printed boot time or current time is not in the form 'D mon YYYY HH:MM[:SS] ZONE' (got %q and %q): " +
		"the step cannot be computed from them"
)
