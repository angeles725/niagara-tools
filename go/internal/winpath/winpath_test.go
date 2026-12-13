package winpath

import "testing"

func TestToWSL(t *testing.T) {
	for _, c := range []struct {
		in, want string
		changed  bool
	}{
		{`C:\Niagara\Niagara-4.15.6.20\modules`, "/mnt/c/Niagara/Niagara-4.15.6.20/modules", true},
		{`C:/Niagara/Niagara-4.15.6.20/modules`, "/mnt/c/Niagara/Niagara-4.15.6.20/modules", true},
		{`d:\x`, "/mnt/d/x", true},
		{`C:\Program Files\Niagara`, "/mnt/c/Program Files/Niagara", true}, // spaces are kept
		{`C:`, "/mnt/c", true},
		{`C:\`, "/mnt/c/", true},
		{`C:\a\b\`, "/mnt/c/a/b/", true},
		{"/mnt/c/Niagara/modules", "/mnt/c/Niagara/modules", false},
		{"/home/x/n4", "/home/x/n4", false},
		{"relative/dir", "relative/dir", false},
		{"", "", false},
		{"C:relative", "C:relative", false}, // drive-relative: not a drive form
		{"1:\\x", "1:\\x", false},
		{"cc:\\x", "cc:\\x", false},
	} {
		got, changed, err := ToWSL(c.in)
		if err != nil || got != c.want || changed != c.changed {
			t.Errorf("ToWSL(%q) = %q, %v, %v; want %q, %v, nil", c.in, got, changed, err, c.want, c.changed)
		}
	}
}

func TestToWSLRefusesAUNCPath(t *testing.T) {
	for _, in := range []string{`\\server\share\x`, `\\wsl$\Ubuntu\home`, `\\?\C:\x`} {
		if got, changed, err := ToWSL(in); err == nil || changed || got != in {
			t.Errorf("ToWSL(%q) = %q, %v, %v; want the path unchanged and an error", in, got, changed, err)
		}
	}
}

func TestToWindows(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"/mnt/c/work/lab/station", `C:\work\lab\station`},
		{"/mnt/d/x", `D:\x`},
		{"/mnt/c", `C:\`},
		{"/mnt/c/", `C:\`},
		{"/mnt/c/Program Files/N4", `C:\Program Files\N4`},
		{"/mnt/c/a/../b", `C:\b`},
	} {
		if got, err := ToWindows(c.in); err != nil || got != c.want {
			t.Errorf("ToWindows(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{"/home/x", "/mnt", "/mnt/", "/mnt/cc/x", "/mnt/1/x", "/mntc/x", "relative", "", "/mnt/c/../../x"} {
		if got, err := ToWindows(in); err == nil {
			t.Errorf("ToWindows(%q) = %q, want an error: not under a /mnt/<drive> mount", in, got)
		}
	}
}

func TestAnotherMountRoot(t *testing.T) {
	if got, err := ToWindowsAt("/tmp/fake/mnt", "/tmp/fake/mnt/c/a"); err != nil || got != `C:\a` {
		t.Errorf("ToWindowsAt = %q, %v", got, err)
	}
	if _, err := ToWindowsAt("/tmp/fake/mnt", "/mnt/c/a"); err == nil {
		t.Error("a path under the default mount is no path under another root")
	}
	if got, changed, err := ToWSLAt("/tmp/fake/mnt", `C:\a\b`); err != nil || !changed || got != "/tmp/fake/mnt/c/a/b" {
		t.Errorf("ToWSLAt = %q, %v, %v", got, changed, err)
	}
}

func TestToWSLThenToWindowsRoundTrips(t *testing.T) {
	for _, in := range []string{`C:\Niagara\Niagara-4.15.6.20\modules`, `D:\x y\z`} {
		w, _, _ := ToWSL(in)
		if back, err := ToWindows(w); err != nil || back != in {
			t.Errorf("%q -> %q -> %q, %v", in, w, back, err)
		}
	}
}
