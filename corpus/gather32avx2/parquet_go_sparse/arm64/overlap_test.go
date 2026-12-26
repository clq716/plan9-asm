//go:build arm64 || plan9_record

package sparse

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets dst start at or before the source and overlap it, with strides that
// are not smaller than an element.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, off := range []int{4, 5, 8, 12, 20} {
			for _, n := range []int{8, 16, 24, 40, 64} {
				for k, d := range []int{0, 1, 2, 4, 6, 8, 16, 32, 33, 64} {
					v := golden.Place[byte](k, d+n*off) // dst starts at v[0], the source at v[d]
					golden.Fill(rng, v)
					got := make([]uint32, n)
					refGather(got, slices.Clone(v[d:]), off)
					want := slices.Clone(v)
					copy(want, unsafe.Slice((*byte)(unsafe.Pointer(&got[0])), 4*n))
					c := rec.Case(im.Name, fmt.Sprintf("off%d/before%d", off, d), v, n)
					im.Fn(unsafe.Slice((*uint32)(unsafe.Pointer(&v[0])), n), portArray(v[d:], n, off))
					if diff := golden.Diff(v, want); diff != "" {
						t.Fatalf("%s off=%d n=%d d=%d: %s", im.Name, off, n, d, diff)
					}
					c.Out(v)
				}
			}
		}
	})
}
