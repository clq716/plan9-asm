//go:build arm64 || plan9_record

package vector

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

// TestPortOverlap lets the output start at or before the input and overlap it.
func TestPortOverlap(t *testing.T) {
	rec := golden.Open(t, "overlap")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(41)
		for _, n := range []int{1, 3, 4, 7, 8, 15, 16, 17, 33, 64, 100} {
			for k, d := range []int{0, 1, 2, 3, 4, 5, 7, 8, 9, 15, 16, 17, 24} {
				v := golden.Place[float32](k, d+n) // the output starts at v[0], the input at v[d]
				copy(v, portSrc(rng, 1, d+n))
				dst := unsafe.Slice((*uint32)(unsafe.Pointer(&v[0])), d+n)
				want := slices.Clone(dst)
				for i, m := range refCover(v[d:]) {
					want[i] = m
				}
				c := rec.Case(im.Name, fmt.Sprint("before", d), dst)
				im.Fn(dst[:n], v[d:])
				if diff := golden.Diff(dst, want); diff != "" {
					t.Fatalf("%s n=%d d=%d: %s", im.Name, n, d, diff)
				}
				c.Out(dst)
			}
		}
	})
}
