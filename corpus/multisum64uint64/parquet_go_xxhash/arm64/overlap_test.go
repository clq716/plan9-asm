//go:build arm64 || plan9_record

package xxhash

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start before the input and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 5, 8, 17, 31, 32, 50, 64, 100, 200} {
			for k, shift := range []int{-40, -17, -16, -15, -9, -8, -7, -4, -3, -2, -1} {
				// The output starts at element out of v, the input at element in.
				out, in := max(shift, 0), max(-shift, 0)
				v := golden.Place[uint64](k, n+out+in)
				golden.Fill(rng, v)
				want := slices.Clone(v)
				for i := range n {
					want[out+i] = refHash(want[in+i])
				}
				c := rec.Case(im.Name, fmt.Sprint("shift", shift), v)
				r := im.Fn(v[out:out+n], v[in:in+n])
				if d := golden.Diff(v, want); d != "" {
					t.Fatalf("%s n=%d shift=%d: %s", im.Name, n, shift, d)
				}
				c.Out(r, v)
			}
		}
	})
}
