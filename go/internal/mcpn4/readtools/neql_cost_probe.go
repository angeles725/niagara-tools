package readtools

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/tags"
)

// n4_neql_cost_probe (#1315): the cost of one NEQL select on a bounded subtree. A NEQL select is a
// linear scan of components, and each tag test falls through to the implied path: a miss walks every
// property and every inbound relation, a repeat miss with the implied-tag index on is one hash lookup
// (BNeqlComponentQueryHandler.java:38-50, GetTagExpression.java:63-71, ComponentRelations.java:121-168,
// EntityTagIndex.java:89; 4.14.0.162, the same in 4.15.6.20). The cost depends on the dictionaries, the
// index settings and the relations that point at a component, so it is measured: the select runs
// repeat times and each run is timed on this side of the connection. Read-only: one select count(*)
// over baja:Component to size the subtree, the NEQL select itself, and one load of the
// TagDictionaryService for its settings. A subtree above the cap is refused, never cut.

const (
	probeMaxComponents = 10000
	probeMaxRepeat     = 5
	probeDefaultRepeat = 3
	probeCountQuery    = "select count(*) from baja:Component"
	probeTimingNote    = "timing is taken on the tool's side and includes the BOX round trip to the station (the GET of the ORD), so it is an upper bound of the query's own cost"
	probeLoadNote      = "each run scans every component of the subtree on the station's own threads: a run on a controller can load the engine; the subtree is capped at %d components and the runs at %d"
	probeOverCap       = "%s holds %d components, above the cap of %d: pick a smaller subtree (the query was not run)"
	probeNoCount       = "the components below %s could not be counted (the count answered no whole number): the query was not run"
	probeNoService     = "the TagDictionaryService could not be read (%v): its index settings are not known"
	probeNoSettings    = "the TagDictionaryService holds no slot with a plain value; the index settings are not slots of this service on this station, or are not returned"
	probeSettingsNote  = "the plain-valued slots of Services/TagDictionaryService as the station returned them (the dictionaries below it are not listed): compare them before and after a change to Indexed Tags; the slot names were not read on a station"
)

// NeqlCostProbe is n4_neql_cost_probe.
func (t *Tools) NeqlCostProbe(args *pyjson.Object) (*pyjson.Object, error) {
	ord, q, _, err := neqlOrd(args) // the query is checked as n4_neql_query checks it: no '|', so it cannot write or chain
	if err != nil {
		return nil, err
	}
	base, repeat, timeout := strArg(args, "base_ord", RootOrd), intArg(args, "repeat", probeDefaultRepeat), intArg(args, "timeout_s", 60)
	if repeat < 1 || repeat > probeMaxRepeat {
		return nil, toolError("repeat must be 1 to %d, got %d", probeMaxRepeat, repeat)
	}
	components, err := t.probeComponents(base, timeout)
	if err != nil {
		return nil, err
	}
	if components > probeMaxComponents {
		return nil, toolError(probeOverCap, base, components, probeMaxComponents)
	}
	runs, matches, capped, err := t.probeRuns(ord, q, repeat, timeout)
	if err != nil {
		return nil, err
	}
	out := obj("base_ord", base, "neql", q, "repeat", repeat, "components", components, "elapsed_ms", runs,
		"mean_ms", nil, "ms_per_1000", nil, "matches", matches, "matches_capped", capped)
	mean := 0.0
	for _, ms := range runs {
		mean += float64(ms.(int)) / float64(len(runs))
	}
	out.Set("mean_ms", round3(mean))
	if components > 0 {
		out.Set("ms_per_1000", round3(mean/float64(components)*1000))
	} else {
		out.Set("ms_per_1000_note", "the subtree holds no component: no figure per 1000")
	}
	settings, note, err := t.probeSettings()
	if err != nil {
		return nil, err
	}
	out.Set("index_settings", settings)
	out.Set("index_settings_note", note)
	out.Set("max_components", probeMaxComponents)
	out.Set("max_repeat", probeMaxRepeat)
	out.Set("timing_note", probeTimingNote)
	out.Set("load_note", fmt.Sprintf(probeLoadNote, probeMaxComponents, probeMaxRepeat))
	t.recordRead("n4_neql_cost_probe", "base_ord", args, matches)
	return out, nil
}

// probeComponents is the number of components below base (one select count(*)).
func (t *Tools) probeComponents(base string, timeout int) (int, error) {
	_, rows, _, _, err := t.query(base, probeCountQuery, 1, timeout)
	if err != nil {
		return 0, err
	}
	if len(rows) == 1 && len(rows[0].Keys()) == 1 {
		cell, _ := rows[0].Get(rows[0].Keys()[0])
		if n, err := strconv.Atoi(strings.TrimSpace(pyjson.Str(cell))); err == nil && n >= 0 {
			return n, nil
		}
	}
	return 0, toolError(probeNoCount, base)
}

// probeRuns runs the select repeat times and returns the milliseconds of each, the rows of the last
// answer and whether that answer was cut at the row or byte cap.
func (t *Tools) probeRuns(ord, q string, repeat, timeout int) ([]any, int, bool, error) {
	runs, matches, capped := []any{}, 0, false
	for i := 0; i < repeat; i++ {
		start := t.Ctx.Clock()
		text, cut, err := t.Ctx.Session.Client.(Client).GetOrd(ord, float64(timeout), bql.MaxResponseBytes)
		runs = append(runs, int(math.RoundToEven((t.Ctx.Clock()-start)*1000)))
		var be *box.Error
		if errors.As(err, &be) && strings.HasPrefix(be.Msg, "HTTP 400") {
			return nil, 0, false, toolError("the station rejected the NEQL query %s (HTTP 400): check its syntax", pyjson.StrRepr(q))
		}
		if err != nil {
			return nil, 0, false, err
		}
		if cut {
			text = bql.CompleteRecords(text)
		}
		_, rows, over, err := bql.ParseCSV(text, NeqlMaxRows, []int{})
		if err != nil {
			return nil, 0, false, err
		}
		matches, capped = len(rows), cut || over
	}
	return runs, matches, capped, nil
}

// probeSettings is the plain-valued slots of the TagDictionaryService as {name: text}, or null with a note.
func (t *Tools) probeSettings() (any, string, error) {
	nodes, _, err := t.timedLoad(tags.ServiceOrd, 1)
	if err != nil {
		section, fatal := t.sectionError(err)
		if fatal != nil {
			return nil, "", fatal
		}
		return nil, fmt.Sprintf(probeNoService, lookup(section, "error")), nil
	}
	settings := pyjson.NewObject()
	kids := box.Children(nodes, "")
	for _, name := range kids.Keys() {
		node := box.Node(kids, name)
		if _, plain := node.Get("v"); plain {
			settings.Set(name, pointText(node))
		}
	}
	if len(settings.Keys()) == 0 {
		return nil, probeNoSettings, nil
	}
	return settings, probeSettingsNote, nil
}
