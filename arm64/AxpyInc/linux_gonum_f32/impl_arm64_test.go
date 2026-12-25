package f32

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: AxpyInc}}

// A count that is negative as an int does nothing, as in the documented loop.
func TestPortNegativeCount(t *testing.T) {
	for _, n := range []int{-1, -2, -3, -4, -1 << 62, -1 << 63} {
		x, y := []float32{2}, []float32{3}
		AxpyInc(5, x, y, uintptr(n), 0, 0, 0, 0)
		if y[0] != 3 {
			t.Fatalf("n=%d wrote %v", n, y[0])
		}
	}
}
