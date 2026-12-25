package utf8

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: validateSVE}}

// TestPortShort covers less than 32 bytes, for which the amd64 original reads
// before p.
func TestPortShort(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		check := func(x []byte) {
			if got, want := im.Fn(x), refValidate(x); got != want {
				t.Fatalf("%s: got %d want %d for %x", im.Name, got, want, x)
			}
		}
		check(nil)
		rng := golden.NewRand(1)
		for n := 0; n < 32; n++ {
			for k := 0; k < 40; k++ {
				x := golden.Place[byte](k, n)
				portText(x, k%5, rng)
				check(x)
				if n > 0 {
					x[rng.IntN(n)] = byte(rng.Uint32())
					check(x)
				}
			}
			for _, s := range portPieces {
				if len(s) <= n {
					x := golden.Place[byte](n, n)
					portText(x, 0, rng)
					copy(x[n-len(s):], s)
					check(x)
				}
			}
		}
	})
}
