package blackbox

// A station leaves a slot at its default out of a load; the global discover run must read a
// NiagaraStation with no address slot as one with an empty address (#1782).

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

func TestGlobalRunWithAKnownStationThatLeavesItsAddressOut(t *testing.T) {
	t.Parallel()
	g := newGdrRig(t)
	g.Station.Do(func(st *boxstation.Station) {
		st.Component(st.ByHandle(g.handles["Nia"]), "NoAddress", "niagaraDriver:NiagaraStation", "")
	})
	out := g.Srv.RunWrite(gdrTool, gdrArgs("Nia"))
	if out["verdict"] != "verified" {
		t.Errorf("out = %v", out)
	}
}
