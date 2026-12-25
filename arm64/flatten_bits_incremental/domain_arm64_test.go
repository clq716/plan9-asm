package simdjson

import (
	"math/rand/v2"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks the slice scanner with every byte value at every position of
// three whole blocks and of a partial one, between bytes of seven kinds, with every
// incoming state. It takes about 9 seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, sliceImpls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	const noise = "\"\"\\\\\\ \t\n\r{}[]:,\x00\x1f\x0b\x1a!#]}\x7f\x80\x8a\xa0ab1x"
	portParallel(t, 256, func(v int) {
		rng := rand.New(rand.NewPCG(uint64(v), 9))
		var base, want [indexSize]uint32
		for _, n := range []int{192, 101} {
			x := make([]byte, n)
			for p := range n {
				for bg := range 7 {
					for i := range x {
						if bg == 6 {
							x[i] = noise[rng.IntN(len(noise))]
						} else {
							x[i] = " a\",\\\n"[bg]
						}
					}
					x[p] = byte(v)
					for s := range 16 {
						st := refState{odd: uint64(s & 1), inside: -uint64(s >> 1 & 1), pseudo: uint64(s >> 2 & 1), index: s, carried: uint64(s) * 5, position: uint64(p)}
						g := st
						got := sliceImpls[0].Fn(x, &g.odd, &g.inside, &g.err, &g.pseudo, &base, &g.index, &g.carried, &g.position, uint64(s>>3))
						w := refSlice(x, &st, want[:], s>>3 != 0)
						if got != w || g != st || string(unsafe.Slice((*byte)(unsafe.Pointer(&base[s])), 4*(st.index-s))) != string(unsafe.Slice((*byte)(unsafe.Pointer(&want[s])), 4*(st.index-s))) {
							portFail(t, "v=%d n=%d p=%d bg=%d s=%d: %d %+v want %d %+v", v, n, p, bg, s, got, g, w, st)
						}
					}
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
