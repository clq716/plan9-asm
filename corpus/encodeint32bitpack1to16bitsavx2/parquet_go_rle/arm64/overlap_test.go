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
		for w := 1; w <= 16; w++ {
			for _, n := range []int{1, 2, 3, 4, 7, 8, 17} {
				for k, d := range []int{0, 1, 2, 3, 4, 8, 9} {
					v := golden.Place[int32](k, d+8*n) // dst starts at v[0], src at v[d]
					golden.Fill(rng, v)
					all := unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), 4*len(v))
					want, size := slices.Clone(all), (n-1)*w+16
					portPack(want[:size], unsafe.Slice((*[8]int32)(unsafe.Pointer(&slices.Clone(v)[d])), n), uint(w))
					c := rec.Case(im.Name, fmt.Sprintf("w%d/before%d", w, d), v)
					got := im.Fn(all[:size], unsafe.Slice((*[8]int32)(unsafe.Pointer(&v[d])), n), uint(w))
					if diff := golden.Diff(all, want); diff != "" || got != n*w {
						t.Fatalf("%s w=%d n=%d d=%d: returned %d, %s", im.Name, w, n, d, got, diff)
					}
					c.Out(got, v)
				}
			}
		}
	})
}
