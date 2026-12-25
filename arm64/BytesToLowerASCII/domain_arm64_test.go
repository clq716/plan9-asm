package casetransform

import (
	"bytes"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every byte value at every position of every length up to 299.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if testing.Short() {
		t.Skip("short")
	}
	fn := impls[0].Fn
	portParallel(t, 300, func(n int) {
		x, d, w := make([]byte, n), make([]byte, n+8), make([]byte, n+8)
		for s := range 256 {
			for i := range x {
				x[i] = byte(i + s)
				w[i] = x[i]
				if x[i] >= 'A' && x[i] <= 'Z' {
					w[i] += 32
				}
			}
			domainCall(fn, d, x)
			if !bytes.Equal(d, w) {
				portFail(t, "n=%d s=%d", n, s)
			}
		}
	})
}
func domainCall(fn portFn, d, s []byte) { fn(d, s) }

// portParallel calls f(0) to f(n-1) on all CPUs until a test fails.
func portParallel(t *testing.T, n int, f func(i int)) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := int(next.Add(1)) - 1; i < n && !t.Failed(); i = int(next.Add(1)) - 1 {
				f(i)
			}
		}()
	}
	wg.Wait()
}

var portFailures atomic.Int64

// portFail prints the first few differences.
func portFail(t *testing.T, format string, a ...any) {
	if portFailures.Add(1) <= 5 {
		t.Errorf(format, a...)
	}
}
