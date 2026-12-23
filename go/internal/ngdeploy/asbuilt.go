package ngdeploy

import (
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/angeles725/niagara-tools/go/internal/fsutil"
)

// Only the bytes the build left are installed: a second run of the module, or anything else, may write over
// build/libs while the checks read it.

// noteBuilt takes the digest of each jar of build/libs as soon as gradle returns.
func (d *deploy) noteBuilt() {
	d.built = map[string]digest{}
	for _, jar := range d.builtJars() {
		if sum, err := fileDigest(jar); err == nil {
			d.built[basename(jar)] = sum
		}
	}
}

// asBuilt reports whether path holds the bytes of the jar of that name as the build left it.
func (d *deploy) asBuilt(name, path string) bool {
	sum, err := fileDigest(path)
	want, noted := d.built[name]
	return err == nil && noted && sum == want
}

// checkBuilt refuses, after the gate and before the backup, a jar of build/libs that changed since the build.
// One this user may no longer read is left to cp, which says why.
func (d *deploy) checkBuilt() int {
	for _, jar := range d.builtJars() {
		if _, err := fileDigest(jar); !errors.Is(err, fs.ErrPermission) && !d.asBuilt(basename(jar), jar) {
			return d.fail(ExitCopy, msgNotBuilt, basename(jar), jar)
		}
	}
	return proceed
}

func fileDigest(path string) (sum digest, err error) {
	file, err := os.Open(path)
	if err != nil {
		return sum, err
	}
	defer file.Close()
	h := sha256.New()
	_, err = io.Copy(h, file)
	return digest(h.Sum(nil)), err
}

// builtRoot is the module root gradle builds from the working directory: as gradle finds it, the first one
// up from it that holds a settings file; "" when there is none.
func builtRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for ; ; dir = filepath.Dir(dir) {
		if fsutil.IsFile(dir+"/settings.gradle.kts") || fsutil.IsFile(dir+"/settings.gradle") {
			return dir
		}
		if dir == filepath.Dir(dir) {
			return ""
		}
	}
}
