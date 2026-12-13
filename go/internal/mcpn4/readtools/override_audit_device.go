package readtools

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The BACnet device's own active level beside the station's (#1228). After a restart the station
// does not remember which level it wrote (lastWriteLevel is a field that restarts at 0,
// BBacnetProxyExt.java:1935, :961, :966), so a level it no longer drives, such as an override that
// expired while it was down, stays in the device: the station shows the point released while the
// device obeys the old command. The point's priorityArray facet shows the device's active level
// as "bac=N" (block 1467 §1467.4, read in the platform code). That printed form has not been seen
// on a station: the parser takes "bac=N" with N from 1 to 16 and nothing else, and anything
// else is a facet the tool did not read, never a guessed level.

const (
	oaDeviceFacet = "priorityArray"

	oaDeviceKeeps  = "if this expires while the station is down, the device keeps it"
	oaNoFacetsNote = "the station refused the facets column (%s): no device level was read, only the station's side is shown"
	oaDeviceNoRead = "the %s facet is %s: not read as a device level (expected bac=N, N from 1 to 16)"
)

// oaDeviceRe is the device level inside the facet's text.
var oaDeviceRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])bac=([0-9]{1,2})(?:[^0-9]|$)`)

// queryType reads the writables of typ with the facets column; a station that refuses the column
// (not an authentication failure) is asked again without it, once per audit, and a note says that
// no device level was read.
func (r *oaRun) queryType(scope, typ string) ([]string, []*pyjson.Object, bool, error) {
	query := bql.OverrideQuery(typ)
	if r.noFacets {
		query = bql.OverrideQueryNoFacets(typ)
	}
	columns, raw, cut, _, err := r.t.query(scope, query, r.max, oaTimeout)
	if err != nil && !r.noFacets {
		if _, fatal := r.t.sectionError(err); fatal == nil {
			again, rows, cut2, _, err2 := r.t.query(scope, bql.OverrideQueryNoFacets(typ), r.max, oaTimeout)
			if err2 == nil {
				r.noFacets = true
				r.notes = append(r.notes, fmt.Sprintf(oaNoFacetsNote, r.t.Ctx.Scrub(jsonrpc.ErrorText(err))))
				return again, rows, cut2, nil
			}
		}
	}
	return columns, raw, cut, err
}

// oaDevice is the device's level of one writable that carries the facet; level is 0 when the
// facet text is not a level (text says what it was).
type oaDevice struct {
	level int
	text  string
}

// readDevice is the device level in a facets text; nil when it has no priorityArray facet.
func readDevice(facets string) *oaDevice {
	v, found := parseFacets(facets).Get(oaDeviceFacet)
	if !found {
		return nil
	}
	text := pyjson.Str(v)
	if m := oaDeviceRe.FindStringSubmatch(text); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n >= 1 && n <= 16 {
			return &oaDevice{level: n, text: text}
		}
	}
	return &oaDevice{text: text}
}

// mismatch says whether the device holds a higher priority (a lower number) than the station
// commands now: the station's active level, or the fallback (none commanded). nil when either
// level is not known.
func (w oaWritable) mismatch() *bool {
	if w.dev == nil || w.dev.level == 0 || w.levelName == bql.LevelUnknown {
		return nil
	}
	stationLevel := 17 // the fallback: no input commands the point
	if w.level > 0 {
		stationLevel = w.level
	}
	m := w.dev.level < stationLevel
	return &m
}

// deviceKeys adds device_level, level_mismatch and, for a timed override, device_note to a reply
// entry; a writable with no priorityArray facet gets none.
func (w oaWritable) deviceKeys(entry *pyjson.Object) {
	if w.dev == nil {
		return
	}
	if w.dev.level == 0 {
		entry.Set("device_level", nil)
		entry.Set("level_mismatch", nil)
		entry.Set("device_note", fmt.Sprintf(oaDeviceNoRead, oaDeviceFacet, pyjson.StrRepr(w.dev.text)))
		return
	}
	entry.Set("device_level", w.dev.level)
	if m := w.mismatch(); m != nil {
		entry.Set("level_mismatch", *m)
	} else {
		entry.Set("level_mismatch", nil)
	}
	if w.expires != nil {
		entry.Set("device_note", oaDeviceKeeps)
	}
}

// deviceMismatches lists every writable read whose device holds a higher priority than the station
// commands, overridden or not: a point at its base level is no override, yet the device may still
// obey an old one. By path.
func (r *oaRun) deviceMismatches(over []oaWritable) []any {
	listed := map[string]bool{}
	for _, w := range over {
		listed[w.path] = true
	}
	var rows []oaWritable
	for _, w := range r.writes {
		if m := w.mismatch(); m != nil && *m {
			rows = append(rows, w)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].path < rows[j].path })
	out := make([]any, len(rows))
	for i, w := range rows {
		out[i] = obj("writable", "station:|"+w.path, "type", w.typ, "out", w.out, "station_level", w.levelName,
			"device_level", w.dev.level, "overridden", listed[w.path])
	}
	return out
}

// deviceCounts is the two counts of the audit's BACnet reading.
func (r *oaRun) deviceCounts() (read, mismatched int) {
	for _, w := range r.writes {
		if w.dev != nil && w.dev.level > 0 {
			read++
		}
		if m := w.mismatch(); m != nil && *m {
			mismatched++
		}
	}
	return read, mismatched
}
