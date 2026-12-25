package vector

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every coverage with every destination byte. It takes about 1
// second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	portParallel(t, 65536, func(m int) {
		for _, neg := range []uint32{0, 1} {
			for _, n := range []int{256, 268, 260, 259} {
				src, dst := make([]float32, n), make([]uint8, n)
				src[0] = (float32(m) + 0.5) / 65536
				if neg == 1 {
					src[0], src[n-1] = -src[0], -src[n-1]
				}
				if n != 256 && m%8 != 0 {
					break
				}
				for s := range 256 {
					if n == 256 {
						if s > 0 {
							break
						}
					} else if s%16 != m>>3&15 {
						continue
					}
					for i := range dst {
						dst[i] = uint8(i + s)
					}
					fn(dst, src)
					for i := range dst {
						d := uint32(uint8(i + s))
						if w := uint8((d*0x101*(0xffff-uint32(m))/0xffff + uint32(m)) >> 8); dst[i] != w {
							portFail(t, "n=%d m=%d d=%d i=%d: %d want %d", n, m, d, i, dst[i], w)
						}
					}
				}
			}
		}
		// the loop for 4 items (inputs of 12) and the one for single items (inputs of 3)
		for _, k := range []int{12, 3} {
			var src [12]float32
			src[0] = (float32(m) + 0.5) / 65536
			var dst [258]uint8
			for i := range dst {
				dst[i] = uint8(i)
			}
			for i := 0; i+k <= len(dst); i += k {
				fn(dst[i:i+k], src[:k])
			}
			for i := range len(dst) / k * k {
				d := uint32(uint8(i))
				if w := uint8((d*0x101*(0xffff-uint32(m))/0xffff + uint32(m)) >> 8); dst[i] != w {
					portFail(t, "%d items m=%d d=%d: %d want %d", k, m, d, dst[i], w)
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
