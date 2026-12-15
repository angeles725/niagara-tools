package kitdoctor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/niagaraversion"
)

// checkInstalls finds Niagara installations the way check-target-version reads one: an installation is a
// directory whose modules/baja.jar names its vendorVersion. The candidates are the named homes
// (--niagara-home, $NIAGARA_HOME) and every subdirectory of each search root; a candidate that is no
// installation is skipped.
func checkInstalls(h Host) Row {
	const id, name = "niagara-installs", "Niagara installs found"
	seen := map[string]bool{}
	var found []string
	unreadable := 0
	try := func(dir string) {
		version, root, err := niagaraversion.InstallVersion(dir)
		switch {
		case errors.Is(err, niagaraversion.ErrNotInstallation):
		case err != nil:
			unreadable++
		case !seen[root]:
			seen[root] = true
			found = append(found, fmt.Sprintf("%s (%s)", filepath.Base(root), version))
		}
	}
	for _, d := range h.Homes {
		try(d)
	}
	for _, root := range h.Roots {
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			if e.IsDir() {
				try(filepath.Join(root, e.Name()))
			}
		}
	}
	if len(found) == 0 {
		where := append(append([]string{}, h.Homes...), h.Roots...)
		return Row{ID: id, Check: name, Status: Fail,
			Detail: clean("no Niagara installation found in: " + strings.Join(where, ", ")),
			Fix:    "install Niagara 4, then set NIAGARA_HOME to it or pass --niagara-home <dir> / --niagara-root <dir>"}
	}
	detail := fmt.Sprintf("%d found: %s", len(found), strings.Join(found, ", "))
	if unreadable > 0 {
		detail += fmt.Sprintf(" (%d skipped: baja.jar without a readable vendorVersion)", unreadable)
	}
	return Row{ID: id, Check: name, Status: Pass, Detail: clean(detail)}
}
