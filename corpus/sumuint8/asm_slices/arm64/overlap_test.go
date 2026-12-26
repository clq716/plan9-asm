//go:build arm64 || plan9_record

package slices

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
		for _, n := range []int{1, 15, 16, 33, 64, 67, 97, 128, 207, 256, 304} {
			for k, d := range []int{1, 2, 3, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 192} {
				v := golden.Place[uint8](k, d+n) // the output starts at v[0], the input at v[d]
				golden.Fill(rng, v)
				want := slices.Clone(v)
				for i := range n {
					want[i] += v[d+i]
				}
				c := rec.Case(im.Name, fmt.Sprint("before", d), v)
				im.Fn(v[:n], v[d:])
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(v)
			}
		}
	})
}
