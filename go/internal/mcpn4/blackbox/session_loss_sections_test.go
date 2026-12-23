package blackbox

// A station that drops the BOX session answers the next load with "Could not find Server Session" (#1536).
// A tool that folds its load errors into a section (not_checked, a note) must still let that one error
// reach the reconnect and retry of the server: the first call answers as if the session never dropped.

import (
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// dropSession makes the station refuse the first n loadSlots calls whose ORD names needle with the
// lost-session reply (n < 0: every one); it returns the refusal count.
func dropSession(r *Rig, needle string, n int) *int {
	refused := 0
	r.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, key string, arg map[string]any) error {
		if key != "loadSlots" || !strings.Contains(str(arg["o"]), needle) || n >= 0 && refused >= n {
			return nil
		}
		refused++
		return errors.New(stationLost)
	}})
	return &refused
}

func TestPowerLossReadinessRetriesAfterTheSessionDropsInsideItsSection(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plReady)
	refused := dropSession(r, "PlatformServices", 1)
	out := plRun(r, nil)
	if out["status"] != "ok" || out["host_class"] != "controller" || *refused != 1 {
		t.Errorf("status %v host %v, refused %d: want ok, controller and one dropped load", out["status"], out["host_class"], *refused)
	}
}

func TestBackupPreviewRetriesAfterTheSessionDropsInsideItsSection(t *testing.T) {
	t.Parallel()
	r, _ := bpRig(t, bpThree())
	refused := dropSession(r, "Services", 1)
	out := bpPreview(r, nil)
	if l, _ := out["listing"].(map[string]any); l["status"] != "ok" || l["count"] != 3.0 || *refused != 1 {
		t.Errorf("listing %v, refused %d: want the three names after one dropped load", out["listing"], *refused)
	}
}

func TestRestoreFactsRetriesAfterTheSessionDropsInsideItsSection(t *testing.T) {
	t.Parallel()
	r, _ := rsRig(t, rsHost)
	refused := dropSession(r, "SystemService", 1)
	out := rsFacts(r)
	if host, _ := out["host"].(map[string]any); host["model"] != "TITAN" || *refused != 1 {
		t.Errorf("host %v, refused %d: want the model after one dropped load", out["host"], *refused)
	}
}

func TestAnAuditThatLosesItsSessionTwiceInASectionIsReportedNotLooped(t *testing.T) {
	t.Parallel()
	r := plRig(t, svcQnx, false, plReady)
	refused := dropSession(r, "PlatformServices", -1)
	text := r.Srv.Err("n4_power_loss_readiness", nil)
	if !strings.Contains(text, "lost again") || *refused != 2 {
		t.Errorf("refused %d, text %s: want the call and its one retry, then the lost-again report", *refused, text)
	}
}

func TestUsersAuditRetriesAfterTheSessionDropsOnTheRoleService(t *testing.T) {
	t.Parallel()
	r, _ := uaRig(t, uaLogins())
	refused := dropSession(r, "RoleService", 1)
	out := r.Srv.OK("n4_users_audit", nil)
	if uaFlags(t, out, "ghost") != `["locked","unknown_role"]` || uaUser(t, out, "admin")["role_resolves"] != true || *refused != 1 {
		t.Errorf("ghost %s, refused %d: want the roles read on the second answer", jsonOf(t, uaUser(t, out, "ghost")), *refused)
	}
}
