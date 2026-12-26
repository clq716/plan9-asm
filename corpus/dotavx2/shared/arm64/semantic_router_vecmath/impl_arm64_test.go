package vecmath

import (
	"math"
	"testing"

	"plan9asm/corpus/dotavx2/shared/arm64/semantic_router_vecmath/upstream"
	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: dotSVE}}

func init() { portOther = upstream.Dot }

// TestPortOverflow pins a consequence of the other grouping: two partial sums
// overflow with opposite signs, although the sum is 0 on amd64.
func TestPortOverflow(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		x := make([]float32, 32)
		y := make([]float32, 32)
		for i := range y {
			y[i] = 1
		}
		for i, s := range []float32{1, 1, -1, -1} {
			x[4*i] = s * math.MaxFloat32
		}
		if got := im.Fn(x, y); got == got {
			t.Fatalf("%s: got %v, expected NaN from Inf-Inf", im.Name, got)
		}
	})
}
