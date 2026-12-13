package readtools

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The storage head-room of n4_histories_audit (#1191): what the configured numeric histories
// would take of the flash by the vendor formula (computed from the capacity, never measured),
// the numeric COV histories with tolerance 0 (every change is a record) and, when min_interval
// is passed, the interval histories faster than it. Source: niagara-research block 1474 §1474.2
// row 9, §1474.4 row 11; block 1463 §1463.3 (formula and JACE-9000 limit); defaults in
// BNumericCovHistoryExt.java:99 (4.14.0.162).

// The formula: bytes per numeric history = 1664 + ceil(capacity / 340) x 4096.
const (
	haStorageHeader  = 1664
	haStorageRecords = 340
	haStorageBlock   = 4096
	// the toleranceColumn is the position of changeTolerance in HistoriesAuditExtQuery
	haToleranceColumn = 9
	// the status and faultCause columns of the clock findings (#1285) follow it
	haStatusColumn, haFaultColumn = 10, 11
)

// The JACE-9000 recommended limit: 10 000 histories of 8 640 records each (block 1463 §1463.3).
const (
	haJaceHistories = 10000
	haJaceCapacity  = 8640
)

// haIntervalRe is a min_interval: seconds, minutes, hours or days.
var haIntervalRe = regexp.MustCompile(`^([0-9]{1,5})([smhd])$`)

var haIntervalUnits = map[string]time.Duration{"s": time.Second, "m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}

// haStorage is the storage findings of one audit.
type haStorage struct {
	minText          string // min_interval as passed, "" when not
	minInterval      time.Duration
	toleranceRead    bool // the station sent the changeTolerance column
	toleranceRefused bool // the station refused the select with it: the base select was used
	bytes            int64
	estimated        []*pyjson.Object
	notEstimated     int
	notNumeric       int
	disabledLeftOut  int
	zeroTolerance    []*pyjson.Object
	toleranceUnread  int
	fast             []*pyjson.Object
	intervalUnread   int
	hostModel        any
	hostNote         string
}

// storageEstimate is the bytes the formula gives for a history of capacity records.
func storageEstimate(capacity int64) int64 {
	return haStorageHeader + (capacity+haStorageRecords-1)/haStorageRecords*haStorageBlock
}

// storageArgs reads min_interval.
func (r *haRun) storageArgs(args *pyjson.Object) error {
	text := strArg(args, "min_interval", "")
	if text == "" {
		return nil
	}
	m := haIntervalRe.FindStringSubmatch(text)
	if m == nil {
		return toolError(haBadMinInterval, pyjson.StrRepr(text))
	}
	n, _ := strconv.Atoi(m[1])
	if n == 0 {
		return toolError(haBadMinInterval, pyjson.StrRepr(text))
	}
	r.storage.minText, r.storage.minInterval = text, time.Duration(n)*haIntervalUnits[m[2]]
	return nil
}

// readTolerances keeps the changeTolerance cell of each extension row, when the station sent it.
func (r *haRun) readTolerances(columns []string, rows []*pyjson.Object, exts []histExt) {
	if r.storage.toleranceRead = len(columns) > haToleranceColumn; !r.storage.toleranceRead {
		return
	}
	for i := range exts {
		exts[i].tolerance = strings.TrimSpace(cellText(rows[i], columns[haToleranceColumn]))
	}
}

// storageCheck fills the storage findings from the extension rows: enabled ones only, a history
// id recorded by several extensions counted once.
func (r *haRun) storageCheck(exts []histExt) {
	s, seen := &r.storage, map[string]bool{}
	for _, e := range exts {
		if e.enabled == false {
			s.disabledLeftOut++
			continue
		}
		numeric := strings.Contains(e.typ, "Numeric")
		key := e.id
		if key == "" {
			key = e.path
		}
		if !seen[key] {
			seen[key] = true
			s.estimate(e, numeric)
		}
		if numeric && strings.Contains(e.typ, "NumericCovHistoryExt") {
			s.tolerance(e)
		}
		s.interval(e)
	}
	sort.SliceStable(s.estimated, func(i, j int) bool {
		return lookup(s.estimated[i], "estimated_bytes").(int) > lookup(s.estimated[j], "estimated_bytes").(int)
	})
}

// estimate adds e to the estimate, or counts why it is left out.
func (s *haStorage) estimate(e histExt, numeric bool) {
	capacity, ok := bql.ParseCapacity(e.capacity)
	switch {
	case !numeric:
		s.notNumeric++
	case !ok || capacity.RestrictBy != bql.CapacityRecords || capacity.Max <= 0:
		s.notEstimated++
	default:
		b := storageEstimate(capacity.Max)
		s.bytes += b
		s.estimated = append(s.estimated, obj("history_id", nilIfEmpty(e.id), "ext", e.path, "capacity", int(capacity.Max),
			"estimated_bytes", int(b)))
	}
}

// tolerance lists a numeric COV extension whose changeTolerance is 0 (every change is a record).
func (s *haStorage) tolerance(e histExt) {
	if !s.toleranceRead {
		return
	}
	v, err := strconv.ParseFloat(e.tolerance, 64)
	switch {
	case err != nil || math.IsNaN(v):
		s.toleranceUnread++
	case v == 0:
		s.zeroTolerance = append(s.zeroTolerance, obj("history_id", nilIfEmpty(e.id), "ext", e.path, "change_tolerance", v))
	}
}

// interval lists an interval extension faster than min_interval (nothing without min_interval).
func (s *haStorage) interval(e histExt) {
	if s.minInterval == 0 {
		return
	}
	irregular, every, ok := bql.ParseCollectionInterval(e.interval)
	switch {
	case !ok:
		s.intervalUnread++
	case !irregular && every < s.minInterval:
		s.fast = append(s.fast, obj("history_id", nilIfEmpty(e.id), "ext", e.path, "interval", spanText(every)))
	}
}
