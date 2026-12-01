package boxstation

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ProductVersion is what GET /obix/about/ reports unless SetVersion changes it.
const ProductVersion = "4.14.0.162"

// Start serves the station on 127.0.0.1 until the test ends; URL is set.
func (st *Station) Start(t testing.TB) *Station {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(st.serve)}
	go func() { _ = srv.Serve(ln) }()
	st.URL = "http://" + ln.Addr().String()
	t.Cleanup(func() { _ = srv.Close() })
	return st
}

// StartTLS serves the station over https on 127.0.0.1 with a self-signed certificate (the server
// under test trusts it with --insecure-tls NAME) until the test ends; URL is set.
func (st *Station) StartTLS(t testing.TB) *Station {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(st.serve))
	srv.StartTLS()
	st.URL = srv.URL
	t.Cleanup(srv.Close)
	return st
}

// authorized is whether the request logs in as the station's user or as an added account
// (AddAccount). The station must be locked.
func (st *Station) authorized(r *http.Request) bool {
	header := r.Header.Get("Authorization")
	if header == "Basic "+base64.StdEncoding.EncodeToString([]byte(st.User+":"+st.Password)) {
		return true
	}
	for name, password := range st.accounts {
		if header == "Basic "+base64.StdEncoding.EncodeToString([]byte(name+":"+password)) {
			return true
		}
	}
	return false
}

// isAuthorized is authorized for a caller that does not hold the lock.
func (st *Station) isAuthorized(r *http.Request) (ok bool) {
	st.Do(func(*Station) { ok = st.authorized(r) })
	return ok
}

// login is whether the request is authorized, and counts it as an attempt of the user it names.
func (st *Station) login(r *http.Request) (ok bool) {
	st.Do(func(*Station) {
		ok = st.authorized(r)
		if raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(r.Header.Get("Authorization"), "Basic ")); err == nil {
			user, _, _ := strings.Cut(string(raw), ":")
			if st.attempts == nil {
				st.attempts = map[string]int{}
			}
			st.attempts[user]++
		}
	})
	return ok
}

func (st *Station) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		st.serveGet(w, r)
		return
	}
	raw, err := io.ReadAll(r.Body)
	st.Do(func(*Station) { st.requests++ })
	if !st.login(r) {
		w.Header().Set("WWW-Authenticate", `Basic realm="station"`)
		w.Header().Set("Content-Length", "0")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var frame map[string]any
	if err == nil {
		err = json.Unmarshal(raw, &frame)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var hook func(map[string]any) (int, []byte)
	st.Do(func(*Station) { hook = st.hook })
	if hook != nil { // called unlocked: a hook may block or take the lock itself
		if status, body := hook(frame); status != 0 {
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
			w.WriteHeader(status)
			_, _ = w.Write(body)
			return
		}
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	out, err := json.Marshal(st.handleFrame(frame))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", fmt.Sprint(len(out)))
	_, _ = w.Write(out)
}

// serveGet answers GET /obix/about/ in the shape of a live 4.14 answer; any other path, or a
// station without a version, is 404.
func (st *Station) serveGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml")
	var version string
	st.Do(func(*Station) { version = st.version })
	switch {
	case !st.isAuthorized(r):
		w.WriteHeader(http.StatusUnauthorized)
	case strings.TrimRight(r.URL.Path, "/") != "/obix/about" || version == "":
		w.WriteHeader(http.StatusNotFound)
	default:
		fmt.Fprintf(w, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<obj is=\"obix:About\" href=\"/obix/about/\">\n"+
			"  <str name=\"obixVersion\" val=\"1.1\"/>\n  <str name=\"serverName\" val=\"fake-host\"/>\n"+
			"  <str name=\"vendorName\" val=\"Tridium\"/>\n  <str val=\"%s\" name=\"productVersion\"/>\n</obj>\n",
			version)
	}
}
