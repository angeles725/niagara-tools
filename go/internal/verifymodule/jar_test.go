package verifymodule

import (
	"archive/zip"
	"bytes"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTextAbsentEntry: an entry the jar does not hold reads as "" (unzip -p … || true), never a nil dereference.
func TestTextAbsentEntry(t *testing.T) {
	j := &jarFile{}
	if got, err := j.text("module.palette"); got != "" || err != nil {
		t.Errorf(`text(absent) = %q, want ""`, got)
	}
}

// TestBadCRCClass (#1817): a class entry whose bytes do not match its CRC does not pass the bytecode row,
// though its header reads as Java 8.
func TestBadCRCClass(t *testing.T) {
	class := []byte("\xca\xfe\xba\xbe\x00\x00\x00\x34 the rest of the class")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	mx, _ := zw.Create("META-INF/module.xml")
	mx.Write([]byte("<module><types/></module>"))
	w, _ := zw.CreateRaw(&zip.FileHeader{Name: "a/B.class", Method: zip.Store, CRC32: crc32.ChecksumIEEE(class) + 1,
		CompressedSize64: uint64(len(class)), UncompressedSize64: uint64(len(class))})
	w.Write(class)
	zw.Close()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Foo-rt.jar"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runMain(dir, "@DIR@/Foo-rt.jar")
	want := "FAIL  bytecode   @DIR@/Foo-rt.jar  1 of 1 classes not major 52 (expected Java 8); first: a/B.class unreadable (checksum error)\n"
	if code != 1 || !strings.Contains(out, want) {
		t.Errorf("exit %d, want 1 and %q in\n%s", code, want, out)
	}
}
