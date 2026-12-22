package writeops_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/ord"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/writeops"
)

// A config named by ord plus a relative slot path propagates as one named by its own ORD, so its
// target passes the write scope too. A real call also checks ord, which covers every target below it.
func TestSetSlotByARelativePathChecksThePropagatedTargetsScope(t *testing.T) {
	c := cfgStation("20.0", "h:9")
	cfg, _ := c.nodes.Get(cfgOrd)
	inst, _ := c.nodes.Get(cfgInst)
	for _, k := range cfg.(*pyjson.Object).Keys() {
		if v, _ := cfg.(*pyjson.Object).Get(k); k != "" {
			inst.(*pyjson.Object).Set("templateConfig/"+k, v)
		}
	}
	scope, err := ord.NewScope([]string{cfgOrd})
	if err != nil {
		t.Fatal(err)
	}
	args := obj("ord", cfgInst, "slot", "templateConfig/setpoint", "value", pyjson.FloatNumber(21), "value_type", "baja:Double")
	_, err = writeops.SetSlot.PlanWith(c, args, &plan.State{Scope: scope}, nil)
	if err == nil || !strings.Contains(err.Error(), cfgInst+"/Pt") {
		t.Errorf("target outside the write scope: %v", err)
	}
}
