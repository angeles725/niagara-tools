package reportmodule

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// sharedTree writes a toolbelt whose eslint/package-lock.json holds lock, and a cache directory with the shared
// install of that lock when install is set.
func sharedTree(t *testing.T, lock string, install bool) (r *report, bin string) {
	t.Helper()
	tb, cache := filepath.Join(t.TempDir(), "toolbelt"), t.TempDir()
	if err := os.MkdirAll(tb+"/eslint", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tb+"/eslint/package-lock.json", []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(lock)))
	bin = filepath.Join(cache, "niagara-tools", "eslint", key, "node_modules", ".bin", "eslint")
	if install {
		if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"XDG_CACHE_HOME": cache}
	return &report{x: runner{tb: tb}, getenv: func(k string) string { return env[k] }}, bin
}

func TestSharedESLintIsKeyedByTheLockFileHash(t *testing.T) {
	t.Parallel()
	r, want := sharedTree(t, `{"lockfileVersion":3}`, true)
	if got := r.sharedESLint(); got != want {
		t.Errorf("sharedESLint = %q, want %q", got, want)
	}
	// the same cache, another lock file: another directory, so no install
	if err := os.WriteFile(r.x.tb+"/eslint/package-lock.json", []byte(`{"lockfileVersion":4}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := r.sharedESLint(); got != "" {
		t.Errorf("a changed lock file still found %q", got)
	}
}

func TestSharedESLintIsEmptyWithoutAnInstallOrALockFile(t *testing.T) {
	t.Parallel()
	r, _ := sharedTree(t, "{}", false)
	if got := r.sharedESLint(); got != "" {
		t.Errorf("no install: sharedESLint = %q", got)
	}
	r.x.tb = t.TempDir()
	if got := r.sharedESLint(); got != "" {
		t.Errorf("no lock file: sharedESLint = %q", got)
	}
}
