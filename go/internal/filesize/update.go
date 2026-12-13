package filesize

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// UpdateIfRequested runs Update only when request, the value of UpdateEnv read by the caller, is exactly "1";
// otherwise it reads and writes nothing.
func UpdateIfRequested(request, root, debtPath string) (bool, error) {
	if request != "1" {
		return false, nil
	}
	return Update(root, debtPath)
}

// Update rewrites the debt file at debtPath so it only ever goes down: it lowers a recorded count to the current
// count when the file shrank and is still over SoftLimit, and deletes the line of a file at SoftLimit or less or
// that is not a production file. It never raises a count and never adds an entry; comments, blank lines, malformed
// lines and order are kept. It reports whether the file was rewritten, and writes nothing when nothing changes. A
// file that moved keeps its line: change the path by hand first.
func Update(root, debtPath string) (bool, error) {
	files, _, err := scanProduction(root)
	if err != nil {
		return false, err
	}
	return updateDebt(files, debtPath)
}

// updateDebt is Update over the measured files of a scope.
func updateDebt(files map[string]int, debtPath string) (bool, error) {
	data, err := os.ReadFile(debtPath)
	if err != nil {
		return false, fmt.Errorf("filesize: cannot read debt file: %w", err)
	}
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		e, isEntry, problem := parseLine(line)
		if !isEntry || problem != "" {
			out = append(out, line)
			continue
		}
		n, isProd := files[e.Path]
		if !isProd || n <= SoftLimit {
			continue // the line is deleted
		}
		if n < e.Lines {
			line = fmt.Sprintf("%s %d %s %s", e.Path, n, e.Kind, e.Reason)
		}
		out = append(out, line)
	}
	next := []byte(strings.Join(out, "\n"))
	if bytes.Equal(next, data) {
		return false, nil
	}
	if err := writeAtomic(debtPath, next); err != nil {
		return false, err
	}
	return true, nil
}

// writeAtomic replaces path via a temp file in the same directory, keeping the original mode.
func writeAtomic(path string, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".modularity-debt-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once the rename below has succeeded
	_, werr := tmp.Write(data)
	merr := tmp.Chmod(info.Mode().Perm())
	if err := errors.Join(werr, merr, tmp.Close()); err != nil {
		return fmt.Errorf("filesize: cannot write debt file: %w", err)
	}
	return os.Rename(tmp.Name(), path)
}
