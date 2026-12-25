package parquet

import (
	"math"
	"slices"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{
	{Name: "neon+sve", Need: "sve", Fn: maxFloat64},
}

// TestPortSpecial checks the rules for NaN and for the sign of zero, on which
// the amd64 paths disagree.
func TestPortSpecial(t *testing.T) {
	golden.Require(t, impls)
	nan, neg := float64(math.NaN()), float64(math.Copysign(0, -1))
	for _, n := range []int{1, 2, 7, 9, 31, 32, 33, 71} {
		d := golden.Buf[float64](n)
		for _, v := range [][2]float64{{1, nan}, {nan, 1}, {0, neg}, {neg, 0}, {neg, neg}} {
			for i := range d {
				for j := range d {
					d[j] = v[0]
				}
				d[i] = v[1]
				if got, want := maxFloat64(d), slices.Max(d); !golden.Same(got, want) {
					t.Fatalf("n=%d %v at %d: got %v want %v", n, v, i, got, want)
				}
			}
		}
	}
}
