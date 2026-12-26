//go:build plan9_record

package matfuncs

import (
	"math"
	"testing"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "avx", Fn: SumAVX32},
	{Name: "sse", Fn: SumSSE32},
}

// TestPortOverflow: the partial sums of the original stay finite for this input,
// those of the arm64 version do not (see impl_arm64_test.go).
func TestPortOverflow(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		x := make([]float32, 64)
		for i, s := range []float32{1, -1, 1, -1} {
			x[16*i] = s * math.MaxFloat32
		}
		if got := im.Fn(x); got != 0 {
			t.Fatalf("%s: got %v want 0", im.Name, got)
		}
	})
}
