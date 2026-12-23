package box

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// The station's web service audits a Login (and the box log a SEVERE record) for every request that
// arrives without its session cookie, and every new connection is one more client port (#1536, live
// 4.15.6.20: five Basic requests with no cookie wrote five Login rows, with the cookie jar one). So
// the client keeps what a browser would: one cookie jar and keep-alive connections, per socket
// timeout (the timeout is a deadline of each read and write of the connection, set when it is dialled).
// Basic credentials still go with every request; the station ignores them while its session stands,
// and when it refuses the session (a 401, or it forgot the session) the next request logs in again
// (after a 401, once the pause of auth_pause.go ends).

// httpClient is the client for requests whose socket timeout is d. It is safe for concurrent use.
func (c *Client) httpClient(d time.Duration) *http.Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jar == nil {
		c.jar, _ = cookiejar.New(nil)
	}
	if hc := c.clients[d]; hc != nil {
		return hc
	}
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			conn, err := (&net.Dialer{Timeout: d}).DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			return &deadlineConn{conn, d}, nil
		},
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: c.insecureTLS},
		TLSNextProto:        map[string]func(string, *tls.Conn) http.RoundTripper{},
		DisableCompression:  true,
		MaxIdleConnsPerHost: 4,
		IdleConnTimeout:     15 * time.Second, // under the station's own idle timeout: no request meets a closed socket
	}
	hc := &http.Client{Transport: tr, Jar: c.jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	if c.clients == nil {
		c.clients = map[time.Duration]*http.Client{}
	}
	c.clients[d] = hc
	return hc
}

// forgetSession drops the session cookie and the idle connections: the station refused the login, so the
// next request starts a session of its own.
func (c *Client) forgetSession() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.jar = nil
	for d, hc := range c.clients {
		hc.Transport.(*http.Transport).CloseIdleConnections()
		delete(c.clients, d)
	}
}

// closeConnections closes the idle connections kept for the session.
func (c *Client) closeConnections() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, hc := range c.clients {
		hc.Transport.(*http.Transport).CloseIdleConnections()
	}
}
