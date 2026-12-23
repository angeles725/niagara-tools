package signinginventory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// deny makes path mode 000 for the test and restores its mode after it.
func deny(t *testing.T, path string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 path")
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, st.Mode().Perm()) })
}

// incomplete checks exit 2 and that path and cause are in a WARN unreadable row and on stderr.
func incomplete(t *testing.T, code int, out, errs, path string) {
	t.Helper()
	if code != ExitUsage {
		t.Errorf("exit %d, want %d\n%s%s", code, ExitUsage, out, errs)
	}
	has(t, out, "WARN", "unreadable", path+": permission denied")
	want := "signing-inventory: INCOMPLETE: cannot read " + path + ": permission denied\n"
	if !strings.Contains(errs, want) {
		t.Errorf("stderr %q lacks %q", errs, want)
	}
	quiet(t, out, errs)
}

func TestUnreadableModuleSourcesAreIncomplete(t *testing.T) {
	need(t)
	for name, path := range map[string]string{
		"the build folder": "Mod-rt/build",
		"a part":           "Mod-rt",
		"the module root":  "",
		"a built jar":      "Mod-rt/build/libs/Mod-rt.jar",
		"BUILD-STATE.md":   "BUILD-STATE.md",
	} {
		t.Run(name, func(t *testing.T) {
			m := newMod(t, "GOOD", envelope("Mod", "expected_signer: good"), false)
			write(t, m.root, "BUILD-STATE.md", envelope("Mod", "expected_signer: good"))
			full := filepath.Join(m.root, path)
			deny(t, full)
			code, out, errs := inv(t, nil, "--profile", m.profile, "--module", m.root)
			if path == "" {
				full = filepath.Join(m.root, "BUILD-STATE.md")
			}
			incomplete(t, code, out, errs, full)
			if strings.Contains(out, "unsigned") || strings.Contains(out, "no BUILD-STATE file") {
				t.Errorf("an unreadable input is reported as absent:\n%s", out)
			}
		})
	}
}

func TestUnreadableSigningPlacesAreIncomplete(t *testing.T) {
	for name, path := range map[string]string{
		"the profile folder": ".tridium/security",
		"a profile":          ".tridium/security/a.signing.xml",
		"a keystore":         ".tridium/security/s.jceks",
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			write(t, home, ".tridium/security/s.jceks", "x")
			write(t, home, ".tridium/security/a.signing.xml", profileXML("s.jceks", "JCEKS", canaryStore))
			deny(t, filepath.Join(home, path))
			code, out, errs := inv(t, map[string]string{"HOME": home})
			incomplete(t, code, out, errs, filepath.Join(home, path))
		})
	}
}

func TestUnreadableHomePlaceIsIncomplete(t *testing.T) {
	niagara := t.TempDir()
	write(t, niagara, "etc/lab.signing.xml", "<properties/>")
	deny(t, filepath.Join(niagara, "etc"))
	code, out, errs := inv(t, nil, "--home", niagara)
	incomplete(t, code, out, errs, filepath.Join(niagara, "etc"))
}

func TestNoModuleAndNoProfileStaysClean(t *testing.T) {
	code, out, errs := inv(t, map[string]string{"HOME": t.TempDir()})
	if code != ExitOK || errs != "" || strings.Contains(out, "unreadable") {
		t.Errorf("exit %d, stderr %q\n%s", code, errs, out)
	}
}

func TestHelpSaysIncomplete(t *testing.T) {
	_, _, errs := inv(t, nil, "--nope")
	if !strings.Contains(errs, "2 usage or an input that could not be read (INCOMPLETE") {
		t.Errorf("usage does not say what an unreadable input gives:\n%s", errs)
	}
}
