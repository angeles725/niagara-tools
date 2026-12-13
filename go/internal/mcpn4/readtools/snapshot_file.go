package readtools

import (
	"os"

	"github.com/angeles725/niagara-tools/go/internal/mcpn4/pyjson"
	"github.com/angeles725/niagara-tools/go/internal/mcpn4/safety"
)

// The named snapshot files <state-dir>/snapshots/<name>.json that n4_behavior_snapshot and
// n4_health_snapshot share: one name rule, one overwrite rule (a taken name is refused), one
// file mode (0600). A file says which tool wrote it in its format field, and the other tool's
// diff refuses it.

// saveSnapshotFile writes o as the new file of snapshot name and returns its path.
func (t *Tools) saveSnapshotFile(name string, o *pyjson.Object) (string, error) {
	path, err := t.outputPath(name+".json", snapshotSubdir, snapshotFile, "(the snapshot name) ")
	if err != nil {
		return "", err
	}
	data, err := pyjson.Marshal(o, pyjson.Options{})
	if err != nil {
		return "", err
	}
	if err := writePrivate(path, func(f *os.File) error { _, err := f.Write(data); return err }); err != nil {
		return "", writeFailed(path, err)
	}
	return path, nil
}

// loadSnapshotFile reads the snapshot called name and returns its object when it holds the
// format; a missing or foreign file is a ToolError that names tool as what takes the snapshot.
func (t *Tools) loadSnapshotFile(name, format, tool string) (*pyjson.Object, error) {
	if !snapshotName.MatchString(name) {
		return nil, toolError("snapshot name must be letters, digits, '_' or '-' (up to 80), got %s", pyjson.StrRepr(name))
	}
	path := safety.Join(t.stateDir(), snapshotSubdir, name+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, toolError("no snapshot %s (%s): take it first with %s", pyjson.StrRepr(name), path, tool)
	}
	v, err := pyjson.Unmarshal(data)
	o, ok := v.(*pyjson.Object)
	if err != nil || !ok || lookup(o, "format") != format {
		return nil, toolError("%s is not a %s file", path, format)
	}
	return o, nil
}
