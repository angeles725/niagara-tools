package distmanifest

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

// entry is one zip member a test writes under exactly this name (archive/zip does not clean it).
type entry struct{ name, body string }

// synthManifest is a hand-written manifest in the shape the code writes (see the header of manifest.go).
// Every value is made up; passwordHash and the validator carry marker text so a test can prove they never print.
const synthManifest = `<?xml version="1.0"?>
<dist name="backupdist" vendor="Tridium" version="0" hostId="Syn-1" licenseMode="Perpetual" noRunningApp="true" reboot="true"
  reversibleEncodingValidator="SYNTHETIC-VALIDATOR" reversibleEncodingIterationCount="1000" reversibleEncodingSalt="00ff">
  <fileHandling><dir name="~stations" clean="true"/><dir name="!lib" replace="always"/><file name="a"/><remove name="b"/></fileHandling>
  <dependencies>
    <os name="syn-os" vendor="Tridium" vendorVersion="10.0" rel="exact"/>
    <arch name="syn-arch"/>
    <nre name="syn-nre" vendorVersion="4.14.0.162" rel="exact"/>
    <vm name="syn-vm" vendorVersion="11.0.1" rel="exact"/>
    <brand name="syn-brand"/>
    <dependency name="alpha" vendorVersion="4.14.0.162" rel="exact"/>
    <dependency name="beta" version="4.14.0.162" rel="minimum"/>
    <part name="syn-part" version="1" installable="true"/>
  </dependencies>
  <platformUsers adminGroup="G"><user name="u1" passwordHash="SYNTHETIC-HASH-1"/><user name="u2" passwordHash="SYNTHETIC-HASH-2"/></platformUsers>
</dist>`

// writeDist writes a zip of entries, in order, under a fresh temp directory and returns its path.
func writeDist(t *testing.T, entries ...entry) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.dist")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

// writeFile writes body to a fresh temp file and returns its path.
func writeFile(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}
