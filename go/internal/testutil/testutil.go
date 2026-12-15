// Package testutil holds the helpers the Go tests of this module each used to define for themselves: the
// must/write/read fixture helpers (#1567 F5). A failure stops the calling test through t.Fatal.
package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// Must fails the test when err is not nil.
func Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Mkdir creates dir and its parents.
func Mkdir(t testing.TB, dir string) {
	t.Helper()
	Must(t, os.MkdirAll(dir, 0o755))
}

// WriteFile creates path, and the directories above it, with text (mode 0644).
func WriteFile(t testing.TB, path, text string) {
	t.Helper()
	Must(t, fsutil.WriteFile(path, text))
}

// WriteIn is WriteFile of rel under dir.
func WriteIn(t testing.TB, dir, rel, text string) {
	t.Helper()
	WriteFile(t, filepath.Join(dir, rel), text)
}

// WriteTree writes every file of the map (path relative to root -> text).
func WriteTree(t testing.TB, root string, files map[string]string) {
	t.Helper()
	for rel, text := range files {
		WriteIn(t, root, rel, text)
	}
}

// ReadBytes reads path.
func ReadBytes(t testing.TB, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	Must(t, err)
	return data
}

// ReadFile reads path as text.
func ReadFile(t testing.TB, path string) string {
	t.Helper()
	return string(ReadBytes(t, path))
}
