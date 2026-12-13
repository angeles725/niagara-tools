package readtools

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// counters reads the network page of n: the counter rows and the device transaction table. A read that failed is
// the not_checked reason and a nil result.
func (r *pdRun) counters(n pdNetwork, notChecked *pyjson.Object, notes *[]any) (*pdCounters, error) {
	page, why, err := r.pdFetch(n, "")
	if err != nil || page == nil {
		notChecked.Set("counters", why)
		return nil, err
	}
	c := &pdCounters{counters: pyjson.NewObject()}
	for _, p := range pdPairs(page) {
		if lower := strings.ToLower(p[0]); containsAny(lower, pdCounterWords) {
			c.counters.Set(p[0], pdNumber(p[1]))
		}
	}
	for _, tb := range page.Tables {
		if !strings.Contains(strings.ToLower(tb.Title), "device transaction info") {
			continue
		}
		c.found = true
		for _, row := range tb.Rows {
			cells := pyjson.NewObject()
			for i := 1; i < len(row) && i < len(tb.Header); i++ {
				cells.Set(tb.Header[i], pdNumber(row[i]))
			}
			c.devices = append(c.devices, pdDevice{name: row[0], cells: cells})
		}
	}
	if r.first == nil {
		r.first = map[string]*pdCounters{}
	}
	r.first[n.path] = c
	return c, nil
}

func containsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// reply is the counters and devices of the reply; a counter row the page lacks is null, and a page with no counter
// rows (a disabled network) is null with a note, never 0.
func (c *pdCounters) reply(limit int, notes *[]any) (any, any) {
	if c == nil {
		return nil, nil
	}
	var counters, devices any
	if c.counters.Len() == 0 {
		*notes = append(*notes, "the network page prints no counters (a disabled network prints none): they are null, not 0")
	} else {
		counters = c.counters
	}
	if c.found {
		list := []any{}
		for _, d := range c.devices[:min(limit, len(c.devices))] {
			list = append(list, d.view(d.cells))
		}
		devices = list
		if len(c.devices) > limit {
			*notes = append(*notes, "devices cut to limit: "+pyjson.Str(len(c.devices)-limit)+" more")
		}
	}
	return counters, devices
}

// view is the device with its cells by header and the three counts the issue names, taken from the headers that
// say no response, CRC and LRC.
func (d pdDevice) view(cells *pyjson.Object) *pyjson.Object {
	out := obj("device", d.name)
	for _, k := range cells.Keys() {
		v, _ := cells.Get(k)
		switch lower := strings.ToLower(k); {
		case strings.Contains(lower, "no response"):
			out.Set("no_response", v)
		case lower == "crc":
			out.Set("crc", v)
		case lower == "lrc":
			out.Set("lrc", v)
		}
	}
	out.Set("cells", cells)
	return out
}

// second reads the network page again after the window and sets counters_delta and devices_delta on item.
func (r *pdRun) second(n pdNetwork, item *pyjson.Object) error {
	first := r.first[n.path]
	if n.bacnet() || first == nil {
		return nil
	}
	notChecked, _ := item.Get("not_checked")
	nc, _ := notChecked.(*pyjson.Object)
	again, err := r.counters(n, pyjson.NewObject(), &[]any{})
	if err != nil {
		return err
	}
	if again == nil {
		nc.Set("counters_delta", "the second read of the network page failed")
		return nil
	}
	delta := pyjson.NewObject()
	for _, k := range first.counters.Keys() {
		a, _ := first.counters.Get(k)
		b, _ := again.counters.Get(k)
		delta.Set(k, pdDiff(a, b))
	}
	item.Set("counters_delta", delta)
	devs := []any{}
	for _, d := range first.devices {
		for _, e := range again.devices {
			if e.name == d.name {
				diff := pyjson.NewObject()
				for _, k := range d.cells.Keys() {
					a, _ := d.cells.Get(k)
					b, _ := e.cells.Get(k)
					diff.Set(k, pdDiff(a, b))
				}
				devs = append(devs, d.view(diff))
			}
		}
	}
	item.Set("devices_delta", devs)
	return nil
}

// pdDiff is b - a for two printed numbers, null when either is not one.
func pdDiff(a, b any) any {
	x, okA := pdFloat(a)
	y, okB := pdFloat(b)
	if !okA || !okB {
		return nil
	}
	if d := y - x; d == float64(int(d)) {
		return int(d)
	} else {
		return roundTo(d, 6)
	}
}

func pdFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}
