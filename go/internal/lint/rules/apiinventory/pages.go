package apiinventory

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/lint"
	"github.com/angeles725/niagara-tools/go/internal/lint/rules/deprecatedapi"
)

type pageIndex struct {
	version string
	names   map[string]bool
}

// A package wildcard identifies no class. A static wildcard still identifies its owner.
func pageClass(name string, static bool) string {
	if !strings.HasPrefix(name, "javax.baja.") {
		return ""
	}
	if static {
		name = name[:strings.LastIndexByte(name, '.')]
	} else if strings.HasSuffix(name, ".*") {
		return ""
	}
	return name
}

// Only the catalog of public class names is pinned. Ignore differences in prose and line endings.
// The digest also rejects partial parses, duplicate entries and indexes for another release.
var pageLink = regexp.MustCompile(`<li><a href="(javax/baja/[A-Za-z0-9_./]+)\.html"`)

func readPageData(path string, limit int64) ([]byte, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	return data, err == nil && int64(len(data)) <= limit
}

func loadPages(path, dir string, c lint.Configured) (*pageIndex, error) {
	version := deprecatedapi.NextVersion(c)
	invalid := fmt.Errorf("api-inventory: cannot verify --next-pages against Niagara %s\n", version)
	pin, ok := readPageData(filepath.Join(dir, version+".pages.sha256"), 128)
	if !ok || version == "" {
		return nil, invalid
	}
	data, ok := readPageData(path, 4<<20) // the supported indexes are under 400 KiB
	if !ok {
		return nil, invalid
	}
	index := &pageIndex{version, make(map[string]bool)}
	var names []string
	for _, match := range pageLink.FindAllSubmatch(data, -1) {
		name := strings.ReplaceAll(string(match[1]), "/", ".")
		names = append(names, name)
		index.names[name] = true
	}
	sort.Strings(names)
	digest := sha256.Sum256([]byte(strings.Join(names, "\n") + "\n"))
	if len(names) == 0 || len(index.names) != len(names) || fmt.Sprintf("%x", digest) != strings.TrimSpace(string(pin)) {
		return nil, invalid
	}
	return index, nil
}

func (p *pageIndex) findings(scans []fileScan) []lint.Finding {
	const check = "api-no-page-in-next"
	var out []lint.Finding
	checked := 0
	for _, s := range scans {
		for _, im := range s.classes {
			checked++
			if !p.names[im.name] {
				out = append(out, lint.Finding{Check: check, Severity: lint.Advisory, Path: s.path, Line: im.line,
					Msg: im.name + " has no entry in the Niagara " + p.version + " bajadoc index"})
			}
		}
	}
	return append(out, lint.Finding{Check: check, Severity: lint.Info,
		Msg: fmt.Sprintf("checked %d javax.baja imports against Niagara %s", checked, p.version)})
}
