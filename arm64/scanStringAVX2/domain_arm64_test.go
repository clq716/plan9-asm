package jsonstring

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks for every byte a table that only it hits, and every byte value
// at every position. It takes about 2 seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	portParallel(t, 256, func(h int) {
		// the only byte that hits is h, and then the only one that does not
		for _, bit := range []byte{1, 128} {
			var tab nibbleTables
			tab.Lo[h&15], tab.Hi[h>>4] = bit, bit
			x := make([]byte, 300)
			for _, n := range []int{1, 5, 31, 32, 33, 63, 64, 100, 127, 128, 129, 160, 255, 256, 300} {
				for i := range x {
					x[i] = byte(h + 1)
				}
				for p := range n {
					for v := range 256 {
						x[p] = byte(v)
						w := 0
						if v == h {
							w = 1
						}
						if got := fn(unsafe.Pointer(&x[0]), n, &tab); got != w {
							portFail(t, "n=%d p=%d v=%d h=%d: %d", n, p, v, h, got)
						}
					}
					x[p] = byte(h + 1)
				}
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
