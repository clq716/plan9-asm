//go:build arm64 || plan9_record

package roaring

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start before one or both inputs and overlap them.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 5, 8, 17, 31, 32, 50, 64, 100, 200} {
			for k, d := range []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 20, 40} {
				v := golden.Place[uint64](k, d+n) // the output starts at v[0], an input at v[d]
				golden.Fill(rng, v)
				w := golden.Place[uint64](k/2, n)
				golden.Fill(rng, w)
				a, b := v[d:], w
				switch (k + n) % 3 {
				case 1:
					a, b = b, a
				case 2: // both inputs overlap the output
					b = v[d/2 : d/2+n]
				}
				want := slices.Clone(v)
				for i := range n {
					want[i] = a[i] | b[i]
				}
				c := rec.Case(im.Name, fmt.Sprint("before", d), v, w)
				got := im.Fn(v[:n], a[:n], b[:n])
				if diff := golden.Diff(v, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(got, v)
			}
		}
	})
}
