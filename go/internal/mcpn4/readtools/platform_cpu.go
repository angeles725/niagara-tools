package readtools

import (
	"fmt"
	"math"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// cpuSamplingArgs are cpu_samples and cpu_interval_s, refused when out of range or when the
// span from the first reading to the last is over cpuSpanMax (nothing is read then).
func cpuSamplingArgs(args *pyjson.Object) (int, float64, error) {
	n, gap := intArg(args, "cpu_samples", cpuSamplesDefault), floatArg(args, "cpu_interval_s", cpuGapDefault)
	switch {
	case n < 0 || n > cpuSamplesMax:
		return 0, 0, toolError(cpuSamplesRange, cpuSamplesMax, n)
	case gap < cpuGapMin || gap > cpuGapMax:
		return 0, 0, toolError(cpuGapRange, cpuGapMin, cpuGapMax, gap)
	case float64(n-1)*gap > cpuSpanMax:
		return 0, 0, toolError(cpuSpanRefused, n, gap, float64(n-1)*gap, cpuSpanMax)
	}
	return n, gap, nil
}

// platformCPU sets cpu_sampling (the readings of currentCpuUsage, the average when two or more
// were measured, null with a note otherwise) and returns the CPU warning: an average of 75 % or
// more. The first reading is the system section's own; each other is one more load of the
// SystemService, a gap apart. A reading of -1 is not measured and is left out of the average.
func (t *Tools) platformCPU(a platformArgs, system *pyjson.Object, out *pyjson.Object) ([]string, error) {
	if a.cpuSamples == 0 {
		setItem(out, "cpu_sampling", nil, cpuSamplingOff)
		return nil, nil
	}
	if text, failed := lookup(system, "error").(string); failed {
		setItem(out, "cpu_sampling", nil, fmt.Sprintf(cpuSystemFailed, text))
		return nil, nil
	}
	readings := []any{measured(lookup(system, cpuSlots[0]))}
	var loadNote string
	for i := 1; i < a.cpuSamples; i++ {
		t.sleep(a.cpuGap)
		nodes, _, err := t.timedLoad(systemServiceOrd, 1)
		if err != nil {
			failed, fatal := t.sectionError(err)
			if fatal != nil {
				return nil, fatal
			}
			loadNote = fmt.Sprintf(cpuLoadFailed, lookup(failed, "error"))
			readings = append(readings, nil)
			continue
		}
		one := pyjson.NewObject()
		if err := systemSlotsFrom(nodes, one, cpuSlots[:1]); err != nil {
			readings = append(readings, nil)
			continue
		}
		readings = append(readings, measured(lookup(one, cpuSlots[0])))
	}
	item := obj("samples", readings, "requested", a.cpuSamples, "interval_s", a.cpuGap, "average", nil,
		"threshold", adviceCPUPercent, "unit", "percent", "source", cpuSource)
	var sum float64
	count := 0
	for _, r := range readings {
		if n, ok := r.(int); ok {
			sum, count = sum+float64(n), count+1
		}
	}
	var warnings []string
	switch {
	case a.cpuSamples == 1:
		item.Set("note", cpuOneReading)
	case count < 2:
		item.Set("note", cpuFewMeasured)
	default:
		avg := math.Round(sum/float64(count)*10) / 10
		item.Set("average", avg)
		if avg >= adviceCPUPercent {
			warnings = append(warnings, fmt.Sprintf(cpuWarning, fmt.Sprintf("%.1f%%", avg), count, a.cpuGap))
		}
	}
	if loadNote != "" {
		item.Set("load_note", loadNote)
	}
	out.Set("cpu_sampling", item)
	return warnings, nil
}

// measured is a CPU usage reading as a whole number, nil when it is not one (-1: not measured).
func measured(v any) any {
	if n, ok := v.(int); ok && n >= 0 {
		return n
	}
	return nil
}
