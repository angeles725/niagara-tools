package kitstate

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/atomicfile"
	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
)

// applyField is for trusted, hand-kept module files. The exclusive lock
// serializes set-field writers, not editors or other tools. Recheck the
// snapshot under the lock rather than overwriting another writer's change.
func applyField(path string, original os.FileInfo, text, field, old, value string) error {
	lock := path + ".lock"
	f, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if os.IsExist(err) {
		return errors.New("kit-state: BUILD-STATE.md.lock exists; check for an active writer")
	}
	if err != nil {
		return errors.New("kit-state: set-field cannot update module BUILD-STATE.md")
	}
	ok := f.Close() == nil && updateLocked(path, original, text, field, old, value)
	if err := os.Remove(lock); err != nil {
		if ok {
			return errors.New("kit-state: value saved but cannot remove BUILD-STATE.md.lock")
		}
		return errors.New("kit-state: update failed and cannot remove BUILD-STATE.md.lock")
	}
	if !ok {
		return errors.New("kit-state: set-field cannot update module BUILD-STATE.md")
	}
	return nil
}

func updateLocked(path string, original os.FileInfo, text, field, old, value string) bool {
	info, err := os.Lstat(path)
	if err != nil || !os.SameFile(info, original) || (old != value && info.Mode().Perm()&0o222 == 0) {
		return false
	}
	// Rename needs directory permissions, so also require permission to edit
	// the ledger itself. Do not create or truncate it here.
	flags := os.O_RDONLY
	if old != value {
		flags = os.O_RDWR
	}
	ledger, err := os.OpenFile(path, flags, 0)
	if err != nil {
		return false
	}
	current, err := ledger.Stat()
	if err != nil || !os.SameFile(current, original) {
		ledger.Close()
		return false
	}
	data, err := io.ReadAll(ledger)
	if ledger.Close() != nil || err != nil || string(data) != text {
		return false
	}
	if old == value {
		return true
	}
	updated := spliceValue(text, field, old, value)
	if actual, ok := buildstatefields.PreviewTargetValue(updated, field); !ok || actual != value {
		return false
	}
	return atomicfile.Write(path, []byte(updated)) == nil
}

// spliceValue receives one validated envelope. Work on the original bytes:
// only the literal value changes, never a matching line outside the envelope,
// a trailing comment, the BOM, or a line ending. Missing envelope returns
// empty text, which must fail validation before any replacement.
func spliceValue(text, field, old, value string) string {
	inside := false
	for offset := 0; offset < len(text); {
		line, _, _ := strings.Cut(text[offset:], "\n")
		content := strings.TrimSuffix(line, "\r")
		switch {
		case strings.TrimPrefix(content, "\ufeff") == buildstatefields.OpenMarker:
			inside = true
		case inside && content == buildstatefields.CloseMarker:
			ending := "\n"
			if strings.HasSuffix(text[:offset], "\r\n") {
				ending = "\r\n"
			}
			return text[:offset] + field + ": " + value + ending + text[offset:]
		case inside && strings.HasPrefix(content, field+":"):
			return text[:offset] + strings.Replace(line, old, value, 1) + text[offset+len(line):]
		}
		offset += len(line) + 1
	}
	return ""
}
