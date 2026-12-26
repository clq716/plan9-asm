package dilithium

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortDomain checks every coefficient below 2q. It takes about 1 second and runs
// only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	const c = 1 << 14
	portParallel(t, int((domainMax+c-1)/c), func(h int) {
		var p, want [256]uint32
		for k := uint64(0); k < c; k += 256 {
			for _, s := range []int{0, 1, 2, 3} {
				for i := range p {
					p[i] = uint32(min(uint64(h)*c+k+uint64(i^s), domainMax-1))
				}
				want = p
				for i := range want {
					want[i] = domainDef(want[i])
				}
				if domainCall(&p); p != want {
					portFail(t, "%d: %s", uint64(h)*c+k, golden.Diff(p[:], want[:]))
				}
			}
		}
	})
}

const domainMax = uint64(2 * 8380417)

func domainDef(x uint32) uint32 { return x % 8380417 }
func domainCall(p *[256]uint32) { impls[0].Fn(p) }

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
