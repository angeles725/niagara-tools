package box

import "time"

// The station locks an account after 5 failed logins in 30 s, and every request sent with a rejected
// password is one. So after a 401 the client sends nothing until the pause ends: each later request
// is refused here, whichever goroutine makes it, and only those already in flight still arrive.
// A 403 is not a failed login of this kind (one denied history), so it does not pause.

// DefaultAuthPause is the pause, in seconds, when Config.AuthPause is not set.
const DefaultAuthPause = 30.0

const notSentAfterRejection = " (not sent: the station had already rejected this login)"

// authPause is guarded by Client.mu.
type authPause struct {
	until      time.Time
	rejections int
}

// reject records a 401 answer and starts the pause.
func (c *Client) reject() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.paused.rejections++
	c.paused.until = c.now().Add(c.authPause)
}

// pauseRefusal is the AuthError of a request that may not be sent, nil outside the pause. It does not
// call OnAuthError: nothing reached the station, so nothing lengthens the pause.
func (c *Client) pauseRefusal() *Error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.now().Before(c.paused.until) {
		return nil
	}
	return &Error{Kind: KindAuth, Msg: AuthMessage(401) + notSentAfterRejection}
}

// Rejections is how many 401 answers this client got and the AuthError that names them, nil when
// none: a tool that keeps a failed read as a note compares it before and after, and fails its call.
func (c *Client) Rejections() (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.paused.rejections == 0 {
		return 0, nil
	}
	return c.paused.rejections, &Error{Kind: KindAuth, Msg: AuthMessage(401)}
}
