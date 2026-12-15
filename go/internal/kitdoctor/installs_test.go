package kitdoctor

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// install makes <dir>/modules/baja.jar the way a Niagara installation ships it.
func install(t *testing.T, dir, version string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "modules", "baja.jar"))
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	e, _ := w.Create("META-INF/module.xml")
	xml := `<module name="baja" vendor="Tridium" vendorVersion="` + version + `" nre="true">` + "\n</module>\n"
	_, _ = e.Write([]byte(xml))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	return dir
}

func TestInstallsFoundByHomeAndByRootScan(t *testing.T) {
	base := t.TempDir()
	install(t, filepath.Join(base, "scan", "Niagara-4.15.6.20"), "4.15.6.20")
	install(t, filepath.Join(base, "scan", "Niagara-4.14.0.162"), "4.14.0.162")
	if err := os.MkdirAll(filepath.Join(base, "scan", "backups"), 0o755); err != nil {
		t.Fatal(err)
	}
	extra := install(t, filepath.Join(base, "x"), "4.13.2.18")
	h := Host{Roots: []string{filepath.Join(base, "scan")}, Homes: []string{extra}}
	r := checkInstalls(h)
	if r.Status != Pass || !has(r.Detail, "3 found", "4.15.6.20", "4.14.0.162", "4.13.2.18") {
		t.Errorf("row = %+v", r)
	}
}

func TestInstallsFailWhenNoneAndNameTheFix(t *testing.T) {
	base := t.TempDir()
	h := Host{Roots: []string{filepath.Join(base, "missing")}, Homes: []string{filepath.Join(base, "not-an-install")}}
	r := checkInstalls(h)
	if r.Status != Fail || !has(r.Detail, "no Niagara installation") || !has(r.Fix, "NIAGARA_HOME", "--niagara-home") {
		t.Errorf("row = %+v", r)
	}
}

func TestInstallsCountsAHomeListedTwiceOnce(t *testing.T) {
	d := install(t, filepath.Join(t.TempDir(), "n"), "4.15.6.20")
	r := checkInstalls(Host{Homes: []string{d, d + "/"}, Roots: []string{filepath.Dir(d)}})
	if r.Status != Pass || !has(r.Detail, "1 found") {
		t.Errorf("row = %+v", r)
	}
}
