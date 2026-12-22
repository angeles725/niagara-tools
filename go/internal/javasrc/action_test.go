package javasrc

import "testing"

func TestIsDoName(t *testing.T) {
	for name, want := range map[string]bool{"doStart": true, "doX": true, "do": false, "dot": false,
		"download": false, "do_x": false, "undoStart": false, "": false} {
		if got := IsDoName(name); got != want {
			t.Errorf("IsDoName(%q) = %v, want %v", name, got, want)
		}
	}
}
