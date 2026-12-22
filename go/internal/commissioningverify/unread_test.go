package commissioningverify

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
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

func put(t *testing.T, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// module is a root with two -rt parts whose source lints are clean.
func module(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, m := range []string{"A", "B"} {
		put(t, root+"/"+m+"/"+m+"-rt/src/com/x/B"+m+".java", "public class B"+m+" {}\n")
	}
	return root
}

func verify(t *testing.T, args ...string) (int, string) {
	t.Helper()
	tb, err := filepath.Abs("../../../build-n4-module-kit/toolbelt")
	if err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	env := func(k string) string {
		if k == ToolbeltEnv {
			return tb
		}
		return ""
	}
	code := mainEnv(args, cli.Stdio{Out: &out, Err: &errs, Getenv: env}, os.Environ())
	return code, out.String() + errs.String()
}

func TestUnreadableSourceIsIncomplete(t *testing.T) {
	for name, path := range map[string]string{
		"a source folder": "/A/A-rt/src/com",
		"a source file":   "/A/A-rt/src/com/x/BA.java",
		"the src folder":  "/A/A-rt/src",
		"a part":          "/A/A-rt",
		"a module folder": "/A",
		"the wiring map":  "/docs/wiring-map.md",
		"the docs folder": "/docs",
	} {
		t.Run(name, func(t *testing.T) {
			root := module(t)
			put(t, root+"/docs/wiring-map.md", "# map\n")
			deny(t, root+path)
			code, out := verify(t, root)
			if code != ExitEnv || !strings.HasSuffix(out, "->  INCOMPLETE\n") {
				t.Errorf("exit %d, want %d and INCOMPLETE:\n%s", code, ExitEnv, out)
			}
			want := "SKIP  commissioning  source-read  cannot read " + root + path
			if !strings.Contains(out, want) || !strings.Contains(out, ": Permission denied") {
				t.Errorf("no row %q with its cause:\n%s", want, out)
			}
		})
	}
}

func TestOnlySourceUnreadableNamesTheCause(t *testing.T) {
	root := t.TempDir()
	put(t, root+"/A/A-rt/src/BA.java", "public class BA {}\n")
	deny(t, root+"/A")
	code, out := verify(t, root)
	if want := "commissioning-verify: cannot read " + root + "/A: Permission denied\n"; code != ExitEnv || out != want {
		t.Errorf("exit %d, output %q, want %q", code, out, want)
	}
}

func TestUnreadableWinsOverFail(t *testing.T) {
	root := module(t)
	put(t, root+"/B/B-rt/src/com/x/BBad.java", "public class BBad { @NiagaraProperty(name = \"a\", type = \"double\") }\n")
	bog := put(t, root+"/s.xml", "<bog><p>")
	deny(t, root+"/A/A-rt/src")
	code, out := verify(t, root, "--bog", bog, "--module", "M")
	if code != ExitEnv || !strings.Contains(out, "source-read  cannot read "+root+"/A/A-rt/src") {
		t.Errorf("exit %d:\n%s", code, out)
	}
}

func TestBogThatCannotBeReadIsIncomplete(t *testing.T) {
	for name, c := range map[string]struct {
		text   string
		locked bool
		cause  string
	}{
		"malformed": {"<bog><p>", false, "s.xml"},
		"empty":     {"", false, "empty file.xml in"},
		"no access": {"<bog/>", true, "s.xml: Permission denied"},
	} {
		t.Run(name, func(t *testing.T) {
			root := module(t)
			bog := put(t, root+"/s.xml", c.text)
			if c.locked {
				deny(t, bog)
			}
			code, out := verify(t, root, "--bog", bog, "--module", "M")
			if code != ExitEnv || !strings.HasSuffix(out, "->  INCOMPLETE\n") {
				t.Errorf("exit %d, want %d and INCOMPLETE:\n%s", code, ExitEnv, out)
			}
			if !strings.Contains(out, "source-read  cannot read ") || !strings.Contains(out, c.cause) {
				t.Errorf("no source-read row with %q:\n%s", c.cause, out)
			}
		})
	}
}

func TestOptionalInputNotGivenStaysClean(t *testing.T) {
	root := module(t)
	code, out := verify(t, root)
	if code != ExitClean || !strings.HasSuffix(out, "->  CLEAN\n") || strings.Contains(out, "source-read") {
		t.Errorf("exit %d:\n%s", code, out)
	}
}

func TestSourceALintCannotScanIsIncomplete(t *testing.T) {
	for name, breakIt := range map[string]func(*testing.T, string){
		"a file cut short": func(t *testing.T, root string) {
			put(t, root+"/A/A-rt/src/com/x/BA.java", "public class BA {\n/* cut\n")
		},
		"the sources gone": func(t *testing.T, root string) {
			if err := os.Rename(root+"/A/A-rt/src/com", root+"/moved"); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := module(t)
			breakIt(t, root)
			code, out := verify(t, root)
			if code != ExitEnv || !strings.HasSuffix(out, "->  INCOMPLETE\n") {
				t.Errorf("exit %d, want %d and INCOMPLETE:\n%s", code, ExitEnv, out)
			}
			if !strings.Contains(out, "SKIP  commissioning  config-sanity:A-rt  env fault (exit 3)") &&
				!strings.Contains(out, "SKIP  commissioning  status-parity:A-rt  env fault (exit 3)") {
				t.Errorf("no SKIP row for the lint that could not scan:\n%s", out)
			}
		})
	}
}

func TestEmptyValuesOwedIsNotProvided(t *testing.T) {
	for name, text := range map[string]string{"0 bytes": "", "blank lines": "\n  \n"} {
		t.Run(name, func(t *testing.T) {
			root := module(t)
			owed := put(t, root+"/docs/values-owed.md", text)
			code, out := verify(t, root)
			want := "MANUAL  commissioning  values-owed  no values-owed table (header Slot | Owed by | Unit | Safe default | Status) in " + owed + "\n"
			if code != ExitClean || !strings.Contains(out, want) || strings.Contains(out, "PASS  commissioning  values-owed") {
				t.Errorf("exit %d, want %d and %q:\n%s", code, ExitClean, want, out)
			}
		})
	}
}
