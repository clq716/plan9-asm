//go:build arm64 || plan9_record

package dilithium

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/crypto/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{256} {
			for k, shift := range []int{-255, -100, -64, -40, -17, -16, -15, -9, -8, -7, -4, -3, -2, -1} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[uint32](k, n+out+in)
				golden.Fill(rng, v)
				w := golden.Place[uint32](k/2, n)
				golden.Fill(rng, w)
				want := slices.Clone(v)
				for i := range n {
					want[out+i] = want[in+i] + w[i]
				}
				c := rec.Case(im.Name, fmt.Sprint("shift", shift), v, w)
				p, x, y := (*[256]uint32)(v[out:out+n]), (*[256]uint32)(v[in:in+n]), (*[256]uint32)(w)
				if (k+n)&1 == 1 {
					x, y = y, x
				}
				im.Fn(p, x, y)
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				c.Out(v)
			}
		}
	})
}
