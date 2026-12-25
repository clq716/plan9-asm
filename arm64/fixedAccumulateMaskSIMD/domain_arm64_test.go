package vector

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

func domainWant(a uint32) uint32 {
	if int32(a) < 0 {
		a = -a
	}
	return domainOut(min(a>>2, 0xffff))
}

// TestPortDomain checks every one of the 2^32 sums, in every lane and in the short
// loops. It takes about 55 seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	const n = 1 << 14
	portParallel(t, 1<<18, func(h int) {
		src, dst := make([]uint32, n), make([]domainD, n)
		for s := range 4 {
			// sum[i] runs through h*n + (i^s) in all lanes; differences are small except the first
			var last uint32
			for i := range src {
				v := uint32(h*n + i ^ s*5)
				src[i], last = v-last, v
			}
			domainCall(dst, src)
			for i, d := range dst {
				if w := domainD(domainWant(uint32(h*n + i ^ s*5))); d != w {
					portFail(t, "s=%d %#x: %d want %d", s, uint32(h*n+i^s*5), d, w)
				}
			}
		}
		// the loop for 4 items (inputs of 12) and the one for single items (inputs of 3)
		for _, k := range []int{12, 3} {
			for from := 0; from < n; from += k {
				var last uint32
				for i := range k {
					v := uint32(h*n + from + i)
					src[i], last = v-last, v
				}
				domainCall(dst[:k], src[:k])
				for i, d := range dst[:k] {
					if w := domainD(domainWant(uint32(h*n + from + i))); d != w {
						portFail(t, "%d items %#x: %d want %d", k, uint32(h*n+from+i), d, w)
					}
				}
			}
		}
	})
}

type domainD = uint32

func domainOut(m uint32) uint32         { return m }
func domainCall(d []uint32, s []uint32) { copy(d, s); impls[0].Fn(d) }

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
