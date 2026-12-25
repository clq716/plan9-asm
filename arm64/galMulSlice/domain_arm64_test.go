package reedsolomon

import (
	"bytes"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every product of the field in every position of the vectors. It
// takes about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	portParallel(t, 256, func(c int) {
		lo, hi := make([]byte, 16), make([]byte, 16)
		for i := range 16 {
			lo[i], hi[i] = refMul(byte(c), byte(i)), refMul(byte(c), byte(i<<4))
		}
		var mul [256]byte
		for i := range mul {
			mul[i] = refMul(byte(c), byte(i))
		}
		for _, n := range []int{16, 48, 112, 240, 255, 256} {
			x, d, w := make([]byte, n), make([]byte, n), make([]byte, n)
			for s := range 256 {
				for i := range x {
					x[i] = byte(i + s)
					d[i] = byte(3*i + s)
					w[i] = d[i]
					if i < n&^15 {
						w[i] = d[i]*domainXor ^ mul[x[i]]
					}
				}
				if fn(lo, hi, x, d); !bytes.Equal(d, w) {
					portFail(t, "c=%d n=%d s=%d", c, n, s)
				}
			}
		}
	})
}

const domainXor = 0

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
