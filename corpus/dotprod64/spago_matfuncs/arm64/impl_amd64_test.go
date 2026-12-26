//go:build plan9_record

package matfuncs

import (
	"math"
	"testing"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "avx", Need: "avx fma", Fn: DotProdAVX64},
	{Name: "sse", Need: "pni", Fn: DotProdSSE64},
}

// TestPortOverflow: the partial sums of the original stay finite for this input,
// those of the arm64 version do not (see impl_arm64_test.go).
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
		if got := im.Fn(x, y); got != 0 {
			t.Fatalf("%s: got %v want 0", im.Name, got)
		}
	})
}
