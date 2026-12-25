package vector

import (
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// domainCover returns trunc(min(|x|, 1) * 65536 * (1 - 2^-24)), the product rounded toward zero.
func domainCover(x float32) uint32 {
	u := math.Float32bits(x) &^ (1 << 31)
	if u >= 0x3f800000 { // 1 or more, NaN
		return 0xffff
	}
	// the product with 1 - 2^-24 is below x and at least the float before x; for a power of two exactly that float
	if u == 0 {
		return 0
	}
	return uint32(float64(math.Float32frombits(u-1)) * 65536)
}

// TestPortDomain checks every one of the 2^32 float32 bit patterns as the sum. It takes
// about 55 seconds and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	const n = 1 << 14
	portParallel(t, 1<<18, func(h int) {
		src, dst := make([]float32, 4*n+4), make([]domainD, 4*n+4)
		want := make([]domainD, n)
		for i := range want {
			want[i] = domainOut(domainCover(math.Float32frombits(uint32(h*n + i))))
		}
		special := h*n&0x7f800000 == 0x7f800000
		for _, lane := range []int{h & 3} { // one lane, the next one for the next block
			clear(src)
			for i := range n {
				x := math.Float32frombits(uint32(h*n + i))
				g := 4 * i
				src[g+lane] = x
				if lane < 3 {
					src[g+lane+1] = -x
				} else {
					src[g+4] = -x
				}
				if special { // the sum does not come back to 0
					fn(dst[:4], src[g:g+4])
					if dst[lane] != want[i] {
						portFail(t, "special lane=%d %#08x: %d want %d", lane, h*n+i, dst[lane], want[i])
					}
				}
			}
			if special {
				continue
			}
			for _, m := range []int{4 * n, 4*n + 4} {
				if m > 4*n && h%16 != 0 {
					break
				}
				fn(dst, src[:m])
				if lane == 3 { // item 4i has the sum so far removed
					for i := range n {
						if dst[4*i+3] != want[i] {
							portFail(t, "lane=%d %#08x: %d want %d", lane, h*n+i, dst[4*i+3], want[i])
						}
					}
					continue
				}
				for i := range n {
					if dst[4*i+lane] != want[i] {
						portFail(t, "lane=%d %#08x: %d want %d", lane, h*n+i, dst[4*i+lane], want[i])
					}
				}
			}
		}
		if h%8 == 0 || h%8 == 3 { // the scalar tail
			for i := range n {
				src[0], src[1], src[2] = math.Float32frombits(uint32(h*n+i)), 0, 0
				if fn(dst[:3], src[:3]); dst[0] != want[i] || dst[1] != want[i] || dst[2] != want[i] {
					portFail(t, "tail %#08x: %d want %d", h*n+i, dst[0], want[i])
				}
			}
		}
	})
}

type domainD = uint8

func domainOut(m uint32) domainD { return uint8(m >> 8) }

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
