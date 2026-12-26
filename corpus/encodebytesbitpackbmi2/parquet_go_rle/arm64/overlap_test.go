//go:build arm64 || plan9_record

package rle

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst start at or before src and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for w := 1; w <= 8; w++ {
			for _, n := range []int{1, 2, 3, 5, 8, 9, 16, 17, 40} {
				for k, d := range []int{0, 1, 2, 3, 5, 8, 9} {
					v := golden.Place[uint64](k, d+n) // dst starts at v[0], src at v[d]
					golden.Fill(rng, v)
					all := unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), 8*len(v))
					want, size := slices.Clone(all), (n-1)*w+8
					portPack(want[:size], slices.Clone(v[d:]), uint(w))
					c := rec.Case(im.Name, fmt.Sprintf("w%d/before%d", w, d), v)
					got := im.Fn(all[:size], v[d:], uint(w))
					if diff := golden.Diff(all, want); diff != "" || got != n*w {
						t.Fatalf("%s w=%d n=%d d=%d: returned %d, %s", im.Name, w, n, d, got, diff)
					}
					c.Out(got, v)
				}
			}
		}
	})
}
