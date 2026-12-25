package matfuncs

import (
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every one of the 2^32 float32 bit patterns. It takes about 45
// seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	portParallel(t, 1<<14, func(h int) {
		var x, y [8]float32
		for l := uint32(0); l < 1<<18; l += 8 {
			for s := range uint32(2) { // both halves have their own registers
				for j := range x {
					x[j] = math.Float32frombits(uint32(h)<<18 | l | uint32(j) ^ s<<2)
				}
				fn(x[:], y[:])
				for j, v := range x {
					if s == 1 && j >= 4 {
						break
					}
					w := domainRef(v)
					if math.Float32bits(y[j]) != math.Float32bits(w) && !(y[j] != y[j] && w != w) {
						portFail(t, "f(%v = %#08x) = %v want %v", v, math.Float32bits(v), y[j], w)
					}
				}
			}
		}
	})
}

var domainRef = refExp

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
