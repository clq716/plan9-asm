package f32

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "scalar", Fn: DdotInc}}

// A count that is negative as an int does nothing, as in the documented loop.
func TestPortNegativeCount(t *testing.T) {
	for _, n := range []int{-1, -2, -3, -4, -1 << 62, -1 << 63} {
		one := []float32{1}
		if got := DdotInc(one, one, uintptr(n), 0, 0, 0, 0); got != 0 {
			t.Fatalf("n=%d: got %v", n, got)
		}
	}
}
