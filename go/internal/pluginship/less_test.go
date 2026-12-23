package pluginship

import "testing"

func TestLess(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"1.0.0", "1.0.1", true}, {"2.0.0", "2.0.10", true}, {"2.0.10", "2.0.9", false}, {"9.0.0", "10.0.0", true},
		{"1.0.01", "1.0.1", true}, {"1.0.1", "1.0.01", false}, {"1.0.0", "1.0.0", false}, {"3.0.0", "1.9.9", false},
	} {
		if got := Less(c.a, c.b); got != c.want {
			t.Errorf("Less(%s, %s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}
