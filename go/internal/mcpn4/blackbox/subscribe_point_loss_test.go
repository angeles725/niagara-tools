package blackbox

// n4_subscribe_point on a component with no proxy ext, and when the station drops or refuses the
// session at a re-read (#1782).

import (
	"errors"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/readtools/readtoolstest/boxstation"
)

// loseReads refuses the listed loads of comp (1 is the first) with the lost-session reply.
func loseReads(d *dRig, comp string, refuse ...int) *int {
	loads := 0
	d.Station.SetFaults(boxstation.Faults{Refuse: func(_ *boxstation.Station, key string, arg map[string]any) error {
		if key != "loadSlots" || !strings.Contains(str(arg["o"]), comp) {
			return nil
		}
		loads++
		for _, n := range refuse {
			if n == loads {
				return errors.New(stationLost)
			}
		}
		return nil
	}})
	return &loads
}

// proxyRig is a point with a proxy ext, so only the session handling is under test.
func proxyRig(t *testing.T) (*dRig, string) {
	t.Helper()
	d := destructiveRig(t, nil)
	nn, h := d.addOut("Calc", "", num(1.0))
	d.Set(h, "proxyExt", map[string]any{"nm": "p", "t": "modbusAsync:ModbusClientNumericProxyExt"})
	return d, nn
}

func subscribeArgs(comp string) Args { return Args{"ord": Folder + "/" + comp, "seconds": 1} }

func TestSubscribePointOnAComponentWithNoProxyExt(t *testing.T) {
	t.Parallel()
	d := destructiveRig(t, nil)
	nn, _ := d.addOut("Calc", "", num(1.0))
	out := d.Srv.OK("n4_subscribe_point", subscribeArgs(nn))
	for _, when := range []string{"before", "after"} {
		point, _ := out[when].(map[string]any)
		if point["value"] == nil || point["proxy_ext"] != nil || point["proxy_status_flags"] != nil {
			t.Errorf("%s = %v", when, point)
		}
	}
	if out["ended"] != "not_stale" || out["unsubscribed"] != true {
		t.Errorf("out = %v", out)
	}
}

func TestSubscribePointThatLosesItsSessionAtAReReadReconnectsAndRetries(t *testing.T) {
	t.Parallel()
	d, nn := proxyRig(t)
	loads := loseReads(d, nn, 2)
	out := d.Srv.OK("n4_subscribe_point", subscribeArgs(nn))
	if out["ended"] != "not_stale" || out["error"] != nil || *loads != 4 {
		t.Errorf("%d loads, out = %v", *loads, out)
	}
}

func TestSubscribePointThatLosesItsSessionTwiceFails(t *testing.T) {
	t.Parallel()
	d, nn := proxyRig(t)
	loseReads(d, nn, 2, 4)
	text := d.Srv.Err("n4_subscribe_point", subscribeArgs(nn))
	for _, part := range []string{"Could not find Server Session", "lost again"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q: %s", part, text)
		}
	}
}

func TestSubscribePointWhoseLoginIsRejectedAtAReReadFails(t *testing.T) {
	t.Parallel()
	d, nn := proxyRig(t)
	loads := 0
	d.Station.SetHook(func(frame map[string]any) (int, []byte) {
		msgs, _ := frame["m"].([]any)
		msg, _ := msgs[0].(map[string]any)
		body, _ := msg["b"].(map[string]any)
		if body["sck"] == "loadSlots" {
			if loads++; loads == 2 {
				return 401, []byte{}
			}
		}
		return 0, nil
	})
	if text := d.Srv.Err("n4_subscribe_point", subscribeArgs(nn)); !strings.Contains(text, "HTTP 401 from station") {
		t.Errorf("text = %s", text)
	}
}
