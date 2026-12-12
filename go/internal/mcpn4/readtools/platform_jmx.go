package readtools

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// The threads and pools items of the platform section (#1190), read from the JMX Info page the
// heap maximum already comes from: no request of their own. UtilSpy.JmxInfo writes the
// "JMX Thread Info" table (peak, current and total started thread counts, as properties) and a
// table per memory pool titled "<pool> (KB)" with a row "current" (init, used, committed, max).

// platformJmxItems sets threads and pools, each null with a *_note when the page was not read or
// holds no such section. jmx is nil, with note saying why, when the page did not answer.
func platformJmxItems(out *pyjson.Object, jmx *spy.Page, note string) {
	if jmx == nil {
		setItem(out, "threads", nil, note)
		setItem(out, "pools", nil, note)
		return
	}
	threads, why := jmxThreads(jmx.Tables)
	setItem(out, "threads", threads, why)
	pools, why := jmxPools(jmx.Tables)
	setItem(out, "pools", pools, why)
	if pools != nil {
		out.Set("pools_unit", "KB")
		out.Set("pools_note", jmxPoolsNote)
	}
	out.Set("jmx_source", "spy:/"+platformJmxPage)
}

// jmxThreads is {current, peak, total_started} from the "JMX Thread Info" table; a count the
// table does not give as a number is null, and the item is null only without the table.
func jmxThreads(tables []spy.Table) (any, string) {
	for _, tb := range tables {
		if tb.Title != jmxThreadTitle {
			continue
		}
		props := map[string]string{}
		for _, row := range tb.Rows {
			if len(row) == 2 {
				props[row[0]] = row[1]
			}
		}
		return obj("current", wholeCount(props[jmxThreadCurrent]), "peak", wholeCount(props[jmxThreadPeak]),
			"total_started", wholeCount(props[jmxThreadStarted])), ""
	}
	return nil, fmt.Sprintf(jmxNoThreads, jmxThreadTitle)
}

// jmxPools are the non-heap pools in page order: {name, used, committed, max} in KB, from the
// "current" row. A maximum of 0 is the JVM's undefined (-1, printed 0 after the division), null.
func jmxPools(tables []spy.Table) (any, string) {
	var pools []any
	for _, tb := range tables {
		name, ok := strings.CutSuffix(tb.Title, jmxTitleSuffix)
		if !ok {
			continue
		}
		if _, heap := heapPool(tb.Title); heap {
			continue
		}
		used, committed, max := slices.Index(tb.Header, "used"), slices.Index(tb.Header, "committed"), slices.Index(tb.Header, jmxMaxColumn)
		for _, row := range tb.Rows {
			if len(row) == len(tb.Header) && row[0] == "current" && min(used, committed, max) >= 0 {
				limit := wholeCount(row[max])
				if limit == int64(0) {
					limit = nil
				}
				pools = append(pools, obj("name", name, "used", wholeCount(row[used]), "committed", wholeCount(row[committed]), "max", limit))
				break
			}
		}
	}
	if len(pools) == 0 {
		return nil, jmxNoPools
	}
	return pools, ""
}

// wholeCount is a page cell as a whole number, nil when it is not one.
func wholeCount(text string) any {
	n, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || n < 0 {
		return nil
	}
	return n
}
