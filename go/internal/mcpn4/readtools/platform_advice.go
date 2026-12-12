package readtools

import (
	"fmt"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// The advisory warnings of the platform section (#1190), each quoting the guide and the value
// measured. None is raised for a thread count or a pool size: no source gives a threshold.

// heapWarnings are the heap warnings: the one at 90 % of the maximum, and the advisory at 75 %
// (both when the heap is over 90 %).
func heapWarnings(heap any) []string {
	h, ok := heap.(*pyjson.Object)
	if !ok {
		return nil
	}
	f, ok := lookup(h, "fraction").(float64)
	if !ok {
		return nil
	}
	var out []string
	if f >= platformHeapWarnFrac {
		out = append(out, fmt.Sprintf(heapWarning, percent(f), lookup(h, "used_kb"), lookup(h, "max_kb")))
	}
	if f >= adviceHeapFrac {
		out = append(out, fmt.Sprintf(heapAdvisory, percent(f), lookup(h, "used_kb"), lookup(h, "max_kb")))
	}
	return out
}

// freeMemoryWarnings is the warning of free system memory under 7 MB, only on a host known to be
// a controller: the guide's figure is for an embedded platform, and a Supervisor is not one.
func freeMemoryWarnings(memory any, hostClass string) []string {
	m, ok := memory.(*pyjson.Object)
	if !ok || hostClass != hostController {
		return nil
	}
	if free, ok := lookup(m, "free").(int); ok && free >= 0 && free < adviceFreeMemKB {
		return []string{fmt.Sprintf(freeMemWarning, free, adviceFreeMemKB)}
	}
	return nil
}
