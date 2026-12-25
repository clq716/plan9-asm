package delta

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every value of up to 12 bits, and every single bit and its
// complement for wider ones, at each of 32 positions, also with bits above the width. It takes about
// 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	portParallel(t, (domainMax-domainMin+1)*32, func(h int) {
		w, p := domainMin+h/32, h%32
		vals := []uint64{0, ^uint64(0)}
		if w <= 12 {
			vals = nil
			for v := range uint64(1) << w {
				vals = append(vals, v)
			}
		} else {
			for i := range w {
				vals = append(vals, 1<<i, ^uint64(1<<i))
			}
		}
		for _, v := range vals {
			for bg := range 4 {
				var x [32]uint64
				var got, want [32*8 + 64]byte
				for i := range x {
					x[i] = -uint64(bg & 1)
					if i == p {
						x[i] = v
					}
					if w < 64 {
						x[i] &= 1<<w - 1
					}
					for b := range w {
						want[(i*w+b)/8] |= byte(x[i] >> b & 1 << ((i*w + b) % 8))
					}
					if w < 64 && !domainClean {
						x[i] |= -uint64(bg>>1) << w
					}
				}
				var y [32]domainT
				for i := range y {
					y[i] = domainT(x[i])
				}
				domainCall(&got[0], &y, uint(w))
				if string(got[:4*w]) != string(want[:4*w]) {
					portFail(t, "w=%d p=%d v=%x bg=%d", w, p, v, bg)
				}
			}
		}
	})
}

const domainMin, domainMax, domainClean = 3, 16, false

type domainT = int32

func domainCall(d *byte, s *[32]domainT, w uint) { impls[0].Fn(d, s, w) }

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
