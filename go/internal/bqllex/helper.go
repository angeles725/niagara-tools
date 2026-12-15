package bqllex

import (
	"bytes"
	"crypto/sha256"
	_ "embed" // the helper source
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed BqlLexHelper.java
var helperSource string

// helperDir is the cache directory of the compiled helper, keyed by the hash of its source, outside the repository:
// ${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/bql-lex/<hash>.
func helperDir(cacheRoot string) string {
	sum := sha256.Sum256([]byte(helperSource))
	return filepath.Join(cacheRoot, "niagara-tools", "bql-lex", hex.EncodeToString(sum[:])[:16])
}

// ensureHelper compiles the helper into its cache directory unless it is there. The class is built in a scratch
// directory beside it and renamed in, so a run that dies never leaves a half-built entry. --release 8 keeps the
// class loadable on the Java 8 the modules target; a javac that does not know the flag is tried without it.
func ensureHelper(javac, cacheRoot string, cp []string) (string, error) {
	dir := helperDir(cacheRoot)
	if isFile(filepath.Join(dir, "BqlLexHelper.class")) {
		return dir, nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	srcFile := filepath.Join(tmp, "BqlLexHelper.java")
	if err := os.WriteFile(srcFile, []byte(helperSource), 0o644); err != nil {
		return "", err
	}
	var msg string
	for _, flags := range [][]string{{"--release", "8"}, nil} {
		args := append(append([]string{"-proc:none", "-nowarn"}, flags...),
			"-cp", strings.Join(cp, string(os.PathListSeparator)), "-d", tmp, srcFile)
		out, err := exec.Command(javac, args...).CombinedOutput()
		if err == nil {
			break
		}
		msg = strings.TrimSpace(string(out))
		if flags == nil {
			return "", fmt.Errorf("javac could not compile the helper: %s", msg)
		}
	}
	if err := os.Rename(tmp, dir); err != nil && !isFile(filepath.Join(dir, "BqlLexHelper.class")) {
		return "", err
	}
	return dir, nil
}

// lex runs every query through one JVM and returns, per query, "" for OK or the tokenizer's error.
func lex(java, helper string, cp []string, queries []Query) ([]string, error) {
	var in bytes.Buffer
	for _, q := range queries {
		in.WriteString(base64.StdEncoding.EncodeToString([]byte(q.Text)) + "\n")
	}
	full := strings.Join(append([]string{helper}, cp...), string(os.PathListSeparator))
	cmd := exec.Command(java, "-cp", full, "BqlLexHelper")
	var out, errs bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &in, &out, &errs
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("the JVM failed: %v: %s", err, strings.TrimSpace(errs.String()))
	}
	rows := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(queries) == 0 {
		return nil, nil
	}
	if len(rows) != len(queries) {
		return nil, fmt.Errorf("the helper answered %d rows for %d queries: %s",
			len(rows), len(queries), strings.TrimSpace(errs.String()))
	}
	res := make([]string, len(rows))
	for i, r := range rows {
		switch {
		case r == "OK":
		case strings.HasPrefix(r, "FAIL\t"):
			res[i] = strings.TrimPrefix(r, "FAIL\t")
		default:
			return nil, fmt.Errorf("the helper answered %q for query %d", r, i+1)
		}
	}
	return res, nil
}
