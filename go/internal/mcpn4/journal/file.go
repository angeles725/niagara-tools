// Package journal holds the append-only state files of the write tools
// (mcp-n4-kit/mcp_n4/safety.py:156-311): the JSONL file both share, the write-ahead Journal
// with its merged batch views, and the AuditLog. The state dir rules (CheckStateDir,
// LooseFileReason) are package safety's. A file this package creates is private from the start;
// an existing one is never chmodded.
package journal

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
)

// Test seams: how a line is decoded and how a file is flushed to disk.
var (
	loads    = pyjson.Loads
	syncFile = (*os.File).Sync
)

// PermissionError is the PermissionError an append raises on an existing file that is not
// private: it is never written to and never chmodded.
type PermissionError struct{ Msg string }

func (e *PermissionError) Error() string { return e.Msg }

// PyType names the Python exception.
func (e *PermissionError) PyType() string { return "PermissionError" }

// File is _JsonlFile: one JSON object per line in StateDir. Making one touches no file.
type File struct{ StateDir, Path string }

func newFile(stateDir, name string) File {
	return File{StateDir: stateDir, Path: safety.Join(stateDir, name)}
}

func looseText(path, reason string) string {
	return path + " " + reason + ": run `chmod 600 " + path + "` yourself (the server never changes " +
		"the permissions of an existing file)"
}

// CheckPrivate is check_private: a *safety.Error when the file exists and is not private.
func (f File) CheckPrivate() error {
	info, err := os.Stat(f.Path)
	if err != nil {
		return nil // missing: an append creates it private
	}
	if reason := safety.LooseFileReason(info); reason != "" {
		return &safety.Error{Msg: looseText(f.Path, reason)}
	}
	return nil
}

// Append writes json.dumps(entry) and a newline in one write. The state dir is created 0700
// when missing; a new file is created 0600 (O_EXCL), an existing one must already be private.
func (f File) Append(entry *pyjson.Object) error { return f.append(entry, false, false) }

// append is Append; with durable it returns only once the line is on disk, with sealed the line
// carries its checksum (seal.go).
func (f File) append(entry *pyjson.Object, durable, sealed bool) error {
	if err := safety.PrivateDir(f.StateDir); err != nil {
		return err
	}
	fh, err := os.OpenFile(f.Path, os.O_RDWR|os.O_APPEND|os.O_CREATE|os.O_EXCL, 0o600)
	created := err == nil
	if errors.Is(err, fs.ErrExist) {
		if fh, err = os.OpenFile(f.Path, os.O_RDWR|os.O_APPEND, 0); err == nil {
			info, serr := fh.Stat()
			if serr != nil {
				fh.Close()
				return serr
			}
			if reason := safety.LooseFileReason(info); reason != "" {
				fh.Close()
				return &PermissionError{looseText(f.Path, reason)}
			}
		}
	}
	if err != nil {
		return err
	}
	defer fh.Close()
	line, err := pyjson.Marshal(entry, pyjson.Options{})
	if err != nil {
		return err
	}
	if sealed {
		line = seal(line)
	}
	line = append(line, '\n')
	torn, err := endsMidLine(fh)
	if err != nil {
		return err
	}
	if torn { // close it, or it would swallow this record
		line = append([]byte{'\n'}, line...)
	}
	if _, err = fh.Write(line); err != nil || !durable {
		return err
	}
	if err := syncFile(fh); err != nil {
		return err
	}
	if created {
		syncDir(f.StateDir)
		syncDir(filepath.Dir(f.StateDir))
	}
	return nil
}

// endsMidLine is whether the file's last line has no end: a crash or a full disk cut it.
func endsMidLine(fh *os.File) (bool, error) {
	info, err := fh.Stat()
	if err != nil || info.Size() == 0 {
		return false, err
	}
	last := make([]byte, 1)
	if _, err := fh.ReadAt(last, info.Size()-1); err != nil {
		return false, err
	}
	return last[0] != '\n' && last[0] != '\r', nil
}

// syncDir flushes a new file's name to disk. Best effort: not every system can sync a directory.
func syncDir(path string) {
	if dir, err := os.Open(path); err == nil {
		_ = syncFile(dir)
		dir.Close()
	}
}

// AuditLog is the append-only record of every write call: planned, executed or refused.
type AuditLog struct{ File }

// NewAuditLog is AuditLog(state_dir): <state_dir>/audit.jsonl.
func NewAuditLog(stateDir string) *AuditLog { return &AuditLog{newFile(stateDir, "audit.jsonl")} }

// Scan is AuditLog.scan: every JSON object line, and each unreadable line (not UTF-8, or torn)
// as an Unreadable, left out of the entries (issue #466).
func (a *AuditLog) Scan() ([]*pyjson.Object, []Unreadable) {
	var entries []*pyjson.Object
	var bad []Unreadable
	for _, l := range a.lines() {
		if l.entry == nil {
			bad = append(bad, Unreadable{Line: l.n, Reason: l.reason})
			continue
		}
		entries = append(entries, l.entry)
	}
	return entries, bad
}
