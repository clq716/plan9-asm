package sortedset

import (
	"testing"

	"plan9asm/arm64/internal/golden"
)

var impls = []golden.Impl[portFn]{{Name: "sve", Need: "sve", Fn: dedupe4}}

// TestInPlace is not recorded: with dst == src the AVX2 code loses duplicates
// at vector borders, although the documentation allows that call.
func TestInPlace(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for _, n := range golden.Lens(70, 127, 128, 129, 500) {
			for k, mode := range portModes {
				b := golden.Place[byte](k, n*portWidth)
				portRuns(rng, b, mode.p, mode.oneBit)
				want := make([]byte, len(b))
				want = want[:refDedupe(want, b, portWidth)]
				got := im.Fn(b, b)
				if got != len(want) || golden.Diff(b[:got], want) != "" {
					t.Fatalf("%s n=%d k=%d: got %d want %d", im.Name, n, k, got, len(want))
				}
			}
		}
	})
}
