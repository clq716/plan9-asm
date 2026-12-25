package ascii

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every byte value at every position of every length up to 599. It
// takes about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	ok := byte('A')
	portParallel(t, 600, func(n int) {
		x := make([]byte, n)
		for i := range x {
			x[i] = ok
		}
		for p := range x {
			for v := range 256 {
				x[p] = byte(v)
				if got := fn(portString(x)); got != domainOK(byte(v)) {
					portFail(t, "n=%d p=%d v=%d: %v", n, p, v, got)
				}
			}
			x[p] = ok
		}
	})
}
func domainOK(b byte) bool { return b >= 0x20 && b <= 0x7e }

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
