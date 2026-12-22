// Package readtoolstest is an in-memory station and a wired server for the Go twins of the
// connect tests (go_server.go_twin): what the Python tests reach in-process (srv.ctx, the clock,
// client_factory) is a field here. The black-box suite keeps the Python FakeStation.
package readtoolstest

import (
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools"
)

// Password is the station password the default environment holds.
const Password = "s3cret-pw-value"

// Station is the fake station: its name, password and oBIX productVersion ("" answers HTTP 404),
// and what reached it. Requests counts logins and loads, AboutRequests the About reads.
type Station struct {
	Name, Password, Version string
	AboutErr                error // returned by About instead of the document
	NoAbout                 bool  // clients cannot read /obix/about/
	NoHook                  bool  // clients ignore the auth hook
	Requests, AboutRequests int
	Sessions                map[int]bool // open station sessions
	Configs                 []box.Config // every client made, in order
	// Trees maps an ORD to the nodes a load of it answers (any depth); an ORD missing here
	// answers the root with its stationName; a nil entry is a component the station does not have.
	Trees map[string]*pyjson.Object
	// OrdRoutes answer GET /ord/ (test_bql's FakeOpener): the first route whose Needle the ORD
	// holds answers Body, or the error of HTTP status Code. OrdCap, when set, is the byte cap
	// in place of the caller's; OrdRequests is every ORD read, in order.
	OrdRoutes   []OrdRoute
	OrdCap      int
	OrdRequests []OrdRequest
	// Files answer GET /file/<path> (FakeStation.files): a path's body and content type, or the HTTP
	// status Code to answer instead; a missing path or a .bog is a 404 / 403. FileRequests: every path read.
	Files        map[string]File
	FileRequests []string
	Spy          // SpyPages and SpyRequests: the spy pages served and read (spy.go)
	next         int
}

// NewStation is a tier A station named FakeStation.
func NewStation() *Station {
	return &Station{Name: "FakeStation", Password: Password, Version: "4.14.0.162", Sessions: map[int]bool{}}
}

// Factory is the readtools.Factory of clients on st.
func (st *Station) Factory(cfg box.Config, hook func(*box.Error)) (readtools.Client, error) {
	st.Configs = append(st.Configs, cfg)
	if st.NoHook {
		hook = nil
	}
	c := &client{st: st, cfg: cfg, hook: hook}
	if st.NoAbout {
		return c, nil
	}
	return aboutClient{c}, nil
}

type client struct {
	st   *Station
	cfg  box.Config
	hook func(*box.Error)
	sid  int
}

func (c *client) authError(channel, key string) error {
	e := &box.Error{Kind: box.KindAuth, Msg: box.AuthMessage(401), Channel: channel, Key: key}
	if c.hook != nil {
		c.hook(e)
	}
	return e
}

func (c *client) Open() (any, error) {
	c.st.Requests++
	if c.cfg.Password != c.st.Password {
		return nil, c.authError(box.Channel, "make")
	}
	c.st.next++
	c.sid = c.st.next
	c.st.Sessions[c.sid] = true
	root := pyjson.NewObject()
	root.Set("h", box.DefaultRootHandle)
	return root, nil
}

func (c *client) LoadTree(ord string, depth int, opt box.LoadOptions) (*pyjson.Object, error) {
	c.st.Requests++
	if !c.st.Sessions[c.sid] {
		return nil, &box.Error{Kind: box.KindBox, Msg: "no such session", Channel: box.Channel, Key: "loadSlots"}
	}
	if nodes, ok := c.st.Trees[ord]; ok {
		return loaded(ord, nodes)
	}
	root, name, nodes := pyjson.NewObject(), pyjson.NewObject(), pyjson.NewObject()
	root.Set("h", opt.Handle)
	name.Set("v", c.st.Name)
	nodes.Set("", root)
	nodes.Set("stationName", name)
	return nodes, nil
}

func (c *client) BaseURL() string { return strings.TrimRight(c.cfg.BaseURL, "/") }

func (c *client) Close() {
	delete(c.st.Sessions, c.sid)
	c.sid = 0
}

type aboutClient struct{ *client }

func (c aboutClient) About(float64, int) (string, error) {
	c.st.AboutRequests++
	var be *box.Error
	switch {
	case c.st.AboutErr != nil:
		if e, ok := c.st.AboutErr.(*box.Error); ok && e.IsAuth() && c.hook != nil {
			c.hook(e)
		}
		return "", c.st.AboutErr
	case c.st.Version == "":
		be = &box.Error{Kind: box.KindBox, Msg: "HTTP 404 from station", Channel: "obix", Key: "about"}
		return "", be
	}
	return `<obj is="obix:About"><str name="productVersion" val="` + c.st.Version + `"/></obj>`, nil
}

// Escaped is a Python exception the client lets escape unwrapped: only its type name shows.
type Escaped string

func (e Escaped) Error() string { return string(e) }

// PyType is the Python class name.
func (e Escaped) PyType() string { return string(e) }
