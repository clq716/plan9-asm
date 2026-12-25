package guard

import (
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every one of the 2^32 float32 bit patterns in each of the
// interleaved vectors and in the tail. It takes about 100 seconds and runs only with
// PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	k := portTable()
	const n = 1 << 14
	portParallel(t, 1<<18, func(h int) {
		want, row := make([]float32, n+48), make([]float32, n+48)
		zero, one := make([]float32, n+48), make([]float32, n+48)
		for i := range zero {
			zero[i], one[i] = float32(math.Copysign(0, -1)), 1
		}
		for i := range n {
			want[i] = refGelu(math.Float32frombits(uint32(h*n + i)))
		}
		for s := range 4 { // the three interleaved vectors and the tail
			off := s * 8
			for i := range n {
				row[off+i] = math.Float32frombits(uint32(h*n + i))
			}
			if s < 3 {
				fn(&row[0], &zero[0], &one[0], n+off, k)
			} else {
				if h%8 != 0 {
					break
				}
				for i := 0; i < n; i += 8 {
					fn(&row[off+i], &zero[0], &one[0], 8, k)
				}
			}
			for i := range n {
				if g := row[off+i]; math.Float32bits(g) != math.Float32bits(want[i]) && !(g != g && want[i] != want[i]) {
					portFail(t, "s=%d f(%#08x) = %v want %v", s, h*n+i, g, want[i])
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
