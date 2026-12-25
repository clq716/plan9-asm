package decoder

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every byte value at every position of every length up to 329,
// between bytes of seven kinds. It takes about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	portParallel(t, 330, func(n int) {
		x := make([]byte, n+1)
		for _, bg := range []byte{'a', 0x80, 0xff, 0x7f, 0x20, 0x21, 0x23} {
			for i := range x {
				x[i] = bg
			}
			for p := range n {
				for v := range 256 {
					x[p] = byte(v)
					w := n
					if v == '"' || v == '\\' || v < 0x20 {
						w = p
					}
					high := bg >= 0x80 && (w > 1 || w == 1 && p != 0) || w == n && v >= 0x80
					if bg >= 0x80 && w == n {
						high = n > 1 || v >= 0x80
					} else if bg >= 0x80 {
						high = w > 0
					}
					i, h := fn(unsafe.Pointer(&x[0]), n)
					if i != w || (h != 0) != high {
						portFail(t, "n=%d p=%d v=%d bg=%d: %d %d want %d %v", n, p, v, bg, i, h, w, high)
					}
				}
				x[p] = bg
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
