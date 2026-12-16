package n4report

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
)

// Only decode the fields needed for each projection. In particular, source_ord
// can contain more than a local path and is not a fallback for a null source.
type edge struct {
	SourcePath *string `json:"source_path"`
	SourceSlot *string `json:"source_slot"`
	TargetPath string  `json:"target_path"`
	TargetSlot *string `json:"target_slot"`
}

type wiring struct {
	Base  string `json:"base"`
	Scope string `json:"scope"`
	Edges []edge `json:"edges"`
}

func readLinks(file string, b snapshot) *wiring {
	var in struct {
		Ord   string
		Links []edge
	}
	if !load(file, &in) || in.Links == nil {
		return nil
	}
	base, err := bql.BaseSlot(in.Ord)
	if err != nil || b.byPath[base] == nil {
		return nil
	}
	prefix := strings.TrimSuffix(base, "/") + "/"
	for _, e := range in.Links {
		if _, err := bql.BaseSlot(e.TargetPath); err != nil || e.TargetPath != base && !strings.HasPrefix(e.TargetPath, prefix) {
			return nil
		}
		if e.SourcePath != nil {
			if _, err := bql.BaseSlot(*e.SourcePath); err != nil {
				return nil
			}
		}
		if e.SourceSlot != nil && !slotName.MatchString(*e.SourceSlot) || e.TargetSlot != nil && !slotName.MatchString(*e.TargetSlot) {
			return nil
		}
	}
	return &wiring{base, "station, time and depth unverified", in.Links}
}
