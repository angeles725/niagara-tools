package readtools

import "fmt"

// slot_differs_from_coprocessor: with parseAllMetrics on, the dump holds the values the coprocessor
// runs (maxmaster, maxinfoframes, macaddress). A NAK to SET_MAX_MASTER is logged once and never
// retried, so the slot can differ from the running value. Equal values report nothing; a dump value
// that is absent is not_measured.

// compareWithCoprocessor sets slot_differs_from_coprocessor on tok from the dump values (first).
func (p *mstpPort) compareWithCoprocessor(tok interface{ Set(string, any) }, dump map[string]float64) {
	pairs := []struct {
		slot, key string
		value     *int
	}{{"maxMaster", "maxmaster", p.maxMaster}, {"maxInfoFrames", "maxinfoframes", p.maxInfoFrames}, {"mstpAddress", "macaddress", p.addr}}
	out := []any{}
	for _, c := range pairs {
		got, measured := dump[c.key]
		switch {
		case !measured:
			out = append(out, obj("slot", c.slot, "slot_value", intOrNil(c.value), "coprocessor_value", nil, "result", classNotMeas))
		case c.value != nil && float64(*c.value) != got:
			out = append(out, obj("slot", c.slot, "slot_value", *c.value, "coprocessor_value", got, "result", "differs",
				"text", fmt.Sprintf("the %s slot is %d and the coprocessor reports %v: a refused Max Master is logged once and never retried", c.slot, *c.value, got)))
			p.differs = append(p.differs, out[len(out)-1])
		}
	}
	tok.Set("slot_differs_from_coprocessor", out)
}

func intOrNil(n *int) any {
	if n == nil {
		return nil
	}
	return *n
}
