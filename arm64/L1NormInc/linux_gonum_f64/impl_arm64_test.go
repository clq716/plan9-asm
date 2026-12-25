package f64

import (
	"math"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon", Fn: L1NormInc}}

// TestPortInfinities: two +Inf in one group of i%8 give NaN on amd64, but +Inf here.
func TestPortInfinities(t *testing.T) {
	for n := range 40 {
		x := make([]float64, 40)
		for i := range x {
			x[i] = math.Inf(1)
		}
		want := math.Inf(1)
		if n == 0 {
			want = 0
		}
		if got := L1NormInc(x, n, 1); got != want {
			t.Fatalf("n=%d: got %v want %v", n, got, want)
		}
	}
	if got := L1NormInc(nil, -9, 1); got != 0 {
		t.Fatalf("n=-9: got %v want 0", got)
	}
}
