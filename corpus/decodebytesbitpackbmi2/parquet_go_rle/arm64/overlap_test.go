//go:build arm64 || plan9_record

package rle

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst overlap src: the last value ends with the last byte of src or
// before it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for w := 1; w <= 8; w++ {
			for _, n := range []int{1, 2, 3, 5, 8, 9, 16, 17, 33, 70} {
				for k, d := range []int{0, 1, 2, 7, 8, 15, 16, 17, 33, 64} {
					v := golden.Place[byte](k, 8*n+d) // dst is v[:8*n], src ends d bytes behind it
					golden.Fill(rng, v)
					src := v[8*n+d-n*w:]
					want := slices.Clone(v)
					refUnpack(want[:8*n], slices.Clone(src), w)
					c := rec.Case(im.Name, fmt.Sprintf("w%d/before%d", w, d), v)
					im.Fn(v[:8*n], src, uint(8*n), uint(w))
					if diff := golden.Diff(v, want); diff != "" {
						t.Fatalf("%s w=%d n=%d d=%d: %s", im.Name, w, n, d, diff)
					}
					c.Out(v)
				}
			}
		}
	})
}
