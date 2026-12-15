package stubgen

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/stubcompile"
)

// javac runs the compiler with the Java 8 flags; a host without javac fails the test (the stub tests need it).
func javac(t *testing.T, args ...string) string {
	t.Helper()
	flags, err := stubcompile.ReleaseFlags("javac")
	if err != nil {
		t.Fatalf("javac is required: %v", err)
	}
	out, err := exec.Command("javac", append(flags, args...)...).CombinedOutput()
	if err != nil {
		return "FAILED\n" + string(out)
	}
	return string(out)
}

// writeTree writes each path of files (relative to dir) with its text.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// fakeInstall compiles sources into <install>/modules/<jar>.jar for every entry of jars (jar name -> sources).
func fakeInstall(t *testing.T, jars map[string]map[string]string) string {
	t.Helper()
	install := t.TempDir()
	for name, srcs := range jars {
		sourceJar(t, filepath.Join(install, "modules", name+".jar"), srcs)
	}
	return install
}

// sourceJar compiles srcs (path -> text) into the jar at path.
func sourceJar(t *testing.T, jar string, srcs map[string]string) {
	t.Helper()
	src, classes := t.TempDir(), t.TempDir()
	writeTree(t, src, srcs)
	var files []string
	for f := range srcs {
		files = append(files, filepath.Join(src, f))
	}
	if out := javac(t, append([]string{"-proc:none", "-d", classes}, files...)...); strings.HasPrefix(out, "FAILED") {
		t.Fatalf("fixture does not compile:\n%s", out)
	}
	writeJar(t, jar, classes)
}

func writeJar(t *testing.T, jar, classes string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(jar), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(jar)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	_ = filepath.Walk(classes, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(classes, p)
		w, _ := zw.Create(filepath.ToSlash(rel))
		b, _ := os.ReadFile(p)
		_, err = w.Write(b)
		return err
	})
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("expected %s: %v", p, err)
	}
	return string(b)
}
