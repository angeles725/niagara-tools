package box

import (
	"context"
	"errors"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// SSC is BoxClient.ssc: a callssc on the session component.
func (c *Client) SSC(key string, arg any) (any, error) {
	m := c.sscMsg(key, arg)
	return c.Call(m.Channel, m.Key, m.Body)
}

// sscMsg is the callssc message SSC sends.
func (c *Client) sscMsg(key string, arg any) Msg {
	return Msg{Channel, "callssc", obj("id", c.sid, "scid", SessionComponentID, "sck", key, "scarg", arg)}
}

// SSCMany is SSC of key once per arg, in one frame (CallMany): the replies in args order, a refused
// call as its Reply.Err.
func (c *Client) SSCMany(key string, args []any) ([]Reply, error) {
	msgs := make([]Msg, len(args))
	for i, a := range args {
		msgs[i] = c.sscMsg(key, a)
	}
	return c.CallMany(msgs)
}

// Poll is BoxClient.poll: the pollchgs events, [] for null; any other non-list is malformed.
func (c *Client) Poll() ([]any, error) {
	r, err := c.Call(Channel, "pollchgs", obj("id", c.sid))
	if err != nil {
		return nil, err
	}
	switch events := r.(type) {
	case nil:
		return []any{}, nil
	case []any:
		return events, nil
	}
	return nil, malformed("pollchgs answered "+jsonKind(r)+", not a list", Channel, "pollchgs")
}

// Open is BoxClient.open: make, makessc, loadRoot; the loadRoot reply. A failure after make
// closes the server session (best effort) unless it is an AuthError, which only drops the
// local sid: one more rejected login counts toward the 5-in-30-s lockout.
func (c *Client) Open() (any, error) {
	c.types = nil // a new session: the station may have restarted with another module set
	sid, err := c.Call(Channel, "make", obj())
	if err != nil {
		return nil, err
	}
	c.sid = sid
	_, err = c.Call(Channel, "makessc", obj("id", c.sid, "scid", SessionComponentID,
		"scts", "box:ComponentSpaceSessionHandler", "scarg", "station:"))
	var root any
	if err == nil {
		root, err = c.SSC("loadRoot", nil)
	}
	if err != nil {
		var e *Error
		if errors.As(err, &e) && e.IsAuth() {
			c.sid = nil
		} else {
			c.Close()
		}
		return nil, err
	}
	if h, _ := get(root, "h"); pyjson.Truthy(h) {
		c.handles.set("station:", h)
	}
	return root, nil
}

// Close is BoxClient.close: delete the server session, swallowing any failure. The del ignores
// Interrupt (closing is what an interrupt asks for) and is bounded instead by one whole-request
// deadline of the client timeout (--http-timeout, 20 s by default): a dead or dripping station
// cannot hang the shutdown.
func (c *Client) Close() {
	defer c.closeConnections()
	if !pyjson.Truthy(c.sid) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.timeout*float64(time.Second)))
	defer cancel()
	c.call(ctx, Channel, "del", obj("id", c.sid))
	c.sid = nil
}

// Sync is BoxClient.sync: exactly one op (a dict) per syncTo; anything else is a ValueError.
func (c *Client) Sync(op any) (any, error) {
	if _, ok := op.(*pyjson.Object); !ok {
		return nil, &pyjson.ValueError{Msg: "sync() takes exactly one op dict"}
	}
	return c.SSC("syncTo", obj("nm", "sync", "ver", 1.0, "ops", []any{op}))
}
