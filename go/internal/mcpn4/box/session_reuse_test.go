package box

// One connected session logs in once (#1536). The station's web service audits a Login for every
// request that arrives without its JSESSIONID cookie (live, 4.15.6.20: five Basic requests with no
// cookie wrote five Login rows, the same five with the cookie jar wrote one) and logs each new
// connection. The client keeps the cookie and its keep-alive connections, and logs in again only
// after the station refused the session.

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// loginStation is a station that issues a JSESSIONID to a request without a valid one (one "Login") and
// counts the connections it accepted. dropped invalidates every cookie it issued so far.
type loginStation struct {
	*httptest.Server
	mu       sync.Mutex
	logins   int
	conns    int
	valid    map[string]bool
	status   int // when not 0, the answer of the next request (then reset)
	requests []string
}

func newLoginStation(t *testing.T) *loginStation {
	st := &loginStation{valid: map[string]bool{}}
	st.Server = httptest.NewUnstartedServer(http.HandlerFunc(st.serve))
	st.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			st.mu.Lock()
			st.conns++
			st.mu.Unlock()
		}
	}
	st.Start()
	t.Cleanup(st.Close)
	return st
}

func (st *loginStation) serve(w http.ResponseWriter, r *http.Request) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.requests = append(st.requests, r.Method+" "+r.URL.Path)
	if st.status != 0 {
		w.WriteHeader(st.status)
		st.status = 0
		return
	}
	if ck, err := r.Cookie("JSESSIONID"); err != nil || !st.valid[ck.Value] {
		st.logins++
		id := "sess-" + strings.Repeat("x", st.logins)
		st.valid[id] = true
		http.SetCookie(w, &http.Cookie{Name: "JSESSIONID", Value: id, Path: "/"})
	}
	switch {
	case r.URL.Path == "/box/":
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"p": "box", "v": "2.3", "m": [{"r": 0, "t": "rt", "c": "ssession", "k": "make", "b": "sess-1"}]}`))
	case strings.HasPrefix(r.URL.Path, "/ord/"):
		w.Header().Set("Content-Type", "text/csv")
		w.Write([]byte("Name\nA\n"))
	default:
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("ok"))
	}
}

// burst is the station reads of one session: five GETs of every kind and a BOX frame.
func burst(t *testing.T, c *Client) {
	t.Helper()
	for i := 0; i < 2; i++ {
		if _, _, err := c.GetOrd("station:|slot:/|bql:select name", 0, 0); err != nil {
			t.Fatalf("GetOrd: %v", err)
		}
		if _, err := c.About(0, 0); err != nil {
			t.Fatalf("About: %v", err)
		}
	}
	if _, err := c.GetFile("/file/a.txt", 0, 0); err != nil {
		t.Fatalf("GetFile: %v", err)
	}
	if _, err := c.Call(Channel, "make", obj()); err != nil {
		t.Fatalf("Call: %v", err)
	}
}

func TestASessionLogsInOnceAndKeepsItsConnection(t *testing.T) {
	st := newLoginStation(t)
	c := newClient(t, st.URL, nil)
	burst(t, c)
	if len(st.requests) != 6 || st.logins != 1 || st.conns != 1 {
		t.Errorf("requests %v: %d logins, %d connections; want 6 requests, 1 login on 1 connection", st.requests, st.logins, st.conns)
	}
	c.Close()
}

func TestASessionThePlatformDroppedLogsInAgainOnce(t *testing.T) {
	st := newLoginStation(t)
	c := newClient(t, st.URL, nil)
	burst(t, c)
	st.mu.Lock()
	st.valid = map[string]bool{} // the station forgot its sessions (a restart)
	st.mu.Unlock()
	burst(t, c)
	if st.logins != 2 {
		t.Errorf("%d logins, want 2: one per session the station issued", st.logins)
	}
}

func TestARefusedLoginDropsTheCookieSoTheNextRequestStartsAgain(t *testing.T) {
	st := newLoginStation(t)
	c := newClient(t, st.URL, nil)
	if _, err := c.About(0, 0); err != nil {
		t.Fatal(err)
	}
	st.mu.Lock()
	st.status = 401
	st.mu.Unlock()
	if _, err := c.About(0, 0); err == nil {
		t.Fatal("a 401 answered without an error")
	}
	c.now = func() time.Time { return time.Now().Add(time.Hour) } // the pause after the 401 is over
	if _, err := c.About(0, 0); err != nil {
		t.Fatal(err)
	}
	if st.logins != 2 {
		t.Errorf("%d logins, want 2: the first, and one after the refusal", st.logins)
	}
}
