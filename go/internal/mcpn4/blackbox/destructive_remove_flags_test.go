package blackbox

// A removed link is part of what the token covers: its slot flags too (#1820).

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestARemoveTokenIsRefusedAfterALinkFlagChange(t *testing.T) {
	t.Parallel()
	for name, path := range map[string][]string{"the link": {"Tgt", "Link"},
		"a slot of the link": {"Tgt", "Link", "sourceSlotName"}} {
		t.Run(name, func(t *testing.T) {
			d := destructiveRig(t, nil)
			nn, _ := d.group("G")
			args := removeArgs(nn)
			dry := d.Srv.Dry("n4_remove_component", args)
			flagged := d.node(append([]string{nn}, path...)...)
			d.Station.Do(func(*boxstation.Station) { flagged.Flags = "h" })
			res := d.Srv.Call("n4_remove_component", Execute(args, dry["confirmation_token"]))
			if !res.IsError || !strings.Contains(res.Text, "token") || d.node(nn) == nil {
				t.Fatalf("remove = %s", res.Text)
			}
			back := d.rollback(d.Srv.RunWrite("n4_remove_component", args)["batch_id"])
			if back["verdict"] != "partial" || !strings.Contains(jsonText(back["observed"]), "flags_not_restored") {
				t.Errorf("back = %v", back)
			}
		})
	}
}
