package readtools

import (
	"fmt"
	"os"
	"runtime/debug"
	"sync"
)

// rejections is the client's count of 401 answers and the error that names them; a client that does
// not count them answers 0. A tool that keeps a failed read as a note compares the count before and
// after its reads, so a rejected login fails the call instead of leaving a partial reply.
func (t *Tools) rejections() (int, error) {
	if c, ok := t.Ctx.Session.Client.(interface{ Rejections() (int, error) }); ok {
		return c.Rejections()
	}
	return 0, nil
}

// runPool calls work(0) .. work(n-1), at most haWorkers at once, and returns when all returned.
// Each call writes only its own slot of the caller's results, so the caller merges them in index
// order and the outcome does not depend on which call finished first. A call that panics does not
// end the process (a pool goroutine has no request goroutine to recover it): its panic is that
// item's error, errs[i], and the other items still run.
func runPool(n int, work func(i int)) (errs []error) {
	errs = make([]error, n)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < min(haWorkers, n); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				errs[i] = callRecovered(i, work)
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return errs
}

// callRecovered is work(i), with a panic returned as an error. The stack goes to stderr (stdout carries the
// JSON-RPC stream), so the faulting line can still be found while the server keeps running.
func callRecovered(i int, work func(i int)) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("the read panicked: %v", p)
			fmt.Fprintf(os.Stderr, "mcp-n4: pooled read %d panicked: %v\n%s", i, p, debug.Stack())
		}
	}()
	work(i)
	return nil
}
