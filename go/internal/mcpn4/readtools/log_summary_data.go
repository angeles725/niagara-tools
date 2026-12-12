package readtools

// What n4_log_summary reads and says (#1195), as data. Sources (niagara-research, 4.14.0.162):
// BLogRecord.java:27-39 (logName, severity as the java.util.logging int, message, exception),
// BSeverity.java (the seven levels), BLogHistoryService.java:78-80 (minimumSeverity defaults to
// info; the history is /<station>/LogHistory). No column name or type spec below was read on a
// station: the live check is pending.

const (
	// logServiceBase is the folder holding the service; logServiceQuery reads its settings by
	// position: slot path, enabled, minimumSeverity (a BSeverity frozen enum: its tag).
	logServiceBase  = "station:|slot:/Services"
	logServiceQuery = "select slotPath, enabled, minimumSeverity.encodeToString from history:LogHistoryService"

	logDefaultWindow   = "24h"
	logDefaultTop      = 10
	logDefaultRecords  = 20000
	logDefaultMsgTop   = 5
	logMessageMaxRunes = 200
)

var logServiceFields = []string{"path", "enabled", "minimum"}

// logLevels are the BSeverity tags, severest first, with their java.util.logging ints.
var logLevels = []struct {
	name    string
	ordinal int
}{{"severe", 1000}, {"warning", 900}, {"info", 800}, {"config", 700}, {"fine", 500}, {"finer", 400}, {"finest", 300}}

// Messages of n4_log_summary.
const (
	logNoteRetention = "Records below the service's minimumSeverity are not kept (%s), so these counts never include them."
	logNoteNoWarning = "There is no threshold: the reply counts records and raises no warning from them."
	logNoteNoText    = "The reply holds no message text unless messages_of names one logger (a message may hold addresses or names)."
	logNoteEmpty     = "No record in the window among those the service keeps: that shows no kept record, not that nothing happened."
	logNoteCut       = "The newest %d records of %s were read: the counts cover them only."
	logNoteDisabled  = "The LogHistoryService is disabled: it writes no new record, so the window may be stale."
	logNoteAbsent    = "The station has no LogHistoryService below Services: it keeps no log history, and nothing was read."
	logNoteSvcFailed = "The LogHistoryService read failed (%s): its settings are null; the history was still read."
	logMinRead       = "minimumSeverity read from the station: %s"
	logMinDefault    = "minimumSeverity not read; the type default is info"
	logMinUnread     = "the minimumSeverity cell %q was not understood: null"
	logMsgNote       = "Message text is returned for this logger only; a message may hold addresses or names. A message is cut at %d characters."
	logMsgFailed     = "the messages read failed (%s)"
	logBadWindow     = "window must be a span such as 30m, 24h or 7d, got %s"
)
