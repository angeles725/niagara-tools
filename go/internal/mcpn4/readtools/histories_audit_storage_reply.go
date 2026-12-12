package readtools

import (
	"fmt"
	"math"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The reply side of the storage head-room (histories_audit_storage.go): the host model read
// (one slot load of the SystemService, not counted in requests) and the storage object.

// Messages of the storage head-room, as data.
const (
	haBadMinInterval = "min_interval must be a span such as 30s, 5m, 1h or 1d, got %s"
	haStorageBasis   = "computed from each history's configured capacity by the formula, not measured: the real size " +
		"of the history files and the free flash are not read"
	haStorageFormula = "numeric records only: bytes per history = 1664 + ceil(capacity / 340) x 4096"
	haStorageSource  = "niagara-research block 1463 section 1463.3 (documentation, not checked against a station); " +
		"a numeric record-count capacity only: capacity 0:0 and byte capacities (2:<bytes>) and boolean, enum and " +
		"string histories are left out"
	haStorageScope     = "the estimate covers the history extensions below base, enabled ones, one per history id"
	haToleranceNone    = "the station sent no changeTolerance column: the numeric COV histories with tolerance 0 are not checked"
	haToleranceRefused = "the station refused the changeTolerance column (the extension select failed with it and was rerun " +
		"without it, counted in requests): the numeric COV histories with tolerance 0 are not checked"
	haRequestsNote   = "requests does not count the SystemService load that reads the host model"
	haToleranceUnset = "%d numeric COV extension(s) answered no readable changeTolerance: they are not in cov_zero_tolerance"
	haIntervalUnset  = "%d extension(s) answered no readable collection interval: they are not in fast_interval"
	haHostNoModel    = "the SystemService model slot was not read: the host cannot be compared with the vendor limit"
	haHostFailed     = "the SystemService could not be read (%s): the host cannot be compared with the vendor limit"
	haStorageCut     = "histories is capped at 100 items (estimated_histories holds the total)"
	haVendorNote     = "the vendor's recommended limit for a JACE-9000 (10 000 histories of 8 640 records, about 1.0 GiB " +
		"of its eMMC), not a licence or a hardware limit; free flash and write endurance are not read"
)

// storageHost reads the host model when something was estimated; a failed read is a note.
func (r *haRun) storageHost() error {
	s := &r.storage
	if len(s.estimated) == 0 {
		return nil
	}
	nodes, _, err := r.t.timedLoad(systemServiceOrd, 1)
	if err != nil {
		section, fatal := r.t.sectionError(err)
		if fatal != nil {
			return fatal
		}
		s.hostNote = fmt.Sprintf(haHostFailed, lookup(section, "error"))
		return nil
	}
	if model, ok := box.ChildValue(box.Children(nodes, ""), "model", nil).(string); ok && strings.TrimSpace(model) != "" {
		s.hostModel = strings.TrimSpace(model)
		return nil
	}
	s.hostNote = haHostNoModel
	return nil
}

// vendorLimit is the total against the vendor's JACE-9000 limit; nil on another or an unread host.
func (s *haStorage) vendorLimit() any {
	model, _ := s.hostModel.(string)
	if !strings.Contains(strings.ToLower(model), "jace") || !strings.Contains(model, "9000") {
		return nil
	}
	limit := storageEstimate(haJaceCapacity) * haJaceHistories
	return obj("model", model, "recommended_histories", haJaceHistories, "recommended_capacity", haJaceCapacity,
		"recommended_bytes", int(limit), "estimated_histories", len(s.estimated), "estimated_bytes", int(s.bytes),
		"fraction_of_recommended_bytes", math.Round(float64(s.bytes)/float64(limit)*10000)/10000, "note", haVendorNote)
}

// storageReply sets the reply's storage object.
func (r *haRun) storageReply(out *pyjson.Object) {
	s := &r.storage
	items, notes := s.estimated, []any{haStorageScope, haRequestsNote}
	if len(items) > haListCap {
		items = items[:haListCap]
		notes = append(notes, haStorageCut)
	}
	st := obj("basis", haStorageBasis, "formula", haStorageFormula, "formula_source", haStorageSource,
		"estimated_histories", len(s.estimated), "estimated_bytes", int(s.bytes), "not_estimated", s.notEstimated,
		"not_numeric", s.notNumeric, "histories", list(items), "host_model", s.hostModel, "vendor_limit", s.vendorLimit())
	if s.hostNote != "" {
		st.Set("host_note", s.hostNote)
	}
	st.Set("cov_zero_tolerance", nil)
	if s.toleranceRead {
		st.Set("cov_zero_tolerance", list(haCapped(s.zeroTolerance)))
	} else if s.toleranceRefused {
		st.Set("cov_zero_tolerance_note", haToleranceRefused)
	} else {
		st.Set("cov_zero_tolerance_note", haToleranceNone)
	}
	st.Set("min_interval", nilIfEmpty(s.minText))
	st.Set("fast_interval", list(haCapped(s.fast)))
	counts := obj("cov_zero_tolerance", len(s.zeroTolerance), "fast_interval", len(s.fast),
		"tolerance_not_answered", s.toleranceUnread, "interval_not_answered", s.intervalUnread,
		"disabled_left_out", s.disabledLeftOut)
	st.Set("counts", counts)
	if s.toleranceUnread > 0 {
		notes = append(notes, fmt.Sprintf(haToleranceUnset, s.toleranceUnread))
	}
	if s.intervalUnread > 0 {
		notes = append(notes, fmt.Sprintf(haIntervalUnset, s.intervalUnread))
	}
	st.Set("notes", notes)
	out.Set("storage", st)
}

// haCapped is items cut to haListCap (the counts hold the totals).
func haCapped(items []*pyjson.Object) []*pyjson.Object {
	if len(items) > haListCap {
		return items[:haListCap]
	}
	if items == nil {
		return []*pyjson.Object{}
	}
	return items
}
