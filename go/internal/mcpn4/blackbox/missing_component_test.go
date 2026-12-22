package blackbox

// A component that does not exist is said so, with its ORD (#1784).

import "testing"

func TestAMissingComponentIsNamedWithItsOrd(t *testing.T) {
	t.Parallel()
	r := verifiedRig(t)
	for _, c := range []struct {
		tool, ord string
		args      Args
	}{
		{"n4_navigate", Folder + "/./A", Args{"ord": Folder + "/./A"}},
		{"n4_set_slot", Folder + "/Nope", Args{"ord": Folder + "/Nope", "slot": "out", "value": 1, "value_type": "baja:StatusNumeric"}},
	} {
		want := "KeyError: '" + c.ord + "': the component (or slot) at that ORD does not exist"
		if text := r.Srv.Err(c.tool, c.args); text != want {
			t.Errorf("%s = %q, want %q", c.tool, text, want)
		}
	}
}
