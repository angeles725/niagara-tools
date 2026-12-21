package modulecontext

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

// family is one printed line of a type: a slot, or the slots that differ only in a trailing number.
type family struct {
	slot    typeindex.Slot
	name    string // the slot's name, or the family's stem
	numbers []int  // empty: not numbered
	at      int    // where its stem first appears
}

func (f family) slots() int { return max(1, len(f.numbers)) }

// names lists the family's slots, three or more consecutive numbers as first..last.
func (f family) names() string {
	if len(f.numbers) == 0 {
		return f.name
	}
	var out []string
	name := func(i int) string { return f.name + strconv.Itoa(f.numbers[i]) }
	for i, j := 0, 0; i < len(f.numbers); i = j + 1 {
		for j = i; j+1 < len(f.numbers) && f.numbers[j+1] == f.numbers[j]+1; j++ {
		}
		switch j - i {
		case 0:
			out = append(out, name(i))
		case 1:
			out = append(out, name(i), name(j))
		default:
			out = append(out, name(i)+".."+name(j))
		}
	}
	return strings.Join(out, ", ")
}

// families groups slots by stem, kind, type, default and flags, keeping the order in which the stems appear.
func families(slots []typeindex.Named) []family {
	type key struct {
		stem string
		slot typeindex.Slot
	}
	var out []family
	found, stems := map[key]int{}, map[string]int{}
	for i, s := range slots {
		stem := strings.TrimRight(s.Name, "0123456789")
		digits := s.Name[len(stem):]
		n, err := strconv.Atoi(digits)
		if stem == "" || err != nil || strconv.Itoa(n) != digits { // no number, or one a range cannot write back
			out = append(out, family{slot: s.Slot, name: s.Name, at: i})
			continue
		}
		if _, ok := stems[stem]; !ok {
			stems[stem] = i
		}
		k := key{stem, s.Slot}
		j, ok := found[k]
		if !ok {
			j, found[k] = len(out), len(out)
			out = append(out, family{slot: s.Slot, name: stem, at: stems[stem]})
		}
		out[j].numbers = append(out[j].numbers, n)
	}
	for _, f := range out {
		slices.Sort(f.numbers)
	}
	slices.SortStableFunc(out, func(a, b family) int {
		return cmp.Or(a.at-b.at, slices.Compare(a.numbers, b.numbers))
	})
	return out
}
