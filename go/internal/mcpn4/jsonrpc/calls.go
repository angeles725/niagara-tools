package jsonrpc

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// callScope is the context of the tools/call that runs now.
type callScope struct {
	mu  sync.Mutex
	ctx context.Context
}

func (c *callScope) set(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ctx = ctx
}

// CallContext is the context of the call that runs now, done when the client cancels the call or
// the server is interrupted; nil outside a call of Serve.
func (s *Server) CallContext() context.Context {
	s.scope.mu.Lock()
	defer s.scope.mu.Unlock()
	return s.scope.ctx
}

// Pause waits seconds, or until the call that runs now is cancelled.
func (s *Server) Pause(seconds float64) {
	ctx := s.CallContext()
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Duration(seconds * float64(time.Second))):
	}
}

// request is a line that waits its turn: a message, or the parse error reply in bad.
type request struct {
	msg any
	bad []byte
}

// runningCall is the tools/call in progress. events yields its reply, then closes when the work
// it left behind (Background) has ended too.
type runningCall struct {
	id                  string
	events              chan []byte
	cancel              context.CancelFunc
	answered, cancelled bool
}

type serveLoop struct {
	s       *Server
	ctx     context.Context
	out     io.Writer
	queue   []request
	running *runningCall
}

func (l *serveLoop) write(reply []byte) error {
	_, err := l.out.Write(append(reply, '\n'))
	return err
}

// requestMethod is the method and encoded id of a message; isRequest is false without an id.
func requestMethod(msg any) (method, id string, isRequest bool) {
	m, ok := msg.(*pyjson.Object)
	if !ok {
		return "", "", false
	}
	method, _ = lookup(m, "method").(string)
	raw, has := m.Get("id")
	if has {
		id = string(encode(raw))
	}
	return method, id, has
}

// receive takes one input line: during a call a ping and a cancellation act at once, and every
// other request joins the queue.
func (l *serveLoop) receive(line []byte) error {
	msg, bad, ok := decode(line)
	if !ok {
		return nil
	}
	if l.running != nil && bad == nil {
		switch method, _, isRequest := requestMethod(msg); {
		case method == "ping" && isRequest:
			reply, _ := l.s.answer(msg)
			return l.write(reply)
		case method == "notifications/cancelled" && !isRequest:
			l.cancel(msg)
			return nil
		}
	}
	l.queue = append(l.queue, request{msg, bad})
	return nil
}

// cancel stops the call a notifications/cancelled names: the running one, unless its reply is
// already out, or a queued one, which then never runs. Neither gets a reply.
func (l *serveLoop) cancel(msg any) {
	m, _ := msg.(*pyjson.Object)
	params, _ := lookup(m, "params").(*pyjson.Object)
	if params == nil {
		return
	}
	raw, ok := params.Get("requestId")
	if !ok {
		return
	}
	id := string(encode(raw))
	if c := l.running; c.id == id {
		if !c.answered {
			c.cancelled = true
			c.cancel()
		}
		return
	}
	for i, q := range l.queue {
		if method, queued, _ := requestMethod(q.msg); method == "tools/call" && queued == id {
			l.queue = append(l.queue[:i], l.queue[i+1:]...)
			return
		}
	}
}

// start answers a queued request: a tools/call starts apart, anything else is answered here.
func (l *serveLoop) start(r request) error {
	if r.bad != nil {
		return l.write(r.bad)
	}
	method, id, isRequest := requestMethod(r.msg)
	if method != "tools/call" || !isRequest {
		if reply, ok := l.s.answer(r.msg); ok {
			return l.write(reply)
		}
		return nil
	}
	ctx, cancel := context.WithCancel(l.ctx)
	call := &runningCall{id: id, events: make(chan []byte), cancel: cancel}
	l.running = call
	l.s.scope.set(ctx)
	go func() {
		defer close(call.events)
		reply, _ := l.s.answer(r.msg)
		call.events <- reply
		l.s.Background.Wait() // the next request waits for a write that answered early (#925)
	}()
	return nil
}

// events is the running call's channel, nil (never ready) without one.
func (l *serveLoop) events() <-chan []byte {
	if l.running == nil {
		return nil
	}
	return l.running.events
}

// advance takes the running call's reply, or its end.
func (l *serveLoop) advance(reply []byte, more bool) error {
	c := l.running
	if !more {
		l.end()
		return nil
	}
	c.answered = true
	if c.cancelled {
		return nil
	}
	return l.write(reply)
}

func (l *serveLoop) end() {
	l.running.cancel()
	l.running = nil
	var none context.Context // CallContext is nil outside a call
	l.s.scope.set(none)
}

// finish waits for the call still in progress when the loop ends; its reply is not written.
func (l *serveLoop) finish() {
	if l.running == nil {
		return
	}
	for range l.running.events {
	}
	l.end()
}
