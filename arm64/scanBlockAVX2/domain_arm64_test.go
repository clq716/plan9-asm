package decoder

import (
	"os"
	"sync/atomic"
	"testing"
	"unsafe"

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
	for p := range 64 {
		for v := range 256 {
			for bg := range 256 {
				var x [64]byte
				for i := range x {
					x[i] = byte(bg)
				}
				x[p] = byte(v)
				w := refScanBlock(&x)
				var m scanMasks
				if fn(unsafe.Pointer(&x), &m); m != w {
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
