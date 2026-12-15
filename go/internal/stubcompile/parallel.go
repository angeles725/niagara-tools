package stubcompile

import (
	"runtime"
	"sync"
)

// parallel runs fn(0..n-1) on at most limit goroutines (at most the CPU count, four when that is more) and returns
// the first error in index order.
func parallel(n int, fn func(i int) error) error {
	limit := min(runtime.NumCPU(), 4)
	errs := make([]error, n)
	sem := make(chan struct{}, max(limit, 1))
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			errs[i] = fn(i)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
