package xor

import (
	"slices"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortOverlap lets the output start before one or both inputs and overlap them;
// amd64 is right only if they start at the same place.
func TestPortOverlap(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 15, 16, 33, 64, 100, 128, 200, 256, 300} {
			for k, d := range []int{1, 2, 3, 7, 8, 9, 15, 16, 17, 31, 32, 33, 40, 63, 64, 65, 100, 127, 128, 130, 200} {
				v := golden.Place[byte](k, d+n) // the output starts at v[0], an input at v[d]
				golden.Fill(rng, v)
				w := golden.Place[byte](k/2, n)
				golden.Fill(rng, w)
				a, b := v[d:], w
				switch (k + n) % 3 {
				case 1:
					a, b = b, a
				case 2: // both inputs overlap the output
					b = v[d/2 : d/2+n]
				}
				want := slices.Clone(v)
				refXor(want[:n], a, b)
				im.Fn(&v[0], &a[0], &b[0], n)
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
			}
		}
	})
}
