package readtoolstest

import (
	"fmt"
	"strings"
	"sync"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// ordMu guards Station.OrdRequests: the histories audit reads several ORDs at once (readtools
// runPool), so a fake station is called from more than one goroutine.
var ordMu sync.Mutex

// noteOrd records one GET /ord/ that reached the station.
func (s *Station) noteOrd(r OrdRequest) {
	ordMu.Lock()
	defer ordMu.Unlock()
	s.OrdRequests = append(s.OrdRequests, r)
}

// loaded is the answer of a load of ord whose Trees entry is nodes: a nil entry is a component the
// station does not have (a BOX error, as the station answers a slot path that is gone).
func loaded(ord string, nodes *pyjson.Object) (*pyjson.Object, error) {
	if nodes == nil {
		return nil, &box.Error{Kind: box.KindBox, Msg: "no such component: " + ord, Channel: box.Channel, Key: "loadSlots"}
	}
	return nodes, nil
}

// OrdRoute is one answer of GET /ord/.
type OrdRoute struct {
	Needle, Body string
	Code         int
}

// OrdRequest is one GET /ord/ that reached the station.
type OrdRequest struct {
	Ord     string
	Timeout float64
}

// GetOrd answers from the station's OrdRoutes like box.Client.GetOrd: a 401/403 is an
// AuthError (latched through the hook), a 400 names the query, a body longer than the cap is
// cut and reported truncated.
func (c *client) GetOrd(ord string, timeout float64, maxBytes int) (string, bool, error) {
	c.st.noteOrd(OrdRequest{ord, timeout})
	for _, r := range c.st.OrdRoutes {
		if !strings.Contains(ord, r.Needle) {
			continue
		}
		switch {
		case r.Code == 401 || r.Code == 403:
			return "", false, c.authError("ord", "get")
		case r.Code == 400:
			return "", false, &box.Error{Kind: box.KindBox, Msg: "HTTP 400 from station: the ORD or BQL query was " +
				"rejected (check the type spec, column names and where clause)", Channel: "ord", Key: "get"}
		case r.Code != 0:
			return "", false, &box.Error{Kind: box.KindBox, Msg: fmt.Sprintf("HTTP %d from station", r.Code), Channel: "ord", Key: "get"}
		}
		if c.st.OrdCap > 0 {
			maxBytes = c.st.OrdCap
		}
		if len(r.Body) > maxBytes {
			return r.Body[:maxBytes], true, nil
		}
		return r.Body, false, nil
	}
	return "", false, &box.Error{Kind: box.KindBox, Msg: "unexpected ORD " + ord, Channel: "ord", Key: "get"}
}
