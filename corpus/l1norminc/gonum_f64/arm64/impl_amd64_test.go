//go:build plan9_record

package f64

import (
	"math"
	"testing"

	"plan9asm/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sse2", Fn: L1NormInc}}

// TestPortInfinities pins the reason why +Inf twice in a lane is not recorded.
func TestPortInfinities(t *testing.T) {
	x := make([]float64, 16)
	x[0], x[8] = math.Inf(1), math.Inf(1)
	if got := L1NormInc(x, 16, 1); !math.IsNaN(got) {
		t.Fatalf("got %v, expected the NaN of the original", got)
	}
}
