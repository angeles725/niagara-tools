package readtools

import (
	"fmt"
	"math"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The Spyder heap guard head-room of the platform section (#1317). A Spyder program load, a learn and
// the engineering-mode command each stop with "Cannot perform action. Heap space has reached the
// configured Limit." when the guard fails: BSpyderConfigurationService forces a collection, then compares
// (long)(freeMemory / totalMemory * 100) with (long) freeHeapToMaintain and refuses unless the first is
// above the second (honeywellXL10NextGen services/BSpyderConfigurationService.java:50, :98-125, 4.14.0.162;
// the arithmetic is [INFER]). It measures the committed heap, not the maximum. The tool reads the slot and
// the sysInfo heap the section already read, and never invokes the check, which forces a collection.
// 4.15.6.20 carries no Spyder module: not verified there.

const (
	spyderOrd       = "station:|slot:/Services/SpyderConfiguration"
	spyderLimitSlot = "freeHeapToMaintain"
	spyderEstimate  = "estimate: the station checks after a forced collection, this read does not"
	spyderSource    = "slot:/Services/SpyderConfiguration freeHeapToMaintain, spy:/" + platformSysInfoPage
	spyderAbsent    = "Services/SpyderConfiguration was not returned by the station (%v): when it is absent, the first Spyder action " +
		"creates it with the default limit 30, so nothing is set to read before then (read from 4.14.0.162; not verified on 4.15, " +
		"whose install carries no Spyder module)"
	spyderNoHeap    = "the committed heap was not read, so the free share is unknown: %s"
	spyderRange     = "Services/SpyderConfiguration freeHeapToMaintain is %d, outside 0 to 100 (its facets): returned as read"
	spyderWouldFail = "Spyder: a program load, a learn or the engineering-mode command would be refused: the free share of the " +
		"committed heap is %.2f %%, not above the limit %d %% (%s)"
)

// platformSpyder is the spyder_heap_guard item {free_to_maintain_pct, free_pct_now, would_refuse_estimate}
// from one slot load of Services/SpyderConfiguration and the heap item (nil with heapNote saying why);
// null with a note when the service was not returned.
func (t *Tools) platformSpyder(heap any, heapNote string) (any, string, []string, error) {
	nodes, _, err := t.timedLoad(spyderOrd, 1)
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, "", nil, fatal
		}
		return nil, fmt.Sprintf(spyderAbsent, lookup(section, "error")), nil, nil
	}
	limit, limitNote := t.newServiceView(nodes).number(spyderLimitSlot)
	item := obj("free_to_maintain_pct", limit, "free_pct_now", nil, "would_refuse_estimate", nil)
	var warnings []string
	if limitNote != "" {
		item.Set("limit_note", limitNote)
	}
	if n, ok := limit.(int64); ok && (n < 0 || n > 100) {
		warnings = append(warnings, fmt.Sprintf(spyderRange, n))
	}
	free, total, ok := heapFree(heap)
	if !ok {
		item.Set("heap_note", fmt.Sprintf(spyderNoHeap, heapNote))
	} else {
		now := float64(free) * 100 / float64(total)
		item.Set("free_pct_now", math.Round(now*100)/100)
		if n, known := limit.(int64); known {
			refuse := free*100/total <= n // the truncated free share is not above the limit
			item.Set("would_refuse_estimate", refuse)
			if refuse {
				warnings = append(warnings, fmt.Sprintf(spyderWouldFail, now, n, spyderEstimate))
			}
		}
	}
	item.Set("note", spyderEstimate)
	item.Set("source", spyderSource)
	return item, "", warnings, nil
}

// heapFree is the free and committed KB of the heap item (nil: not read).
func heapFree(heap any) (free, total int64, ok bool) {
	item, isItem := heap.(*pyjson.Object)
	if !isItem {
		return 0, 0, false
	}
	used, okU := lookup(item, "used_kb").(int64)
	committed, okC := lookup(item, "committed_kb").(int64)
	if !okU || !okC || committed <= 0 || used > committed {
		return 0, 0, false
	}
	return committed - used, committed, true
}
