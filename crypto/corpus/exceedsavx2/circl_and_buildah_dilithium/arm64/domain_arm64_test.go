package dilithium

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortDomain checks every coefficient with the bounds next to its norm. It takes
// about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	const q = 8380417
	portParallel(t, 1<<10, func(h int) {
		var p [256]uint32
		for bg := range 2 {
			for i := range p {
				p[i] = uint32(bg * (q - 1))
			}
			for x := uint32(h); x < q; x += 1 << 10 {
				at := (x*167 + x>>10) & 255
				old := p[at]
				p[at] = x
				m := max(min(x, q-x), uint32(bg))
				for _, b := range []uint32{m, m + 1, 0, 1 << 31, 1<<32 - 1} {
					want := uint8(0)
					if m >= b {
						want = 1
					}
					if g := impls[0].Fn(&p, b); g != want {
						portFail(t, "x=%d at=%d bound=%d: %d", x, at, b, g)
					}
				}
				p[at] = old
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
