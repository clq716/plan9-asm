package mem

import (
	"slices"
	"testing"

	"plan9asm/arm64/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it; amd64 is not right for every distance.
func TestPortOverlap(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 7, 15, 16, 33, 64, 65, 100, 127, 128, 200, 300} {
			for k, shift := range []int{-130, -65, -64, -63, -33, -32, -31, -40, -17, -16, -15, -9, -8, -7, -4, -3, -2, -1} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[byte](k, n+out+in)
				golden.Fill(rng, v)
				want := slices.Clone(v)
				refBlend(want[out:out+n], want[in:in+n])
				r := im.Fn(v[out:out+n], v[in:in+n])
				if r != n {
					t.Fatalf("%s n=%d shift=%d: returned %d", im.Name, n, shift, r)
				}
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
			}
		}
	})
}
