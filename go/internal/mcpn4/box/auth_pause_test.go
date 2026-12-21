package box

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// pausedClient is a client on a station that just answered one ORD read with a 401.
func pausedClient(t *testing.T, st *loginStation) (*Client, *time.Time) {
	t.Helper()
	c := newClient(t, st.URL, nil)
	at := time.Now()
	c.now = func() time.Time { return at }
	st.mu.Lock()
	st.status = 401
	st.mu.Unlock()
	var be *Error
	if _, _, err := c.GetOrd("x", 0, 0); !errors.As(err, &be) || !be.IsAuth() {
		t.Fatalf("GetOrd = %v, want an AuthError", err)
	}
	return c, &at
}

func (st *loginStation) sent() int {
	st.mu.Lock()
	defer st.mu.Unlock()
	return len(st.requests)
}

func TestNothingIsSentAfterA401UntilThePauseEnds(t *testing.T) {
	st := newLoginStation(t)
	c, at := pausedClient(t, st)
	hooks := 0
	c.OnAuthError = func(*Error) { hooks++ }

	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, errs[i] = c.GetOrd("x", 0, 0)
		}()
	}
	wg.Wait()
	_, aboutErr := c.About(0, 0)
	_, fileErr := c.GetFile("/file/a.txt", 0, 0)
	_, boxErr := c.Call(Channel, "make", obj())
	for _, err := range append(errs, aboutErr, fileErr, boxErr) {
		var be *Error
		if !errors.As(err, &be) || !be.IsAuth() {
			t.Fatalf("a request in the pause = %v, want an AuthError", err)
		}
	}
	if st.sent() != 1 || hooks != 0 {
		t.Errorf("%d requests reached the station and %d hook calls; want only the refused one and none", st.sent(), hooks)
	}

	*at = at.Add(29 * time.Second)
	if _, _, err := c.GetOrd("x", 0, 0); err == nil {
		t.Error("a request 29 s after the 401 was sent")
	}
	*at = at.Add(2 * time.Second)
	if _, _, err := c.GetOrd("x", 0, 0); err != nil || st.sent() != 2 {
		t.Errorf("after the pause: %v, %d requests; want it sent and answered", err, st.sent())
	}
	if n, _ := c.Rejections(); n != 1 {
		t.Errorf("rejections = %d, want 1", n)
	}
}

func TestThePauseLastsAsLongAsConfigured(t *testing.T) {
	st := newLoginStation(t)
	c, err := New(Config{BaseURL: st.URL, Username: "admin", Password: "secret", AllowHTTP: true, AuthPause: 90})
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	c.now = func() time.Time { return at }
	st.status = 401
	c.GetOrd("x", 0, 0)
	at = at.Add(89 * time.Second)
	if _, _, err := c.GetOrd("x", 0, 0); err == nil {
		t.Error("a request inside the configured pause was sent")
	}
	at = at.Add(2 * time.Second)
	if _, _, err := c.GetOrd("x", 0, 0); err != nil {
		t.Error(err)
	}
}

func TestA403DoesNotPause(t *testing.T) {
	st := newLoginStation(t)
	c := newClient(t, st.URL, nil)
	st.status = 403
	if _, _, err := c.GetOrd("x", 0, 0); err == nil {
		t.Fatal("a 403 answered without an error")
	}
	if _, _, err := c.GetOrd("x", 0, 0); err != nil || st.sent() != 2 {
		t.Errorf("after a 403: %v, %d requests; want the next one sent", err, st.sent())
	}
}
