package blackbox

// The slot of a niagaraDriver:NiagaraUserDeviceExt that turns the user sync from the remote station on is
// syncInEnabled (read with n4_read_slots on a component made for the purpose on a 4.15.6.20 station: status,
// syncInEnabled, syncOutEnabled, faultCause, syncStrategy, ...); there is no syncIn, which a select answers NULL on
// every row, so user_sync_in could never list anything (#1218).

import (
	"strings"
	"testing"
)

func TestUnauditedSourcesSelectsTheSyncInEnabledSlotOfTheUserExtension(t *testing.T) {
	t.Parallel()
	rows := unsFull()
	rows[unsUserSync] = "Slot Path,Sync In Enabled\nslot:/Drivers/Net/Remote/Users,true\nslot:/Drivers/Net/Other/Users,false\n"
	r, sv := unsRig(t, rows)
	out := unsRun(r, nil)
	g := unsGroup(t, out, "user_sync_in")
	items := objects(g["items"])
	if g["count"] != 1.0 || len(items) != 1 || items[0]["ord"] != "station:|slot:/Drivers/Net/Remote/Users" {
		t.Errorf("user_sync_in = %v", g)
	}
	sent := ""
	for _, req := range ordRequests(sv) {
		if strings.Contains(req, "from "+unsUserSync) {
			sent = req
		}
	}
	if !strings.Contains(sent, "select slotPath, syncInEnabled from "+unsUserSync) {
		t.Errorf("query = %q", sent)
	}
}
