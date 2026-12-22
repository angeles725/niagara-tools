package box

import (
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// PendingEvents returns the events load_tree set aside (a copy); at most MaxPendingEvents.
func (c *Client) PendingEvents() []any { return append([]any{}, c.pending...) }

// DrainPendingEvents returns the pending events and clears them.
func (c *Client) DrainPendingEvents() []any {
	out := c.pending
	if out == nil {
		out = []any{}
	}
	c.pending = nil
	return out
}

// DroppedEvents counts events discarded because the pending list was full.
func (c *Client) DroppedEvents() int { return c.dropped }

// LoadsOutstanding counts loadSlots requests sent minus load ops seen.
func (c *Client) LoadsOutstanding() int { return c.loadsOutstanding }

func (c *Client) keep(event any) {
	c.pending = append(c.pending, event)
	for len(c.pending) > MaxPendingEvents {
		c.pending = c.pending[1:]
		c.dropped++
	}
}

// keepRest keeps event minus its consumed ops (all of it when ops is nil).
func (c *Client) keepRest(event any, ops []any) {
	evs, _ := get(event, "evs")
	evsObj, isObj := evs.(*pyjson.Object)
	if ops == nil || !isObj {
		c.keep(event)
	} else if len(ops) > 0 {
		c.keep(with(event.(*pyjson.Object), "evs", with(evsObj, "ops", ops)))
	}
}

func isLoadOp(op any) bool {
	nm, _ := get(op, "nm")
	return nm == "l"
}

func (c *Client) settle(op any) {
	if isLoadOp(op) {
		c.loadsOutstanding = max(0, c.loadsOutstanding-1)
	}
}

// split is BoxClient._split: the first l op whose handle matches (any when handle is nil) and
// whether a load op of another handle was seen. Every other event and op is kept pending.
func (c *Client) split(events []any, handle any) (*pyjson.Object, bool) {
	var found *pyjson.Object
	sawOther := false
	for _, event := range events {
		evs, _ := get(event, "evs")
		raw, _ := get(evs, "ops")
		ops, ok := raw.([]any)
		if !ok {
			c.keepRest(event, nil)
			continue
		}
		rest := []any{}
		for _, op := range ops {
			b, _ := get(op, "b")
			_, bIsObj := b.(*pyjson.Object)
			h, _ := get(op, "h")
			loadWithBody := isLoadOp(op) && bIsObj
			if found == nil && loadWithBody && (handle == nil || PyEqual(h, handle)) {
				found = op.(*pyjson.Object)
			} else {
				if handle != nil && loadWithBody && !PyEqual(h, handle) {
					sawOther = true
				}
				rest = append(rest, op)
			}
			c.settle(op)
		}
		c.keepRest(event, rest)
	}
	return found, sawOther
}
