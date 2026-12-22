package jsonrpc

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// Serve is Server.serve: one reply line per answered input line, flushed at once, until EOF.
// Lines end at "\n" only, as Python's stdin splits them on POSIX; a last line without one is
// still handled. A read or write error ends the loop and is returned. However the loop ends, the
// station session is closed.
//
// A tools/call runs apart from the loop, one at a time, and lines are read while it does: a ping
// is answered at once and notifications/cancelled stops the call it names (calls.go). Every other
// request waits its turn, so replies keep the order of their requests except those pings.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	return s.ServeContext(context.Background(), in, out)
}

// ServeContext is Serve that also ends when ctx is done (Ctrl-C or SIGTERM: serve's
// KeyboardInterrupt): it returns nil at once, even while a read blocks, and writes no reply for a
// request the interrupt cut short. The station session is still closed.
func (s *Server) ServeContext(ctx context.Context, in io.Reader, out io.Writer) error {
	if s.Ctx != nil {
		defer s.Ctx.Close()
	}
	defer s.Background.Wait() // before the session closes: a running write still holds it
	done := make(chan struct{})
	defer close(done)
	l := &serveLoop{s: s, ctx: ctx, out: out}
	defer l.finish() // first: the call in progress uses the session too
	lines := readLines(in, done)
	var end error
	for {
		for l.running == nil && len(l.queue) > 0 && ctx.Err() == nil {
			next := l.queue[0]
			l.queue = l.queue[1:]
			if err := l.start(next); err != nil {
				return err
			}
		}
		if ctx.Err() != nil {
			return nil
		}
		if l.running == nil && end != nil {
			if errors.Is(end, io.EOF) {
				return nil
			}
			return end
		}
		select {
		case <-ctx.Done():
			return nil
		case next := <-lines:
			if ctx.Err() != nil { // both were ready: the interrupt wins
				return nil
			}
			if next.err != nil {
				end, lines = next.err, nil
			}
			if err := l.receive(next.line); err != nil {
				return err
			}
		case reply, more := <-l.events():
			if ctx.Err() != nil {
				return nil
			}
			if err := l.advance(reply, more); err != nil {
				return err
			}
		}
	}
}

type inputLine struct {
	line []byte
	err  error
}

// readLines sends every line of in, the last one with the read's error, until done.
func readLines(in io.Reader, done <-chan struct{}) <-chan inputLine {
	lines := make(chan inputLine)
	go func() {
		r := bufio.NewReader(in)
		for {
			line, err := readLine(r)
			select {
			case lines <- inputLine{line, err}:
			case <-done:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	return lines
}

// MaxLineBytes is the longest request line that is parsed, its "\n" not counted. The argument
// lists the tools cap hold 100 items at most, and the largest recorded request is under 10 KB.
const MaxLineBytes = 4 << 20

// readLine is r.ReadBytes('\n') that keeps no more than one buffer past MaxLineBytes: the rest
// of a longer line is read and dropped.
func readLine(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		part, err := r.ReadSlice('\n')
		if len(line) <= MaxLineBytes+1 {
			line = append(line, part...)
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return line, err
		}
	}
}

// decode is one input line as a message. An unreadable line has its parse error reply in bad; a
// blank one is not ok.
func decode(line []byte) (msg any, bad []byte, ok bool) {
	if len(bytes.TrimSuffix(line, []byte("\n"))) > MaxLineBytes { // its id is not read either
		return nil, encode(errorReply(nil, InvalidRequest,
			fmt.Sprintf("request line longer than %d bytes: it was not run", MaxLineBytes))), true
	}
	line = Strip(line)
	if len(line) == 0 {
		return nil, nil, false
	}
	err := errTooDeep
	if !NestsDeeper(line, MaxNesting) { // checked first: the decoder recurses per level
		msg, err = pyjson.Unmarshal(line)
	}
	if err != nil {
		return nil, encode(errorReply(nil, ParseError, "parse error")), true
	}
	return msg, nil, true
}

// answer is the reply line of a decoded message, false for a notification.
func (s *Server) answer(msg any) ([]byte, bool) {
	reply := s.Dispatch(msg)
	if reply == nil {
		return nil, false
	}
	return encode(reply), true
}

// HandleLine is Server.handle_line: the reply line (without "\n") and true, or false for a
// blank line or a notification.
func (s *Server) HandleLine(line []byte) ([]byte, bool) {
	msg, bad, ok := decode(line)
	switch {
	case !ok:
		return nil, false
	case bad != nil:
		return bad, true
	}
	return s.answer(msg)
}
