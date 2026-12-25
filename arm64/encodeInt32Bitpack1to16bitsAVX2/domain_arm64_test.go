package rle

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks nine groups: every value of every width at each of the 72
// positions, among zeros and among ones, also with bits above the width. It takes about
// 4 seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	portParallel(t, 16*72, func(h int) {
		w, p := h/72+1, h%72
		var x, y [72]uint32
		var got, want [8*16 + 32]byte
		for bg := range 4 {
			for i := range x {
				x[i] = -uint32(bg&1) & (1<<w - 1)
				y[i] = x[i] | -uint32(bg>>1)<<w
			}
			for v := range uint32(1) << w {
				x[p], y[p] = v, v|-uint32(bg>>1)<<w
				var acc uint64
				bits, o := 0, 0
				for _, e := range x {
					acc |= uint64(e) << bits
					for bits += w; bits >= 8; bits -= 8 {
						want[o] = byte(acc)
						acc >>= 8
						o++
					}
				}
				r := impls[0].Fn(got[:], unsafe.Slice((*[8]int32)(unsafe.Pointer(&y)), 9), uint(w))
				if r != 9*w || o != 9*w || string(got[:9*w]) != string(want[:9*w]) {
					portFail(t, "w=%d p=%d v=%x bg=%d: %d", w, p, v, bg, r)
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
