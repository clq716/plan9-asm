package f64

import (
	"math"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "sve", Fn: L1Norm}}

// TestPortInfinities: two +Inf in one lane give NaN on amd64, but +Inf here.
func TestPortInfinities(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for n := range 80 {
			x := golden.Buf[float64](n)
			for i := range x {
				x[i] = math.Inf(1 - i%3) // +Inf, 1, -Inf
				if i%3 == 1 {
					x[i] = 1
				}
			}
			want := math.Inf(1)
			if n == 0 {
				want = 0
			}
			if got := im.Fn(x); got != want {
				t.Fatalf("%s n=%d: got %v want %v", im.Name, n, got, want)
			}
		}
	})
}
