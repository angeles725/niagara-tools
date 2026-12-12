package readtools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// n4_histories_audit orphaned (#1295): the histories of the station's local history database that no
// extension holds. One spy read (the localHistory page, as n4_station_health platform reads it) gives the
// history names, from the page's links (every stored history) and its table (record counts, only for the
// histories opened since boot); the ids the extensions hold (already read) are subtracted; each listed
// orphan then costs a last-record read, and a count read when the table has no row for it. The finding
// is "orphaned", not "unused": the history may still be wanted.

// cfgSuffixRe is the suffix of the old data an interval change leaves behind, <name>_cfg<n> (live 4.15.6.20:
// the extension keeps the base id; enabling, disabling and capacity edits do not split a history).
var cfgSuffixRe = regexp.MustCompile(`^(.+)_cfg\d+$`)

// haOrphans is the result of the orphan check: why it was not made, or what it saw.
type haOrphans struct {
	notChecked string // why the list is unknown; "" when it was read
	cut        bool   // the page read stopped at a cap
}

// orphanScopeReason is why the orphan check cannot be made, or "": it needs every extension of the
// station (the ids they hold are subtracted) and the station's own name (the page names histories without it).
func (r *haRun) orphanScopeReason() string {
	switch {
	case r.scope != bql.StationSlot+"/":
		return haOrphanBase
	case r.extCut:
		return haOrphanCut
	case r.t.Ctx.Session.StationName == "":
		return haOrphanNoName
	}
	return ""
}

// orphanCheck fills orphaned; only an authentication error fails the call.
func (r *haRun) orphanCheck(exts []histExt) error {
	if r.orphans.notChecked = r.orphanScopeReason(); r.orphans.notChecked != "" {
		return nil
	}
	r.requests++
	page, note, err := r.t.platformPage(platformHistoryPage, r.timeout)
	if err != nil {
		return err
	}
	if page == nil {
		r.orphans.notChecked = fmt.Sprintf(haOrphanFailed, note)
		return nil
	}
	names, records := localHistories(page)
	held := map[string]bool{}
	for _, e := range exts {
		if e.id != "" {
			held[e.id] = true
		}
	}
	if len(names) == 0 && len(held) > 0 {
		r.orphans.notChecked = haOrphanEmpty
		return nil
	}
	if cut := pageRowsCut(page); cut != "" {
		r.orphans.cut = true
		r.notes = append(r.notes, fmt.Sprintf(platformPageCut, platformHistoryPage, cut, haOrphanCutNote))
	}
	r.classifyHistories(names, records, held)
	return nil
}

// localHistories are the history names of the localHistory page: its links first (one per stored history),
// then any table row without a link, and the record count of each name the table has a row for.
func localHistories(page *spy.Page) ([]string, map[string]int64) {
	var names []string
	seen := map[string]bool{}
	add := func(n string) {
		if n = strings.TrimSpace(n); n != "" && !seen[n] {
			seen[n], names = true, append(names, n)
		}
	}
	for _, l := range page.Links {
		if n, ok := strings.CutPrefix(l.Path, platformHistoryPage+"/"); ok && !strings.Contains(n, "/") {
			add(n)
		}
	}
	records := map[string]int64{}
	for _, tb := range page.Tables {
		name, rec := indexOf(tb.Header, historyNameColumn), indexOf(tb.Header, historyRecordsColumn)
		if name < 0 || rec < 0 {
			continue
		}
		for _, row := range tb.Rows {
			if len(row) != len(tb.Header) {
				continue
			}
			add(row[name])
			if n, err := strconv.ParseInt(strings.TrimSpace(row[rec]), 10, 64); err == nil && n >= 0 {
				records[strings.TrimSpace(row[name])] = n
			}
		}
	}
	return names, records
}

// indexOf is the position of s in list, -1 when absent.
func indexOf(list []string, s string) int {
	for i, v := range list {
		if v == s {
			return i
		}
	}
	return -1
}

// classifyHistories sorts the histories no extension holds into orphaned and service_histories. An id that is a held id plus _cfg<n> carries
// config_split_of: on 4.15.6.20 an interval change leaves the old data under that name.
func (r *haRun) classifyHistories(names []string, records map[string]int64, held map[string]bool) {
	station := r.t.Ctx.Session.StationName
	for _, name := range names {
		id := "/" + station + "/" + name
		if held[id] {
			continue
		}
		item := obj("id", id, "records", nil, "last_record", nil, "source_path", nil)
		if n, ok := records[name]; ok {
			item.Set("records", int(n))
		}
		if m := cfgSuffixRe.FindStringSubmatch(name); m != nil && held["/"+station+"/"+m[1]] {
			item.Set("config_split_of", "/"+station+"/"+m[1])
		}
		r.lists["orphaned"] = append(r.lists["orphaned"], item)
	}
	candidates := r.lists["orphaned"]
	r.lists["orphaned"] = nil
	if len(candidates) > haMaxOrphanReads {
		r.orphans.cut = true
		r.notes = append(r.notes, fmt.Sprintf(haOrphanUnread, len(candidates)-haMaxOrphanReads, haMaxOrphanReads))
		candidates = candidates[:haMaxOrphanReads]
	}
	for i, kind := range r.readOrphans(candidates) {
		if kind == kindService {
			r.lists["service_histories"] = append(r.lists["service_histories"],
				obj("id", lookup(candidates[i], "id"), "records", lookup(candidates[i], "records")))
		} else {
			r.lists["orphaned"] = append(r.lists["orphaned"], candidates[i])
		}
	}
}

// orphanLists adds the orphan list to the reply's list names when it was read.
func (r *haRun) orphanLists(names []string) []string {
	if r.orphans.notChecked != "" {
		return names
	}
	return append(names[:len(names):len(names)], "orphaned", "service_histories")
}

// orphanReply adds what the orphan check says besides its list: the note, or why it was not made.
func (r *haRun) orphanReply(out, counts *pyjson.Object) {
	if r.orphans.notChecked != "" {
		out.Set("orphaned", nil)
		out.Set("service_histories", nil)
		counts.Set("orphaned", nil)
		counts.Set("service_histories", nil)
		out.Set("not_checked", obj("orphaned", r.orphans.notChecked))
		return
	}
	if len(r.lists["orphaned"]) > 0 {
		out.Set("orphaned_note", haOrphanNote)
	}
	if len(r.lists["service_histories"]) > 0 {
		out.Set("service_histories_note", haServiceNote)
	}
}
