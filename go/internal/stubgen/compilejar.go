package stubgen

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/angeles725/niagara-tools/go/internal/stubcompile"
)

// compileJar compiles the stubs into <out>/stubs.jar with the Java 8 flags. It is best effort: the install's
// libraries are on the class path, but a signature naming a type nobody ships fails the compile. The gate does
// not need the jar (it reads the sources through -sourcepath); the jar is for tools that want a class path.
func compileJar(o Options) error {
	javac := o.Javac
	if javac == "" {
		javac = "javac"
	}
	flags, err := stubcompile.ReleaseFlags(javac)
	if err != nil {
		return err
	}
	var files []string
	_ = filepath.WalkDir(filepath.Join(o.Out, "src"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".java") {
			files = append(files, p)
		}
		return nil
	})
	classes, err := os.MkdirTemp("", "stub-classes")
	if err != nil {
		return err
	}
	defer os.RemoveAll(classes)
	if err := os.Mkdir(classes+"/out", 0o755); err != nil { // JDK 8's javac does not create the -d directory
		return err
	}
	list := filepath.Join(classes, "files.txt")
	if err := os.WriteFile(list, []byte(strings.Join(files, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	cp, _ := os.ReadFile(filepath.Join(o.Out, "classpath.txt"))
	args := append(flags, "-proc:none", "-nowarn", "-Xmaxerrs", "100000", "-d", classes+"/out")
	if c := strings.Join(strings.Fields(string(cp)), string(os.PathListSeparator)); c != "" {
		args = append(args, "-cp", c)
	}
	if out, err := exec.Command(javac, append(args, "@"+list)...).CombinedOutput(); err != nil {
		return fmt.Errorf("javac over the stubs failed (the stubs are written; the gate does not need the jar):\n%s",
			tail(string(out)))
	}
	return zipDir(classes+"/out", filepath.Join(o.Out, "stubs.jar"))
}

func tail(s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) > 30 {
		lines = lines[len(lines)-30:]
	}
	return strings.Join(lines, "\n")
}

func zipDir(dir, jar string) error {
	f, err := os.Create(jar)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
	if err != nil {
		return err
	}
	return zw.Close()
}
