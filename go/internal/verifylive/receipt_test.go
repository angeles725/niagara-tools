package verifylive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const envelope = "<!-- build-state.v1 -->\nmodule: MyModule\nexpected_signer: LabSigner\n" +
	"live_verify: 2026-01-01T00:00:00Z Old ok old\n" +
	"deployed: yes\n<!-- /build-state.v1 -->\n"

// Rule: a repeat replaces the live_verify line in place; every other byte of the record is as it was.
func TestTheReceiptReplacesTheOldLineAndNothingElse(t *testing.T) {
	r := newRun(t)
	path := filepath.Join(r.root, "BUILD-STATE.md")
	os.WriteFile(path, []byte("# top\n\n"+envelope+"\ntail text\n"), 0o644)
	if code, out, errs := r.verify(); code != ExitOK {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	want := "# top\n\n" + strings.Replace(envelope, "live_verify: 2026-01-01T00:00:00Z Old ok old",
		"live_verify: "+fixedNow+" Lab ok 5 checks passed", 1) + "\ntail text\n"
	if got := r.read(path); got != want {
		t.Errorf("record:\n%s\nwant:\n%s", got, want)
	}
}

// Rule: the receipt goes into the envelope of the module named, before its closing marker, and a second module's
// envelope is not touched.
func TestTheReceiptGoesIntoTheEnvelopeOfTheModule(t *testing.T) {
	r := newRun(t)
	path := filepath.Join(r.root, "BUILD-STATE.md")
	other := "<!-- build-state.v1 -->\nmodule: Other\ndeployed: no\n<!-- /build-state.v1 -->\n"
	mine := "<!-- build-state.v1 -->\nmodule: MyModule\ndeployed: yes # reached\n<!-- /build-state.v1 -->\n"
	os.WriteFile(path, []byte(other+mine), 0o644)
	if code, _, _ := r.verify(); code != ExitOK {
		t.Fatal("exit not 0")
	}
	want := other + "<!-- build-state.v1 -->\nmodule: MyModule\ndeployed: yes # reached\nlive_verify: " + fixedNow +
		" Lab ok 5 checks passed\n<!-- /build-state.v1 -->\n"
	if got := r.read(path); got != want {
		t.Errorf("record:\n%s\nwant:\n%s", got, want)
	}
}

// Rule: a record that cannot take the receipt (no file, no envelope of the module, two of them) is a WARN naming why,
// the result stays the checks' result, and no file is made.
func TestARecordThatCannotTakeTheReceiptIsAWarning(t *testing.T) {
	for name, text := range map[string]string{
		"no file":       "",
		"no envelope":   "# nothing here\n",
		"two envelopes": envelope + envelope,
	} {
		t.Run(name, func(t *testing.T) {
			r := newRun(t)
			path := filepath.Join(r.root, "BUILD-STATE.md")
			os.Remove(path)
			if name != "no file" {
				os.WriteFile(path, []byte(text), 0o644)
			}
			code, out, errs := r.verify()
			warned := strings.Contains(errs, "verify-live: receipt not written: ")
			if code != ExitOK || !warned || !strings.Contains(out, "verify-live: ok\n") {
				t.Errorf("exit %d\nstdout:\n%s\nstderr:\n%s", code, out, errs)
			}
			if name == "no file" {
				if _, err := os.Stat(path); err == nil {
					t.Error("a record file was made")
				}
			} else if r.read(path) != text {
				t.Error("the record was changed")
			}
		})
	}
}

// Rule: --no-receipt writes nothing; --build-state names another record file.
func TestNoReceiptAndBuildState(t *testing.T) {
	r := newRun(t)
	if code, _, _ := r.verify("--no-receipt"); code != ExitOK || r.receipt() != "" {
		t.Errorf("--no-receipt: exit %d, receipt %q", code, r.receipt())
	}
	own := filepath.Join(t.TempDir(), "state.md")
	os.WriteFile(own, []byte(envelope), 0o644)
	code, _, _ := r.verify("--build-state", own)
	if code != ExitOK || !strings.Contains(r.read(own), "live_verify: "+fixedNow+" Lab ok") {
		t.Errorf("--build-state: exit %d, record:\n%s", code, r.read(own))
	}
	if r.receipt() != "" {
		t.Error("the default record was written although --build-state named another")
	}
}

// Rule: the summary cannot break the field: a # (a comment to every envelope reader) and a newline are replaced.
func TestTheSummaryNeverHoldsAHashOrANewline(t *testing.T) {
	if got := receiptLine("2026-12-14T10:00:00Z", "Lab", false, "types: a#b\nc"); strings.ContainsAny(got, "#\n") {
		t.Errorf("receipt line %q", got)
	}
}

// Rule: the module.xml of a built jar is read as a --module-xml file is.
func TestAJarIsReadForItsModuleXML(t *testing.T) {
	r := newRun(t)
	jar := filepath.Join(t.TempDir(), "MyModule-rt.jar")
	f, _ := os.Create(jar)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("META-INF/module.xml")
	xml, _ := os.ReadFile(verifyFixtures + "/module.xml")
	w.Write(xml)
	zw.Close()
	f.Close()
	abs, _ := filepath.Abs(verifyFixtures)
	code, out, errs := r.do("--module", "MyModule", "--jar", jar, "--spec", abs+"/spec.json",
		"--station", "Lab=https://lab.invalid", "--module-root", r.root)
	if code != ExitOK {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	has(t, "stdout", out, "  PASS module: MyModule-rt 1.2.0 is loaded\n", "  PASS types: 2 of 2 resolve\n")
	if code, _, errs := r.do("--module", "MyModule", "--jar", filepath.Join(t.TempDir(), "gone.jar"),
		"--station", "Lab=https://lab.invalid"); code != ExitUsage || errs == "" {
		t.Errorf("a jar that is not there: exit %d, stderr %q", code, errs)
	}
}

// Rule: the wb and doc parts are never loaded by a station, so they are not looked for.
func TestAWorkbenchPartIsNotExpectedOnTheStation(t *testing.T) {
	r := newRun(t)
	wb := filepath.Join(t.TempDir(), "module.xml")
	os.WriteFile(wb, []byte(`<module name="MyModule" runtimeProfile="wb" vendorVersion="1.2.0">`+
		`<types><type name="Z" class="z.Z"/></types></module>`), 0o644)
	abs, _ := filepath.Abs(verifyFixtures)
	code, out, errs := r.do("--module", "MyModule", "--module-xml", abs+"/module.xml", "--module-xml", wb,
		"--station", "Lab=https://lab.invalid", "--no-receipt")
	if code != ExitOK {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	has(t, "stdout", out, "  PASS module: MyModule-rt 1.2.0 is loaded\n", "MyModule-wb is a workbench part")
}
