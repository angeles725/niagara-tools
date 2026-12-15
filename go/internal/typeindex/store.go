package typeindex

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ErrNotAvailable is the one answer for a missing index: a lint prints it and exits with ExitNoIndex, never a pass.
var ErrNotAvailable = errors.New("type index not available, run type-index")

// ExitNoIndex is the exit status of a command that needs an index and found none.
const ExitNoIndex = 4

// Dir is the directory of the index files: $NIAGARA_TYPEINDEX_DIR, else
// ${XDG_CACHE_HOME:-$HOME/.cache}/niagara-tools/typeindex (the cache root go-tool.sh uses), outside every repository.
// "" when none can be named.
func Dir(getenv func(string) string) string {
	if d := getenv("NIAGARA_TYPEINDEX_DIR"); d != "" {
		return d
	}
	root := getenv("XDG_CACHE_HOME")
	if root == "" {
		if h := getenv("HOME"); h != "" {
			root = filepath.Join(h, ".cache")
		}
	}
	if root == "" {
		return ""
	}
	return filepath.Join(root, "niagara-tools", "typeindex")
}

// Save writes x as <dir>/<version>.json (the directory is created) and returns the path.
func Save(dir string, x *Index) (string, error) {
	if x.Version == "" || strings.ContainsAny(x.Version, `/\`) {
		return "", fmt.Errorf("cannot name an index file for version %q", x.Version)
	}
	data, err := json.MarshalIndent(x, "", " ")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, x.Version+".json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return "", err
	}
	return path, os.Rename(tmp, path)
}

// Open reads the index of a version: the file <dir>/<version>.json, or, for a prefix of whole components ("4.15"),
// the greatest indexed version it starts. No file is ErrNotAvailable; a file that cannot be read or parsed is an
// error that names it.
func Open(dir, version string) (*Index, error) {
	if dir == "" || version == "" || strings.ContainsAny(version, `/\`) || strings.HasPrefix(version, ".") {
		return nil, ErrNotAvailable
	}
	names, err := os.ReadDir(dir)
	if err != nil {
		return nil, ErrNotAvailable
	}
	var hits []string
	for _, e := range names {
		v := strings.TrimSuffix(e.Name(), ".json")
		if v != e.Name() && (v == version || strings.HasPrefix(v, version+".")) {
			hits = append(hits, v)
		}
	}
	if len(hits) == 0 {
		return nil, ErrNotAvailable
	}
	sort.Slice(hits, func(i, j int) bool { return newer(hits[i], hits[j]) })
	return load(filepath.Join(dir, hits[0]+".json"))
}

func load(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var x Index
	if err := json.Unmarshal(data, &x); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	sortKeys(x.Lexicon) // HasKey searches sorted names; a hand-written index need not be sorted
	return &x, nil
}

// newer orders dotted versions by number, component by component.
func newer(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, ex := strconv.Atoi(as[i])
		y, ey := strconv.Atoi(bs[i])
		if ex != nil || ey != nil {
			if as[i] != bs[i] {
				return as[i] > bs[i]
			}
			continue
		}
		if x != y {
			return x > y
		}
	}
	return len(as) > len(bs)
}
