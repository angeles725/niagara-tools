package stubgen

import (
	"archive/zip"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// installJars returns the jars to stub: modules/*.jar, then the Tridium jars of bin/ext (nre.jar holds javax.baja.nre,
// the annotations every module uses); and the other bin/ext jars, the libraries the stubs' signatures refer to.
func installJars(install string) (stub, libs []string, err error) {
	stub, _ = filepath.Glob(filepath.Join(install, "modules", "*.jar"))
	if len(stub) == 0 {
		return nil, nil, fmt.Errorf("no modules/*.jar under %s", install)
	}
	sort.Strings(stub)
	ext, _ := filepath.Glob(filepath.Join(install, "bin", "ext", "*.jar"))
	sort.Strings(ext)
	for _, j := range ext {
		if holdsTridium(j) {
			stub = append(stub, j)
		} else {
			libs = append(libs, j)
		}
	}
	return stub, libs, nil
}

// holdsTridium reports whether a jar has a class of the Niagara API (javax.baja or com.tridium).
func holdsTridium(jar string) bool {
	zr, err := zip.OpenReader(jar)
	if err != nil {
		return false
	}
	defer zr.Close()
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "javax/baja/") || strings.HasPrefix(f.Name, "com/tridium/") {
			return true
		}
	}
	return false
}
