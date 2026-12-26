//go:build arm64 || plan9_record

package f32

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it, or at least 16
// elements behind it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 5, 8, 17, 31, 32, 50, 64, 100, 200} {
			for k, shift := range []int{-40, -17, -16, -15, -9, -8, -7, -4, -3, -2, -1, 16, 17, 23, 31, 32, 40} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[float32](k, n+out+in)
				golden.FillF32(rng, v, false)
				w := golden.Place[float32](k/2, n)
				golden.FillF32(rng, w, false)
				want := slices.Clone(v)
				for i := range n {
					x, y := want[in+i], w[i]
					if (k+n)&1 == 1 {
						x, y = y, x
					}
					want[out+i] = float32(1.5*x) + y
				}
				c := rec.Case(im.Name, fmt.Sprint("shift", shift), v, w)
				a, b := v[in:in+n], w
				if (k+n)&1 == 1 {
					a, b = b, a
				}
				im.Fn(v[out:out+n], 1.5, a, b)
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				c.Out(v)
			}
		}
	})
}
