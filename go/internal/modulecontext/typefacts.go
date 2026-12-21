package modulecontext

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/buildstatefields"
	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/indexed"
	"github.com/angeles725/niagara-tools/go/internal/typeindex"
)

const (
	notVerified = "type facts: not verified: "
	buildIndex  = "build-n4-module-kit/toolbelt/type-index.sh build --niagara-home <niagara-home> " +
		"(add --source <docSource-dir> for defaults)"
)

// typeFacts is the types section of req.Module: the framework types it names, with their slots from the index of the
// niagara_target it records. Anything that keeps it from being built is one "not verified" line.
func typeFacts(req Request) []string {
	version, err := targetVersion(req.Module)
	switch {
	case err != nil:
		return []string{notVerified + "BUILD-STATE.md: " + err.Error()}
	case version == "":
		return []string{notVerified + "the module records no target Niagara version " +
			"(niagara_target in its BUILD-STATE.md)"}
	}
	x, err := typeindex.Open(req.IndexDir, version)
	if err != nil {
		why := "no type index for Niagara " + version + indexedVersions(req.IndexDir)
		if !errors.Is(err, typeindex.ErrNotAvailable) {
			why = "the type index for Niagara " + version + " cannot be read"
		}
		return []string{notVerified + why + "; build it: " + buildIndex}
	}
	uses, err := typeUses(req.Module, x)
	switch {
	case errors.Is(err, lint.ErrEmptyRoot):
		return []string{notVerified + "no Java, script or module-include.xml under the module root"}
	case err != nil:
		return []string{notVerified + err.Error()}
	}
	return renderTypes(x, version, uses)
}

// targetVersion is the niagara_target <root>/BUILD-STATE.md records for the module (named as its directory or as
// its parts), "" when it records none.
func targetVersion(root string) (string, error) {
	text, err := os.ReadFile(filepath.Join(root, "BUILD-STATE.md"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	var parts []string
	for name := range indexed.ReadOwn(root).Types {
		parts = append(parts, name)
	}
	slices.Sort(parts)
	for _, name := range append([]string{filepath.Base(abs)}, parts...) {
		target, err := buildstatefields.ModuleTarget(string(text), name)
		if err != nil || target.Version != "" {
			return target.Version, err
		}
	}
	return "", nil
}

// indexedVersions names the versions dir does hold, "" when none.
func indexedVersions(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if dir == "" || len(files) == 0 {
		return ""
	}
	for i, f := range files {
		files[i] = strings.TrimSuffix(filepath.Base(f), ".json")
	}
	return " (indexed: " + strings.Join(files, ", ") + ")"
}
