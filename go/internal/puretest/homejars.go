package puretest

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// The jars of a home as the copy of homecache.go sees them, read and copied jarWorkers at a time.

const jarWorkers = 16 // each stat or open on 9p is a round trip to Windows

type homeJar struct {
	name  string
	size  int64
	mtime time.Time
}

// is reports whether path is a file with the jar's size and modification time.
func (j homeJar) is(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() == j.size && info.ModTime().Equal(j.mtime)
}

// statJars follows links, as javac does; a name that leads nowhere is left out.
func statJars(paths []string) ([]homeJar, error) {
	jars := make([]homeJar, len(paths))
	err := each(len(paths), func(i int) error {
		info, err := os.Stat(paths[i])
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil
		case err != nil:
			return err
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s is not a regular file", paths[i])
		}
		jars[i] = homeJar{filepath.Base(paths[i]), info.Size(), info.ModTime()}
		return nil
	})
	return slices.DeleteFunc(jars, func(j homeJar) bool { return j.name == "" }), err
}

// copyJar copies one jar with its modification time, which a later run compares.
func copyJar(source, dir string, j homeJar) error {
	in, err := os.Open(filepath.Join(source, j.name))
	if err != nil {
		return err
	}
	defer in.Close()
	to := filepath.Join(dir, j.name)
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, in)
	if err := errors.Join(err, out.Close()); err != nil {
		return err
	}
	if n != j.size {
		return fmt.Errorf("%s changed while it was copied", j.name)
	}
	return os.Chtimes(to, j.mtime, j.mtime)
}

// each calls do for every index below n, jarWorkers at a time, and returns the first error in index order.
func each(n int, do func(int) error) error {
	errs := make([]error, n)
	free := make(chan struct{}, jarWorkers)
	var wg sync.WaitGroup
	for i := range n {
		free <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-free }()
			errs[i] = do(i)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err // one line, not one per jar
		}
	}
	return nil
}
