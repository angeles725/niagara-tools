package readtools

// The repeat window of n4_dr_load_report (#1308) on a fake clock: a second read inside the window is
// refused with the time left, one after it is allowed, a clock that went back is not a refusal.

import (
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/session"
)

func TestDrCheckRefusesInsideTheWindowAndAllowsAfterIt(t *testing.T) {
	key := drKey{&session.Context{}, "WindowStation"}
	steps := []struct {
		now     float64
		refused bool
		wait    float64
	}{{100, false, 0}, {130, true, 30}, {159.5, true, 0.5}, {160, false, 0}, {170, true, 50}, {5, false, 0}}
	for _, s := range steps {
		wait, refused := drCheck(key, s.now)
		if refused != s.refused || wait != s.wait {
			t.Errorf("at %v: refused %v wait %v, want %v %v", s.now, refused, wait, s.refused, s.wait)
		}
	}
}

func TestDrCheckKeepsEachStationApart(t *testing.T) {
	ctx := &session.Context{}
	drCheck(drKey{ctx, "A"}, 10)
	if _, refused := drCheck(drKey{ctx, "B"}, 11); refused {
		t.Errorf("a read of station B was refused for a read of station A")
	}
}
