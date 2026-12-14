package readtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/box"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/bql"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/spy"
)

// n4_point_tuning_state (#1281): the tuning state of one proxy point, from the spy page of its proxy extension
// (nav/localhost/station/<point>/proxyExt), one GET. The page prints facts that are not slots: whether a write is
// pending, how long ago the last read and write were, whether the point is subscribed, and for BACnet the level last
// written. Rows are read by name, never by position (the printed names differ between versions); an unknown row is ignored.

const (
	ptsTable       = "proxyext"
	ptsBacnetTable = "bacnetproxyext"
	ptsTail        = "proxyExt"
	ptsNote        = "The ages are ages at the moment of the read (the page prints the time since each event, not the event); they do not replace the point's status and faultCause slots, which stay the first read. observed_at is this server's clock: the page carries no time and the station's was not read."
	ptsForbid      = "the station user may not read spy pages: spy pages need a super user"
	ptsNoPage      = "no proxyExt page at %s: the point has no proxy extension, or the path does not name a point"
	ptsNoTable     = "the page at %s has no ProxyExt table (a layout this reader does not know): nothing is guessed"
	ptsNotStats    = "the station answered %s for %s"
)

// PointTuningState is n4_point_tuning_state.
func (t *Tools) PointTuningState(args *pyjson.Object) (*pyjson.Object, error) {
	point := strArg(args, "point", "")
	slot, err := bql.BaseSlot(point)
	if err != nil {
		return nil, toolError("point must be a point ORD or slot path such as station:|slot:/Drivers/Net/Device/Point: %s", err.Error())
	}
	names := []string{}
	for _, n := range strings.Split(strings.Trim(slot, "/"), "/") {
		names = append(names, bql.UnescapeSlot(n))
	}
	route, _, err := spy.ComponentRoute("/" + strings.Join(append(names, ptsTail), "/"))
	if err != nil {
		return nil, toolError("%s", err.Error())
	}
	reply, page, err := t.spyFetch(route, spy.Limits{MaxRows: 300}, box.MaxSpyBytes, intArg(args, "timeout_s", 60))
	if err != nil {
		return nil, err
	}
	out := obj("point", point, "page", route)
	t.recordRead("n4_point_tuning_state", "point", args, 0)
	if page == nil {
		return ptsNotChecked(out, ptsWhy(reply, route)), nil
	}
	rows, found := ptsRows(page)
	if !found {
		return ptsNotChecked(out, fmt.Sprintf(ptsNoTable, route)), nil
	}
	out.Set("status", "ok")
	out.Set("observed_at", bql.Now().UTC().Format(time.RFC3339))
	notes := ptsFill(out, rows)
	out.Set("notes", notes)
	out.Set("note", ptsNote)
	return out, nil
}

func ptsNotChecked(out *pyjson.Object, reason string) *pyjson.Object {
	out.Set("status", "not_checked")
	out.Set("reason", reason)
	return out
}

// ptsWhy is the reason a page was not read, from the spy reply.
func ptsWhy(reply *pyjson.Object, route string) string {
	switch status := strArg(reply, "status", ""); status {
	case spyForbidden, "forbidden":
		return ptsForbid
	case spyNotFound:
		return fmt.Sprintf(ptsNoPage, route)
	default:
		return fmt.Sprintf(ptsNotStats, status, route)
	}
}
