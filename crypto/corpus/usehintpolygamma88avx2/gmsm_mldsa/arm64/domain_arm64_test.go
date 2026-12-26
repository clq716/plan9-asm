package mldsa

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortDomain checks every coefficient with both hints. It takes about 1 second and
// runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	portParallel(t, 16, func(s int) {
		var h, r, out, want portPoly
		for v := int32(-16); v < refQ; v += 256 {
			for k := range 2 {
				for i := range r {
					r[i] = fieldElement(min(max(v+int32(i^s), 0), refQ-1))
					h[i] = fieldElement((i>>2 + i + k) & 1)
				}
				fn(&h[0], &r[0], &out[0])
				if refUseHint(&want, &h, &r); out != want {
					portFail(t, "%d: %s", v, golden.Diff(out[:], want[:]))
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
