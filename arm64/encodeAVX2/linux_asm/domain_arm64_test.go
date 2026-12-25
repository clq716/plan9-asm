package base64

import (
	"bytes"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every group of three bytes, for each alphabet. It takes about 4
// seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	for a, alphabet := range portAlphabets {
		lut := portLUT(a, alphabet)
		portParallel(t, 1<<12, func(hi int) {
			src := make([]byte, 24*4+8)
			dst := make([]byte, 32*4)
			var want [32 * 4]byte
			for lo := 0; lo < 1<<12; lo++ {
				for k := 0; k < 32; k++ { // the same group in all positions of a block, others in the next
					v := uint32(hi<<12|lo) ^ uint32(k/8*0x5a5a5a) ^ uint32(k%8*a*0x0f0f01)
					src[3*k], src[3*k+1], src[3*k+2] = byte(v>>16), byte(v>>8), byte(v)
					want[4*k], want[4*k+1], want[4*k+2], want[4*k+3] = alphabet[v>>18&63], alphabet[v>>12&63], alphabet[v>>6&63], alphabet[v&63]
				}
				w, r := fn(dst, src, lut)
				if w != 128 || r != 96 || !bytes.Equal(dst, want[:]) {
					portFail(t, "%d %d hi=%d lo=%d", w, r, hi, lo)
				}
				w, r = fn(dst, src[:32], lut) // one block takes another path
				if w != 32 || r != 24 || !bytes.Equal(dst[:32], want[:32]) {
					portFail(t, "one block: %d %d hi=%d lo=%d", w, r, hi, lo)
				}
			}
		})
	}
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
