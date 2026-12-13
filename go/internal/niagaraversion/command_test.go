package niagaraversion

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/cli"
)

func run(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	code = Main(args, cli.Stdio{Out: &o, Err: &e})
	return code, o.String(), e.String()
}

func TestMainPassesWhenTheInstallationIsTheVersionTheModuleWasCompiledFor(t *testing.T) {
	t.Parallel()
	jar := moduleJar(t, `<dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>`)
	root := installation(t, "4.14.0.162")
	for _, target := range []string{root, root + "/modules"} {
		code, out, errs := run(jar, target)
		want := "PASS  target-version  " + jar + " was compiled against Niagara 4.14; " + root + " is Niagara 4.14.0.162\n"
		if code != 0 || out != want || errs != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 0 and %q", target, code, out, errs, want)
		}
	}
}

func TestMainFailsOnAnInstallationOfAnotherNiagaraVersionAndSaysBoth(t *testing.T) {
	t.Parallel()
	jar := moduleJar(t, `<dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>`)
	root := installation(t, "4.15.6.20")
	code, out, errs := run(jar, root)
	want := "FAIL  target-version  " + jar + " was compiled against Niagara 4.14 but " + root + " is Niagara 4.15.6.20: " +
		"build it against an installation of 4.15 (mirror-niagara-home.sh), or install it into one of 4.14\n"
	if code != 1 || out != want || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 1 and %q", code, out, errs, want)
	}
}

func TestMainRefusesWhatItCannotCompareWithExit2(t *testing.T) {
	t.Parallel()
	jar := moduleJar(t, `<dependency name="baja" vendor="Tridium" vendorVersion="4.14"/>`)
	root := installation(t, "4.14.0.162")
	for name, args := range map[string][]string{
		"no argument":                {},
		"one argument that is a jar": {jar},
		"three arguments":            {jar, root, root},
		"an option":                  {"--help", root},
		"a jar that is missing":      {t.TempDir() + "/none.jar", root},
		"a jar with no version":      {moduleJar(t, ""), root},
		"no installation there":      {jar, t.TempDir()},
	} {
		code, out, errs := run(args...)
		if code != 2 || out != "" || errs == "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 2, no stdout and a message", name, code, out, errs)
		}
	}
	if _, _, errs := run(); !strings.Contains(errs, "usage: check-target-version") {
		t.Errorf("no argument: stderr %q lacks the usage line", errs)
	}
}

// pluginInstall is installation(version) that also ships the gradle plugin versions under etc/m2.
func pluginInstall(t *testing.T, version string, plugins ...string) string {
	t.Helper()
	root := installation(t, version)
	for _, p := range plugins {
		if err := os.MkdirAll(root+"/etc/m2/repository/com/x/gradle.plugin/"+p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// #1487: with one argument, check-target-version names the Gradle plugin the installation ships (read from
// etc/m2, not from a table); the root and its modules directory read the same.
func TestMainWithOneArgumentNamesTheShippedPlugin(t *testing.T) {
	t.Parallel()
	root := pluginInstall(t, "4.15.6.20", "7.6.22")
	for _, target := range []string{root, root + "/modules"} {
		code, out, errs := run(target)
		if want := "INFO  plugin-ships  plugin 7.6.22 shipped by " + root + "\n"; code != 0 || out != want || errs != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit 0 and %q", target, code, out, errs, want)
		}
	}
	if code, out, errs := run(pluginInstall(t, "4.14.0.162")); code != 2 || out != "" || errs == "" {
		t.Errorf("an installation with no plugin: exit %d, stdout %q, stderr %q; want exit 2, a message and no row", code, out, errs)
	}
}

// With a jar the version row is unchanged and the plugin row follows it, on PASS and on FAIL; an installation
// that ships none adds nothing.
func TestMainPrintsThePluginRowAfterTheVersionRow(t *testing.T) {
	t.Parallel()
	jar := moduleJar(t, `<dependency name="baja" vendor="Tridium" vendorVersion="4.15"/>`)
	root := pluginInstall(t, "4.15.6.20", "7.6.22")
	code, out, _ := run(jar, root)
	if row := "INFO  plugin-ships  plugin 7.6.22 shipped by " + root + "\n"; code != 0 || !strings.HasSuffix(out, row) || !strings.HasPrefix(out, "PASS  target-version") {
		t.Errorf("pass: exit %d, stdout %q", code, out)
	}
	other := pluginInstall(t, "4.14.0.162", "7.3.40")
	code, out, _ = run(jar, other)
	if row := "INFO  plugin-ships  plugin 7.3.40 shipped by " + other + "\n"; code != 1 || !strings.HasSuffix(out, row) || !strings.HasPrefix(out, "FAIL  target-version") {
		t.Errorf("fail: exit %d, stdout %q", code, out)
	}
}
