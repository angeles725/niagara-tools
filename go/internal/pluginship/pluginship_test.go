package pluginship

import (
	"os"
	"path/filepath"
	"testing"
)

func mkdirs(t *testing.T, root string, rel ...string) {
	t.Helper()
	for _, r := range rel {
		if err := os.MkdirAll(filepath.Join(root, r), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// Shipped lists every X.Y.Z directory under a parent named "plugin", sorted numerically, and leaves a library's.
func TestShippedListsThePluginVersionsOfTheInstall(t *testing.T) {
	t.Parallel()
	d := t.TempDir()
	mkdirs(t, d, "repository/com/x/plugin/7.6.22", "repository/com/x/plugin/7.3.40", "repository/com/x/plugin/7.10.1",
		"repository/com/x/lib/9.9.9", "repository/com/x/plugin/1.2")
	got := Shipped(d)
	want := []string{"7.3.40", "7.6.22", "7.10.1"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("Shipped = %q, want %q", got, want)
	}
	if got := Shipped(d + "/missing"); len(got) != 0 {
		t.Errorf("a missing m2: %q, want none", got)
	}
}

// Row names the install, in the singular for one version, and is empty for none.
func TestRow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"7.6.22"}, "plugin 7.6.22 shipped by /nh"},
		{[]string{"7.3.40", "7.6.22"}, "plugins 7.3.40, 7.6.22 shipped by /nh"},
	} {
		if got := Row("/nh", c.in); got != c.want {
			t.Errorf("Row(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
