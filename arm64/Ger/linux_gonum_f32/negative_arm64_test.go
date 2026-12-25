package f32

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortNegative checks negative strides, for which the original is wrong
// (see negative_amd64_test.go).
func TestPortNegative(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		k := 0
		for _, n := range golden.Lens(9, 31, 32, 33, 65) {
			for m := 0; m < 7; m++ {
				for _, inc := range [][2]int{{-1, 1}, {1, -1}, {-2, -3}} {
					portCall(t, nil, im, rng, m, n, k, inc[0], inc[1], 1.5, false)
					k++
				}
			}
		}
	})
}
