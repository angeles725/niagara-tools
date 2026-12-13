package plan_test

import (
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/jsonrpc"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/plan"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
)

// #1346: NaN and the infinities cannot be written to a baja:Double or a baja:StatusNumeric. JSON
// has no literal for them, so a caller can only send a string, or a number past the float range.
func TestCoerceRefusesNaNAndTheInfinitiesForTheDoubleTypes(t *testing.T) {
	huge := "1" + strings.Repeat("0", 400)
	for _, vt := range []string{"baja:Double", "baja:StatusNumeric"} {
		for _, in := range []string{`"NaN"`, `"Infinity"`, `"-Infinity"`, `"nan"`, `1e999`, `-1e999`} {
			v, err := pyjson.Unmarshal([]byte(in))
			if err != nil {
				t.Fatal(err)
			}
			_, err = plan.Coerce(vt, v, "0")
			te, ok := err.(*jsonrpc.ToolError)
			if !ok || te.Msg != "value must be a finite number for "+vt {
				t.Errorf("%s %s: err = %#v, want the finite-number refusal", vt, in, err)
			}
		}
		v, _ := pyjson.Unmarshal([]byte(huge))
		if _, err := plan.Coerce(vt, v, "0"); err == nil {
			t.Errorf("%s: an int past the float range was accepted", vt)
		} else if _, ok := err.(*pyjson.OverflowError); !ok {
			t.Errorf("%s: err = %#v, want the OverflowError", vt, err)
		}
	}
}

// PRESERVE: a finite number is still accepted for both types.
func TestCoerceStillAcceptsAFiniteNumber(t *testing.T) {
	v, _ := pyjson.Unmarshal([]byte(`21.5`))
	if got, err := plan.Coerce("baja:Double", v, nil); err != nil || got != 21.5 {
		t.Errorf("Double: got %v, %v", got, err)
	}
	if _, err := plan.Coerce("baja:StatusNumeric", v, "0"); err != nil {
		t.Errorf("StatusNumeric: %v", err)
	}
}
