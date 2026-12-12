package readtoolstest

import (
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
