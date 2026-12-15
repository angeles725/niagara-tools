package fsutil

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// tree makes a directory, a regular file, a link to each, a dangling link and the name of a missing path.
func tree(t *testing.T) map[string]string {
	t.Helper()
	root := t.TempDir()
	p := map[string]string{
		"dir":      filepath.Join(root, "dir"),
		"file":     filepath.Join(root, "file"),
		"dirlink":  filepath.Join(root, "dirlink"),
		"filelink": filepath.Join(root, "filelink"),
		"dangling": filepath.Join(root, "dangling"),
		"missing":  filepath.Join(root, "missing"),
	}
	if err := os.Mkdir(p["dir"], 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p["file"], []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"dirlink": "dir", "filelink": "file", "dangling": "nowhere"} {
		if err := os.Symlink(target, p[link]); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestIsDirFollowsSymlinksAndIsFalseWhenItCannotLook(t *testing.T) {
	p := tree(t)
	want := map[string]bool{
		"dir": true, "dirlink": true, "file": false, "filelink": false, "dangling": false, "missing": false,
	}
	for name, w := range want {
		if got := IsDir(p[name]); got != w {
			t.Errorf("IsDir(%s) = %v, want %v", name, got, w)
		}
	}
	if IsDir("") {
		t.Error(`IsDir("") = true`)
	}
}

func TestIsFileIsARegularFileSymlinksFollowed(t *testing.T) {
	p := tree(t)
	want := map[string]bool{
		"file": true, "filelink": true, "dir": false, "dirlink": false, "dangling": false, "missing": false,
	}
	for name, w := range want {
		if got := IsFile(p[name]); got != w {
			t.Errorf("IsFile(%s) = %v, want %v", name, got, w)
		}
	}
}

func TestExistsCountsDirectoriesAndFollowsSymlinks(t *testing.T) {
	p := tree(t)
	want := map[string]bool{
		"file": true, "filelink": true, "dir": true, "dirlink": true, "dangling": false, "missing": false,
	}
	for name, w := range want {
		if got := Exists(p[name]); got != w {
			t.Errorf("Exists(%s) = %v, want %v", name, got, w)
		}
	}
}

func TestCopyFileWritesTheBytesAndReturnsTheirCount(t *testing.T) {
	p := tree(t)
	dst := filepath.Join(filepath.Dir(p["file"]), "copy")
	n, err := CopyFile(p["file"], dst, 0o640)
	if err != nil || n != 4 {
		t.Fatalf("CopyFile = %d, %v; want 4, nil", n, err)
	}
	if b, err := os.ReadFile(dst); err != nil || string(b) != "data" {
		t.Errorf("copy holds %q, %v", b, err)
	}
	st, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o600 != 0o600 {
		t.Errorf("mode %v lacks owner read and write", st.Mode().Perm())
	}
}

func TestCopyFileNeverOverwritesAnExistingDestination(t *testing.T) {
	p := tree(t)
	dst := filepath.Join(filepath.Dir(p["file"]), "taken")
	if err := os.WriteFile(dst, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := CopyFile(p["file"], dst, 0o644)
	if !errors.Is(err, fs.ErrExist) || n != 0 {
		t.Fatalf("CopyFile = %d, %v; want 0 and fs.ErrExist", n, err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "mine" {
		t.Errorf("destination now holds %q", b)
	}
}

func TestCopyFileOfAMissingSourceCreatesNothing(t *testing.T) {
	p := tree(t)
	dst := filepath.Join(filepath.Dir(p["file"]), "never")
	n, err := CopyFile(p["missing"], dst, 0o644)
	if !errors.Is(err, fs.ErrNotExist) || n != 0 {
		t.Fatalf("CopyFile = %d, %v; want 0 and fs.ErrNotExist", n, err)
	}
	if Exists(dst) {
		t.Error("destination was created")
	}
}
