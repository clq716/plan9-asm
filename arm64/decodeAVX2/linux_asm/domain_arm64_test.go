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

// TestPortDomain checks every group of four digits, for each alphabet, and every byte
// value among them, in inputs of 1, 4 and 12 blocks. It takes about 8 seconds and runs
// only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	for a, alphabet := range portAlphabets {
		lut := portLUT(a, alphabet)
		portParallel(t, 1<<12, func(hi int) {
			dst := make([]byte, 24*12+16)
			src := make([]byte, 32*12+13)
			for i := range src {
				src[i] = 'A'
			}
			var want [24 * 12]byte
			for lo := 0; lo < 1<<12; lo++ {
				for k := 0; k < 96; k++ {
					v := uint32(hi<<12|lo) ^ uint32(k/8*0x5a5a5a) ^ uint32(k%8*a*0x0f0f01)
					want[3*k], want[3*k+1], want[3*k+2] = byte(v>>16), byte(v>>8), byte(v)
					src[4*k], src[4*k+1], src[4*k+2], src[4*k+3] = alphabet[v>>18&63], alphabet[v>>12&63], alphabet[v>>6&63], alphabet[v&63]
				}
				for _, blocks := range []int{1, 4, 12} { // of 32: the last block, blocks of 64, the table for long inputs
					w, r := fn(dst, src[:32*blocks+13], lut)
					if w != 24*blocks || r != 32*blocks || !bytes.Equal(dst[:w], want[:w]) {
						portFail(t, "%d %d hi=%d lo=%d", w, r, hi, lo)
					}
				}
			}
		})
		// every byte at every position with every neighbour value of the same nibbles
		portParallel(t, 256, func(v int) {
			dst := make([]byte, 24*12+16)
			src := make([]byte, 32*12+13)
			for bg := range 64 {
				for i := range src {
					src[i] = alphabet[bg]
				}
				for p := range 384 {
					src[p] = byte(v)
					wd, wr := 288, 384
					if refValue(alphabet, byte(v)) < 0 {
						wd, wr = p/32*24, p/32*32
					}
					if w, r := fn(dst, src, lut); w != wd || r != wr {
						portFail(t, "%q at %d: %d %d want %d %d", byte(v), p, w, r, wd, wr)
					}
					if p < 128 {
						if w, r := fn(dst, src[:141], lut); w != min(wd, 96) || r != min(wr, 128) {
							portFail(t, "%q at %d of 141: %d %d", byte(v), p, w, r)
						}
					}
					src[p] = alphabet[bg]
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
