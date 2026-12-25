package matfuncs

import (
	"math"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: DotProdSVE64}}

// TestPortOverflow pins a consequence of the other grouping: two partial sums
// overflow with opposite signs, although the sum is 0 on amd64.
func TestPortOverflow(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		x := make([]float64, 32)
		y := make([]float64, 32)
		for i := range y {
			y[i] = 1
		}
		for i, s := range []float64{1, -1, 1, -1} {
			x[8*i] = s * math.MaxFloat64
		}
		if got := im.Fn(x, y); got == got {
			t.Fatalf("%s: got %v, expected NaN from Inf-Inf", im.Name, got)
		}
	})
}
