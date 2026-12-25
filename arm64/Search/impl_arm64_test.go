package simd

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: Search}}

// TestPortAnyLength covers the lengths that are invalid on amd64.
func TestPortAnyLength(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for n := 0; n < 70; n++ {
			portCheck(t, nil, im, "any", portKeys(rng, n, n, 77), 77)
			for pos := 0; pos < n; pos += 2 {
				xs := portKeys(rng, n, n, 77)
				xs[pos] = 77
				portCheck(t, nil, im, "any", xs, 77)
			}
		}
	})
}
