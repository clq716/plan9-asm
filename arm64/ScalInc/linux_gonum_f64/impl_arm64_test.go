package f64

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: ScalInc}}

// A count that is negative as an int does nothing, as in the documented loop.
func TestPortNegativeCount(t *testing.T) {
	for _, n := range []int{-1, -2, -3, -4, -1 << 62, -1 << 63} {
		x := []float64{2}
		ScalInc(5, x, uintptr(n), 0)
		if x[0] != 2 {
			t.Fatalf("n=%d wrote %v", n, x[0])
		}
	}
}
