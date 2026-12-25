package xor

import (
	"slices"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortOverlap lets the output start before one or two of the sources and overlap
// them; amd64 is right only if they start at the same place.
func TestPortOverlap(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 15, 16, 33, 64, 100, 128, 200, 256, 300, 520} {
			for k, d := range []int{1, 2, 3, 7, 8, 9, 15, 16, 17, 31, 32, 33, 40, 63, 64, 65, 100, 127, 128, 130, 200, 256, 257} {
				v := golden.Place[byte](k, d+n) // the output starts at v[0], a source at v[d]
				golden.Fill(rng, v)
				src := portSources(k, n, 2+(k+n)%5)
				for _, s := range src {
					golden.Fill(rng, s)
				}
				src[rng.IntN(len(src))] = v[d/2 : d/2+n]
				src[rng.IntN(len(src))] = v[d:]
				want := slices.Clone(v)
				refMatrix(want[:n], src)
				im.Fn(v[:n], src)
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d sources=%d d=%d: %s", im.Name, n, len(src), d, diff)
				}
			}
		}
	})
}
