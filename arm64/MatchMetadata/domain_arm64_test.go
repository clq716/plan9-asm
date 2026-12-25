package simd

import (
	"os"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every metadata byte in every slot against every hash. It takes
// about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	for p := range 16 {
		for v := range 256 {
			for h := range 256 {
				var x [16]int8
				for i := range x {
					x[i] = int8(h + 1 + i)
				}
				x[p] = int8(v)
				if a := refMatch(&x, int8(h)); a != fn(&x, int8(h)) {
					portFail(t, "p=%d v=%d h=%d", p, v, h)
				}
			}
		}
	}
}

var portFailures atomic.Int64

// portFail prints the first few differences.
func portFail(t *testing.T, format string, a ...any) {
	if portFailures.Add(1) <= 5 {
		t.Errorf(format, a...)
	}
}
