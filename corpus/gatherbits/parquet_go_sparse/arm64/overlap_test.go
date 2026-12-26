//go:build arm64 || plan9_record

package sparse

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst start at or before the source and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		golden.SlackAMD64(64) // gatherBitsAVX2 loads four bytes per element
		for _, off := range []int{1, 2, 3, 8, 24} {
			for _, m := range []int{1, 2, 3, 4, 5, 8, 13, 33} {
				for k, d := range []int{0, 1, 2, 3, 4, 5, 8, 16, 31, 32, 40} {
					v := golden.Place[byte](k, d+8*m*off) // dst starts at v[0], the source at v[d]
					golden.Fill(rng, v)
					want := slices.Clone(v)
					refGather(want[:m], slices.Clone(v[d:]), off)
					c := rec.Case(im.Name, fmt.Sprintf("off%d/before%d", off, d), v, m)
					im.Fn(v[:m], portArray(v[d:], 8*m, off))
					if diff := golden.Diff(v, want); diff != "" {
						t.Fatalf("%s off=%d m=%d d=%d: %s", im.Name, off, m, d, diff)
					}
					c.Out(v)
				}
			}
		}
	})
}
