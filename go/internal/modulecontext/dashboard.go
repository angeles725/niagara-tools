package modulecontext

import (
	"slices"
	"strings"
)

// need is one piece of evidence: the first line of source that starts with (heading) or holds anchor, and for a
// line anchor span lines from there (0 or 1: the line alone).
type need struct {
	id, source, anchor string
	span               int
}

var needs = map[string]need{
	"facade":               {"facade", dash, "## rt — the facade (no logic)", 0},
	"facade-contract":      {"facade-contract", dash, "## Facade contract & commissioning links", 0},
	"ux":                   {"ux", dash, "## ux — servlet + SPA", 0},
	"servlet-registration": {"servlet-registration", dash, "self-registers by `getServletName()`", 0},
	"spa-resources":        {"spa-resources", quick, "-ux/src/rc/`", 0},
	"dependencies":         {"dependencies", dash, "**MinimalDash dependency example**", 4},
	"px-rules":             {"px-rules", dash, "**Px rules when PX is the recipe", 0},
	"checks":               {"checks", quick, "## Rules that FAIL", 0},
}

type constraint struct{ id, text, source, anchor string }

// constraints are authoritative: kept whole whatever the budget, with their line when the source resolves.
var constraints = []constraint{
	{"read-only", "Read-only plan: nothing is written, built, deployed or run on a station, and no approval is implied.", readme, "Default the comparison to a read-only plan"},
	{"no-inference", "Never infer real point addresses, writable commands, histories, licenses, credentials or deployment approval.", readme, "Never infer real point addresses"},
	{"facade-no-logic", "Keep control logic out of the facade.", dash, "## rt — the facade (no logic)"},
	{"reuse-first", "Reuse existing components, respect explicit overrides and ask only about material unknowns.", readme, "Reuse existing components"},
}

// Route returns the supported intent a request names, or "" (English or Spanish, no model).
func Route(text string) string {
	for _, w := range words(text) {
		if w == "dashboard" || w == "dashboards" || w == "tablero" || w == "tableros" {
			return "dashboard"
		}
	}
	return ""
}

// phrases are the controls a request may state in words: "PX only", "solo PX", "use the existing facade",
// "usa la fachada existente". A negation is not understood; the flags stay the unambiguous form.
var phrases = []struct {
	pair [2]string
	c    Control
}{
	{[2]string{"px", "only"}, PXOnly}, {[2]string{"only", "px"}, PXOnly}, {[2]string{"solo", "px"}, PXOnly},
	{[2]string{"px", "solo"}, PXOnly}, {[2]string{"solamente", "px"}, PXOnly}, {[2]string{"unicamente", "px"}, PXOnly},
	{[2]string{"existing", "facade"}, ExistingFacade}, {[2]string{"fachada", "existente"}, ExistingFacade},
}

// Controls returns the controls a request states in words, in phrase order.
func Controls(text string) []Control {
	var cs []Control
	w := words(text)
	for _, p := range phrases {
		for i := 0; i+1 < len(w); i++ {
			if w[i] == p.pair[0] && w[i+1] == p.pair[1] && !slices.Contains(cs, p.c) {
				cs = append(cs, p.c)
			}
		}
	}
	return cs
}

// words lowercases text, folds Spanish accents and splits it into ASCII letter runs.
func words(text string) []string {
	return strings.FieldsFunc(fold(text), func(r rune) bool { return r < 'a' || r > 'z' })
}

func fold(text string) string {
	return strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n").Replace(strings.ToLower(text))
}

// plan is the evidence the dashboard intent needs and what the controls exclude, in priority order.
func plan(cs []Control) (ids []string, ex []Exclusion) {
	switch {
	case slices.Contains(cs, PXOnly):
		for _, id := range []string{"facade", "ux", "servlet-registration", "spa-resources", "dependencies"} {
			ex = append(ex, Exclusion{id, "px-only: a PX view needs no facade, servlet, SPA or extra profile"})
		}
		return []string{"px-rules", "checks"}, ex
	case slices.Contains(cs, ExistingFacade):
		ex = append(ex, Exclusion{"facade", "existing-facade: reuse it; no second facade"})
		return []string{"facade-contract", "ux", "servlet-registration", "spa-resources", "dependencies", "checks"}, ex
	}
	return []string{"facade", "ux", "servlet-registration", "spa-resources", "dependencies", "checks"}, nil
}
