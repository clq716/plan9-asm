package bloom

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every key. It takes about 33 seconds and runs only with
// PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	portParallel(t, 1<<16, func(h int) {
		var p [8]uint32
		var m Block
		x := uint32(h) << 16
		for i := range p {
			p[i] = x * refSalt[i]
		}
		for l := range 1 << 16 {

			for i := range p {
				m[i] = 1 << (p[i] >> 27)
				p[i] += refSalt[i]
			}
			if !impls[0].Fn(&m, x) || l < 8 && m != refMask(x) {
				portFail(t, "%#x: false", x)
			}
			if h&3 == 0 {
				i := (l ^ h>>2) & 7
				m[i] = ^m[i]
				if impls[0].Fn(&m, x) {
					portFail(t, "%#x word %d: true", x, i)
				}
			}
			x++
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
