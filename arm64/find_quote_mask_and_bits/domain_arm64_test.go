package simdjson

import (
	"os"
	"sync/atomic"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortDomain checks every byte value at every position of a block filled with every
// other value. It takes about 1 second and runs only with PORT_HUGE=1.
func TestPortDomain(t *testing.T) {
	golden.Require(t, impls)
	if os.Getenv("PORT_HUGE") == "" {
		t.Skip("PORT_HUGE is not set")
	}
	fn := impls[0].Fn
	x := make([]byte, 64)
	for p := range 64 {
		for v := range 256 {
			for bg := range 256 {
				for i := range x {
					x[i] = byte(bg)
				}
				x[p] = byte(v)
				odd := uint64(v*bg) * 0x9e3779b97f4a7c15
				if bg&3 == 0 {
					odd = 0
				}
				prev := -uint64(v & 1)
				a, b, c, d := refQuotes(x, odd, prev, uint64(bg))
				var qb uint64
				e := uint64(bg)
				q := fn(x, odd, &prev, &qb, &e)
				if q != a || qb != b || prev != c || e != d {
					portFail(t, "p=%d v=%d bg=%d", p, v, bg)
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
