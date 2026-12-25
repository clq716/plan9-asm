package ascii

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every pair of bytes at every position of several lengths. It
// takes about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	low := func(c byte) byte {
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		return c
	}
	portParallel(t, 256, func(a int) {
		for _, n := range []int{1, 2, 17, 31, 32, 33, 63, 64, 65, 127, 128, 160, 191, 200} {
			x, y := make([]byte, n), make([]byte, n)
			for i := range x {
				x[i], y[i] = 'a'+byte(i%26), 'A'+byte(i%26)
			}
			for p := range x {
				sx, sy := x[p], y[p]
				x[p] = byte(a)
				for b := range 256 {
					y[p] = byte(b)
					if got := fn(portString(x), portString(y)); got != (low(byte(a)) == low(byte(b))) {
						portFail(t, "n=%d p=%d a=%d b=%d: %v", n, p, a, b, got)
					}
				}
				x[p], y[p] = sx, sy
			}
		}
	})
}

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
