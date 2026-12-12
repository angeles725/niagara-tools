package writeops

import (
	"math"
	"testing"
)

func TestCloseNumbers(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b float64
		want bool
	}{
		{"a float32 widening", 21.1, 21.100000381, true},
		{"another value", 21.1, 21.2, false},
		{"equal", 3.5, 3.5, true},
		{"small numbers use the absolute slack", 0, 5e-7, true},
		{"small numbers beyond it differ", 0, 5e-6, false},
		{"large numbers use the relative slack", 1e9, 1e9 + 500, true},
		{"large numbers beyond it differ", 1e9, 1e9 + 5000, false},
		{"equal infinities", math.Inf(1), math.Inf(1), true},
		{"opposite infinities", math.Inf(1), math.Inf(-1), false},
		{"NaN matches nothing", math.NaN(), math.NaN(), false},
	} {
		if got := closeNumbers(tc.a, tc.b); got != tc.want {
			t.Errorf("%s: closeNumbers(%v, %v) = %v, want %v", tc.name, tc.a, tc.b, got, tc.want)
		}
		if got := closeNumbers(tc.b, tc.a); got != tc.want {
			t.Errorf("%s (swapped): closeNumbers(%v, %v) = %v, want %v", tc.name, tc.b, tc.a, got, tc.want)
		}
	}
}
