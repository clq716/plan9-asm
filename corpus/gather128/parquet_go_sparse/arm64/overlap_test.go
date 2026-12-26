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
		for _, off := range []int{16, 20, 32, 48, 80} {
			for _, n := range []int{1, 2, 3, 4, 8, 17} {
				for k, d := range []int{0, 1, 8, 16, 24, 32, 64, 128, 132, 256} {
					v := golden.Place[byte](k, d+n*off) // dst starts at v[0], the source at v[d]
					golden.Fill(rng, v)
					got := make([][16]byte, n)
					refGather(got, slices.Clone(v[d:]), n, off)
					want := slices.Clone(v)
					copy(want, unsafe.Slice((*byte)(unsafe.Pointer(&got[0])), 16*n))
					c := rec.Case(im.Name, fmt.Sprintf("off%d/before%d", off, d), v, n)
					if r := im.Fn(unsafe.Slice((*[16]byte)(unsafe.Pointer(&v[0])), n), portArray(v[d:], n, off)); r != n {
						t.Fatalf("%s off=%d n=%d d=%d: returned %d", im.Name, off, n, d, r)
					}
					if diff := golden.Diff(v, want); diff != "" {
						t.Fatalf("%s off=%d n=%d d=%d: %s", im.Name, off, n, d, diff)
					}
					c.Out(v)
				}
			}
		}
	})
}
