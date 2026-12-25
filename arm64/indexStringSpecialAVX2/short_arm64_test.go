package decoder

import (
	"testing"
	"unsafe"

	"plan9asm/arm64/internal/golden"
)

// TestPortShort covers n < 32, for which the amd64 original reads before p.
func TestPortShort(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for n := 0; n < 32; n++ {
			for k := 0; k < 40; k++ {
				x := golden.Place[byte](k, n)
				portFill(x, k%4 != 0, rng.Uint32)
				if k%2 == 1 && n > 0 {
					x[rng.IntN(n)] = portSpecial(rng.Uint32())
				}
				want, wantHigh := refIndexStringSpecial(x)
				got, high := im.Fn(unsafe.Pointer(unsafe.SliceData(x)), n)
				if got != want || (high != 0) != wantHigh {
					t.Fatalf("%s n=%d: got %d, %x want %d, %v for %x", im.Name, n, got, high, want, wantHigh, x)
				}
			}
		}
	})
}
