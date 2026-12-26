package mldsa

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortDomain checks every coefficient in every lane against edge values, the same
// bucket and the next one. It takes about 5 seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	edges := portEdges()
	portParallel(t, 16, func(s int) {
		var ct0, cs2, w, hint, want portPoly
		c := uint32(s) * 2654435761
		for v := int32(-16); v < refQ; v += 256 {
			for k := range 8 {
				for i := range w {
					a, e := min(max(v+int32(i^s), 0), refQ-1), edges[int(uint32(i*7+k*31)+c>>8)%len(edges)]
					switch k {
					case 6: // same bucket
						_, r0 := refDecompose(a)
						e = max(0, a-r0)
						if e > refQ-1 {
							e = refQ - 1
						}
					case 7:
						e = min(refQ-1, a+refGamma2*2)
					}
					if k&1 != 0 {
						a, e = e, a
					}
					c = c*1664525 + 1013904223
					ct0[i], cs2[i], w[i] = portInputs(a, e, c>>3)
				}
				fn(&ct0[0], &cs2[0], &w[0], &hint[0])
				if refFast(&want, &ct0, &cs2, &w); hint != want {
					portFail(t, "%d: %s", v, golden.Diff(hint[:], want[:]))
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
