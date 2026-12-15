// Package stubgen writes signature-only Java stubs of a Niagara install: the public and protected signatures,
// constants and annotations of every class in modules/*.jar, read from the class files, with every body throwing.
// It reads no code and the stubs hold none; they are generated into a cache directory, never committed (Tridium's
// jars are not redistributable).
package stubgen

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Options say where the install is and where the stubs go.
type Options struct {
	Install string // the Niagara install root (holds modules/)
	Out     string // the stubs directory: src/, classpath.txt and manifest.txt are written there
	Compile bool   // also compile src into stubs.jar
	Javac   string // the javac to compile with ("javac" when empty)
}

// Result counts what Generate wrote.
type Result struct {
	Jars, Classes, Written, Duplicates int
}

// manifestHead marks a directory stub-gen wrote, so a rerun may replace its src and nothing else.
const manifestHead = "stub-gen: signature-only stubs, generated, never committed\n"

// Generate reads every jar of <install>/modules, writes the stubs and reports the counts.
func Generate(o Options) (Result, error) {
	var res Result
	jars, libs, err := installJars(o.Install)
	if err != nil {
		return res, err
	}
	ix, order := index{}, []string(nil)
	loaded, err := loadAll(jars)
	if err != nil {
		return res, err
	}
	for _, classes := range loaded {
		res.Jars++
		for _, c := range classes {
			if ix[c.Name] != nil {
				res.Duplicates++
				continue
			}
			ix[c.Name] = c
			order = append(order, c.Name)
			res.Classes++
		}
	}
	if rt := filepath.Join(o.Install, "jre", "lib", "rt.jar"); fileExists(rt) {
		jdk, err := loadJar(rt) // reference only: the JDK is not stubbed
		if err != nil {
			return res, fmt.Errorf("%s: %w", rt, err)
		}
		for _, c := range jdk {
			if ix[c.Name] == nil {
				ix[c.Name] = c
			}
		}
	}
	if err := prepare(o.Out); err != nil {
		return res, err
	}
	for _, name := range order {
		if c := ix[name]; topLevel(c) {
			p := filepath.Join(o.Out, "src", filepath.FromSlash(name)+".java")
			if err := writeFile(p, Source(ix, c)); err != nil {
				return res, err
			}
			res.Written++
		}
	}
	if err := writeSupport(o, libs); err != nil {
		return res, err
	}
	manifest := fmt.Sprintf("%sjars: %d\nclasses: %d\nwritten: %d\nduplicates: %d\n",
		manifestHead, res.Jars, res.Classes, res.Written, res.Duplicates)
	if err := writeFile(filepath.Join(o.Out, "manifest.txt"), manifest); err != nil {
		return res, err
	}
	if o.Compile {
		return res, compileJar(o)
	}
	return res, nil
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func writeFile(p, text string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(text), 0o644)
}

// prepare makes the output directory ready: a leftover src from an earlier run is replaced, but only when this tool
// wrote the directory (its manifest says so); anything else is refused rather than deleted.
func prepare(out string) error {
	src := filepath.Join(out, "src")
	if !fileExists(src) {
		return os.MkdirAll(src, 0o755)
	}
	b, err := os.ReadFile(filepath.Join(out, "manifest.txt"))
	if err != nil || !strings.HasPrefix(string(b), manifestHead) {
		return fmt.Errorf("%s holds a src that stub-gen did not write; choose another --out", out)
	}
	if err := os.RemoveAll(src); err != nil {
		return err
	}
	return os.MkdirAll(src, 0o755)
}

// loadAll parses the jars concurrently (the install is often on a slow file system) and returns each jar's
// classes in the order of jars, so the first jar in name order still wins a duplicate.
func loadAll(jars []string) ([][]*Class, error) {
	out := make([][]*Class, len(jars))
	errs := make([]error, len(jars))
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for i, j := range jars {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i], errs[i] = loadJar(j)
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", jars[i], err)
		}
	}
	return out, nil
}

// loadJar parses every class file of a jar.
func loadJar(jar string) ([]*Class, error) {
	zr, err := zip.OpenReader(jar)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	var out []*Class
	for _, f := range zr.File {
		if !strings.HasSuffix(f.Name, ".class") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		c, err := Parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		out = append(out, c)
	}
	return out, nil
}
