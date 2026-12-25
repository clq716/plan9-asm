package bswap

import (
	"slices"
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "neon+sve", Need: "asimd sve", Fn: swap64}}

// TestPortPartial covers lengths that are not a multiple of 8, which are invalid on amd64.
func TestPortPartial(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for n := 0; n < 300; n++ {
			b := golden.Place[byte](n, n)
			golden.Fill(rng, b)
			want := slices.Clone(b)
			refSwap(want)
			im.Fn(b)
			if d := golden.Diff(b, want); d != "" {
				t.Fatalf("n=%d: %s", n, d)
			}
		}
	})
}
