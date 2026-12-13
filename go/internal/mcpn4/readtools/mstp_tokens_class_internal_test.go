package readtools

import (
	"reflect"
	"testing"
)

// The classes of the Tokens help page's table, on values built from the counter names (not captures).
func TestClassifyTokens(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second map[string]float64
		windowed      bool
		class         string
		also          []string
	}{
		{"alone and nothing received", map[string]float64{"solemaster": 1, "rxbytestotal": 9}, map[string]float64{"solemaster": 1, "rxbytestotal": 9}, true, classQuiet, nil},
		{"alone, bytes still arriving", map[string]float64{"solemaster": 1, "rxbytestotal": 9, "badheadercrc": 0},
			map[string]float64{"solemaster": 1, "rxbytestotal": 90, "badheadercrc": 0}, true, classNotMeas, nil},
		{"crc rising", map[string]float64{"badheadercrc": 1}, map[string]float64{"badheadercrc": 2}, true, classNoisy, nil},
		{"usage bucket growing", map[string]float64{"t_usage_85_plus": 3}, map[string]float64{"t_usage_85_plus": 8}, true, classSlow, nil},
		{"ring rebuilding", map[string]float64{"pollstation": 3, "retrytokencnt": 1}, map[string]float64{"pollstation": 4, "retrytokencnt": 2}, true, classRing, nil},
		{"stations change without retries", map[string]float64{"pollstation": 3, "retrytokencnt": 1}, map[string]float64{"pollstation": 4, "retrytokencnt": 1}, true, classNotMeas, nil},
		{"host queue", map[string]float64{"txmsgbufferfull": 0}, map[string]float64{"txmsgbufferfull": 4}, true, classHost, nil},
		{"noisy and slow", map[string]float64{"invalidframes": 0, "t_usage_35_85ms": 0}, map[string]float64{"invalidframes": 3, "t_usage_35_85ms": 1}, true, classNoisy, []string{classSlow}},
		{"one reading only", map[string]float64{"badheadercrc": 7}, map[string]float64{"badheadercrc": 7}, false, classNotMeas, nil},
	} {
		got := classifyTokens(tc.first, tc.second, tc.windowed)
		if got.class != tc.class || !reflect.DeepEqual(got.also, tc.also) {
			t.Errorf("%s: class %s also %v, want %s %v", tc.name, got.class, got.also, tc.class, tc.also)
		}
	}
	all := map[string]float64{}
	for _, g := range tokenGroups {
		for _, n := range g.counters {
			all[n] = 1
		}
	}
	if got := classifyTokens(all, all, true); got.class != classNone || len(got.unevaluated) != 0 {
		t.Errorf("every group read and none rising: %v", got)
	}
}
