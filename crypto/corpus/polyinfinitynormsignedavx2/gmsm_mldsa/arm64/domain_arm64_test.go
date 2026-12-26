package mldsa

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortDomain checks every int32. It takes about 50 seconds and runs only with
// PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	portParallel(t, 1<<12, func(h int) {
		var a [256]domainT
		for l := range domainCount >> 12 {
			x := uint64(h)*(domainCount>>12) + uint64(l)
			for k := range 2 {
				p := x * 167 >> (8 * k) & 255
				if k == 1 && x%16 != 0 {
					break
				}
				v, want := domainV(x)
				a[p] = v
				if got := impls[0].Fn(&a[0]); got != want {
					portFail(t, "%d at %d: %d want %d", v, p, got, want)
				}
				a[p] = 0
			}
		}
	})
}

type domainT = int32

const domainCount = 1 << 32

// the greatest absolute value; that of -2^31 is 0, as in the original
func domainV(x uint64) (domainT, uint32) {
	v := int32(uint32(x))
	if v < 0 {
		return v, uint32(-v) &^ (1 << 31)
	}
	return v, uint32(v)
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
