package readtools

// The defaults, caps and messages of n4_histories_audit, as data.

// Defaults of n4_histories_audit (the registry schema bounds each argument).
const (
	haDefaultStaleFactor  = 3.0
	haDefaultCovMaxAge    = "24h"
	haDefaultStaleMin     = "10m"
	haDefaultCapacityWarn = 0.9
	haDefaultMaxHistories = 500
	haDefaultTimeout      = 60
	// haMaxPoints caps the control points read for the no-history check.
	haMaxPoints = 20000
	// haWorkers is how many history reads run at once: enough to cut the audit of a large station
	// from minutes to under one, few enough not to load the station.
	haWorkers = 4
	// haListCap caps each finding list; counts holds the full numbers.
	haListCap = 100
)

// haExtFields and haPointFields name the columns of the two reads by position (a localized
// station translates headers, and every encodeToString column is headed alike).
var (
	haFlatPointFields = []string{"path", "status", "facets"}
	haExtFields       = []string{"path", "type", "enabled", "id", "capacity", "policy", "interval", "last", "pattern"}
	haPointFields     = []string{"path"}
)

// haLists are the finding lists of the reply, in order.
var haLists = []string{"no_history", "disabled", "stale", "near_capacity", "colliding_ids",
	"pending_rename", "unresolvable"}

// Messages of n4_histories_audit.
const (
	haBadBase      = "base must be a plain slot path such as station:|slot:/Drivers (default: the whole station), got %s"
	haBadSpan      = "%s must be a span such as 30m, 24h or 7d, got %s"
	haExtFailed    = "the history extensions could not be read (%s): %s"
	haPointsFailed = "the control points could not be read (%s): %s; no_history is not checked"
	haCutAbsence   = "the %s read stopped at %d rows (max_histories or the response cap): a point's missing " +
		"history cannot be asserted; narrow base or raise max_histories"
	haCutRows   = "the history extensions read stopped at %d rows: raise max_histories or narrow base to see the rest"
	haCountNote = "%d record count read(s) failed, those histories are not in near_capacity; first: %s"
	haNoAnswer  = "cells the station answered in no known form, per column; those extensions are left out of the " +
		"checks that need them"
	haListsCut = "lists capped at 100 items (counts holds the totals): %s"
)

// Messages of the pending_rename check (#1294).
const (
	haPendingTrigger = "next start of the extension"
	haPendingNote    = "the stored history id changes at the next start of the extension, when it is enabled, when " +
		"historyName is edited or on the Update History Id action, not at the rename of the point; until then " +
		"the history keeps recording under the stored id"
)

// The orphaned check (#1295): its messages.
const (
	haOrphanBase     = "the base is not the whole station: the ids held by extensions outside it cannot be subtracted"
	haOrphanCut      = "the history extensions read stopped at its cap: the ids they hold are not all known; raise max_histories"
	haOrphanNoName   = "the station's own name is not known: the localHistory page names histories without it"
	haOrphanFailed   = "the history names could not be read from the localHistory spy page: %s"
	haOrphanEmpty    = "the localHistory page listed no history although history extensions hold ids: it is not an answer"
	haOrphanCutNote  = "orphaned may be incomplete"
	haKindStatus     = "the newest record's status %q is not a BStatus: the record type cannot be told"
	haKindFailed     = "the newest record could not be read (%s): the record type cannot be told"
	haKindEmpty      = "the history holds no record to tell its record type from"
	haOrphanUnread   = "%d further histories no extension holds were not read (at most %d are): they are in neither orphaned nor service_histories"
	haMaxOrphanReads = 300
	haServiceNote    = "written by a service or module, not adopted by an extension: their newest record has no status, " +
		"so they are not a trend history an extension could write into"
	haOrphanNote = "orphaned means no history extension holds the id, not that nobody wants it: an orphaned history " +
		"still counts against the history limit, and a new enabled extension that resolves to its id adopts it " +
		"silently (it appends after the last record if the record type and interval match). source_path is null: " +
		"the localHistory page does not carry the recorded source. The page names histories without the station, " +
		"so imported histories (a Supervisor's copies of a JACE's) cannot be told apart and are not separated; " +
		"records is null only when neither the page nor a count read gave it"
)
