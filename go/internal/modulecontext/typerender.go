package modulecontext

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// Bounds of the types section, in bytes, slot lines per type and bytes of a default literal.
const (
	maxTypeBytes = 4096
	maxTypeSlots = 12
	maxDefault   = 80
	leftOutBytes = 160 // kept free for the closing count
)

// renderTypes writes the section, most used first, within maxTypeBytes: the rows of the types the index lacks are
// placed before any slot block takes room, and the last line counts what did not fit.
func renderTypes(x *typeindex.Index, header string, uses map[string]*use) []string {
	names := make([]string, 0, len(uses))
	for n := range uses {
		names = append(names, n)
	}
	slices.SortFunc(names, func(a, b string) int { return cmp.Or(uses[b].n-uses[a].n, cmp.Compare(a, b)) })
	if len(names) == 0 {
		return []string{header, "the module names no framework type"}
	}
	size := len(header) + 1 + leftOutBytes
	fits := func(block []string) bool {
		n := size
		for _, l := range block {
			n += len(l) + 1
		}
		if n > maxTypeBytes {
			return false
		}
		size = n
		return true
	}
	blocks, left, missing := map[string][]string{}, 0, 0
	for _, n := range names {
		if uses[n].class != "" {
			continue
		}
		if row := []string{n + ": not found in the index"}; fits(row) {
			blocks[n] = row
		} else {
			left, missing = left+1, missing+1
		}
	}
	full := false // once a type does not fit, no less used one takes its place
	for _, n := range names {
		if uses[n].class == "" {
			continue
		}
		if block := typeBlock(x, n, uses[n]); !full && fits(block) {
			blocks[n] = block
		} else {
			full, left = true, left+1
		}
	}
	out := []string{header}
	for _, n := range names {
		out = append(out, blocks[n]...)
	}
	if left > 0 {
		count := fmt.Sprintf("left out: %d types", left)
		if missing > 0 {
			count += fmt.Sprintf(", %d of them not found in the index", missing)
		}
		out = append(out, count+" (type-index.sh slots --version "+x.Version+" <module:Type>)")
	}
	return out
}

// typeBlock is one type with its own slots first, then the inherited ones, up to maxTypeSlots lines.
func typeBlock(x *typeindex.Index, spec string, u *use) []string {
	head := fmt.Sprintf("%s (%d uses)", spec, u.n)
	if u.n == 1 {
		head = spec + " (1 use)"
	}
	slots := x.SlotsOf(u.class, "")
	_, _, lookup := x.Slot(u.class, "") // no slot has an empty name: Unknown means a class of the chain is missing
	if len(slots) == 0 {
		if lookup == typeindex.Unknown {
			return []string{head + ": slots not indexed"}
		}
		return []string{head + ": no slots"}
	}
	out := []string{head}
	more := 0
	for i, f := range families(slots) {
		if i < maxTypeSlots {
			out = append(out, "  "+slotLine(f, x.Flags))
		} else {
			more += f.slots()
		}
	}
	if more > 0 {
		out = append(out, fmt.Sprintf("  +%d more slots", more))
	}
	if lookup == typeindex.Unknown {
		out = append(out, "  some inherited slots are not indexed")
	}
	return out
}

// slotLine is one line of a family; flags marks them when the index records any.
func slotLine(f family, flags bool) string {
	s := f.slot
	line := f.names() + ": " + s.Kind
	if s.Type != "" {
		line += " " + s.Type
	}
	if d := strings.Join(strings.Fields(s.Default), " "); d != "" {
		if len(d) > maxDefault {
			d = clip(d, maxDefault) + "..."
		}
		line += " = " + d
	}
	if names := typeindex.FlagNames(s.Flags); len(names) > 0 {
		line += " [" + strings.Join(names, "|") + "]"
	} else if flags && s.Flags == "" {
		line += " [flags unknown]"
	}
	return line
}
