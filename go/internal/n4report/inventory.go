package n4report

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
)

// The saved v1 file, not the tool's receipt. Keep the raw slot values and
// handles on the input side only. Missing metadata must not default to false.
type snapshot struct {
	Format, Station, Base string
	Depth                 int
	Taken                 time.Time `json:"taken_at"`
	Truncated, Contracts  *bool
	Slots                 json.RawMessage
	Components            []component
	chosen                []string
	byPath                map[string]*component
}

type component struct {
	Path, Type string
	Handle     *string
	Slots      map[string]*string
}

var (
	slotName = regexp.MustCompile(`^[a-zA-Z0-9_$]+$`)
	typeSpec = regexp.MustCompile(`^[a-zA-Z0-9_$]+:[a-zA-Z0-9_$]+$`)
)

func (s *snapshot) load(file string) bool {
	if !load(file, s) || s.Format != "mcp-n4.inventory-snapshot/v1" || !slotName.MatchString(s.Station) ||
		s.Depth < 1 || s.Depth > 12 || s.Taken.IsZero() || s.Truncated == nil || s.Contracts == nil ||
		len(s.Components) == 0 || len(s.Components) > 200000 || json.Unmarshal(s.Slots, &s.chosen) != nil {
		return false
	}
	// Go can parse offsets such as -24:00 that cannot appear in a JSON report.
	if _, err := s.Taken.MarshalJSON(); err != nil {
		return false
	}
	base, err := bql.BaseSlot(s.Base)
	if err != nil || !strings.HasPrefix(s.Base, bql.StationSlot) {
		return false
	}
	s.Base = base
	slices.Sort(s.chosen)
	s.chosen = slices.Compact(s.chosen)
	s.byPath = make(map[string]*component, len(s.Components))
	prefix := strings.TrimSuffix(base, "/") + "/"
	for i := range s.Components {
		c := &s.Components[i]
		p, err := bql.BaseSlot(c.Path)
		if err != nil || !strings.HasPrefix(c.Path, "slot:") || s.byPath[p] != nil ||
			!typeSpec.MatchString(c.Type) || c.Handle == nil || !c.validSlots(s.chosen) {
			return false
		}
		// The exporter visits parents first and always includes the root.
		if p != base && (!strings.HasPrefix(p, prefix) || s.byPath[path.Dir(p)] == nil ||
			strings.Count(p[len(prefix):], "/") >= s.Depth) {
			return false
		}
		c.Path = p
		s.byPath[p] = c
	}
	return true
}

func (c component) validSlots(chosen []string) bool {
	if c.Slots == nil || chosen != nil && len(c.Slots) != len(chosen) {
		return false
	}
	for name := range c.Slots {
		if !slotName.MatchString(name) {
			return false
		}
	}
	for _, name := range chosen {
		if _, ok := c.Slots[name]; !ok {
			return false
		}
	}
	return true
}

func (s snapshot) comparable(b snapshot) bool {
	return s.Station == b.Station && s.Base == b.Base && s.Depth == b.Depth && !s.Taken.After(b.Taken) &&
		*s.Contracts == *b.Contracts && (s.chosen == nil) == (b.chosen == nil) && slices.Equal(s.chosen, b.chosen)
}

// Comparison omits raw handles and slot values. A truncated input makes added and removed nil.
type Comparison struct {
	Station         string    `json:"station"`
	Base            string    `json:"base"`
	Depth           int       `json:"depth"`
	Contracts       bool      `json:"contracts"`
	ExplicitSlots   bool      `json:"explicit_slots"`
	Before          time.Time `json:"before"`
	After           time.Time `json:"after"`
	BeforeTruncated bool      `json:"before_truncated"`
	AfterTruncated  bool      `json:"after_truncated"`
	Inventory       []item    `json:"inventory"`
	Changes         changes   `json:"changes"`
}

type item struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type changes struct {
	Added         []string    `json:"added"`
	Removed       []string    `json:"removed"`
	TypeChanged   []string    `json:"type_changed"`
	HandleChanged []string    `json:"handle_changed"`
	SlotsChanged  []slotDelta `json:"slots_changed"`
}

type slotDelta struct {
	Path  string   `json:"path"`
	Slots []string `json:"slots"`
}

// Compare lists the current inventory and changes on comparable paths.
func (p *Inventories) Compare() Comparison {
	a, b := p.before, p.after
	r := Comparison{
		Station: b.Station, Base: b.Base, Depth: b.Depth, Contracts: *b.Contracts, ExplicitSlots: b.chosen != nil,
		Before: a.Taken, After: b.Taken, BeforeTruncated: *a.Truncated, AfterTruncated: *b.Truncated,
		Inventory: make([]item, len(b.Components)),
		Changes:   changes{TypeChanged: []string{}, HandleChanged: []string{}, SlotsChanged: []slotDelta{}},
	}
	d := &r.Changes
	complete := !r.BeforeTruncated && !r.AfterTruncated
	if complete {
		d.Added, d.Removed = []string{}, []string{}
		for _, c := range a.Components {
			if b.byPath[c.Path] == nil {
				d.Removed = append(d.Removed, c.Path)
			}
		}
	}
	for i, c := range b.Components {
		r.Inventory[i] = item{c.Path, c.Type}
		old := a.byPath[c.Path]
		switch {
		case old == nil:
			if complete {
				d.Added = append(d.Added, c.Path)
			}
		case old.Type != c.Type:
			d.TypeChanged = append(d.TypeChanged, c.Path)
		default:
			if *old.Handle != *c.Handle {
				d.HandleChanged = append(d.HandleChanged, c.Path)
			}
			if names := changedSlots(old.Slots, c.Slots); len(names) > 0 {
				d.SlotsChanged = append(d.SlotsChanged, slotDelta{c.Path, names})
			}
		}
	}
	return r
}

// As in n4_inventory_diff, absence and null both mean no recorded value.
func changedSlots(a, b map[string]*string) []string {
	var names []string
	for k, old := range a {
		if v := b[k]; old != nil && (v == nil || *old != *v) {
			names = append(names, k)
		}
	}
	for k, v := range b {
		if a[k] == nil && v != nil {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	return names
}
